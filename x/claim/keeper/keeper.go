package keeper

import (
	"context"
	"fmt"
	"strings"
	"time"

	"cosmossdk.io/core/store"
	"cosmossdk.io/math"
	storetypes "cosmossdk.io/store/types"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/runtime"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	distrkeeper "github.com/cosmos/cosmos-sdk/x/distribution/keeper"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	"github.com/plan-network/plan-core/x/claim/types"
)

type Keeper struct {
	cdc           codec.BinaryCodec
	storeService  store.KVStoreService
	accountKeeper authKeeperI
	bankKeeper    bankkeeper.Keeper
	stakingKeeper *stakingkeeper.Keeper
	distrKeeper   distrkeeper.Keeper
	govAuthority  string
}

type authKeeperI interface {
	GetModuleAccount(ctx context.Context, moduleName string) sdk.ModuleAccountI
	GetModuleAddress(moduleName string) sdk.AccAddress
}

func NewKeeper(
	cdc codec.BinaryCodec,
	storeService store.KVStoreService,
	ak authKeeperI,
	bk bankkeeper.Keeper,
	sk *stakingkeeper.Keeper,
	dk distrkeeper.Keeper,
	govAuthority string,
) Keeper {
	return Keeper{
		cdc:           cdc,
		storeService:  storeService,
		accountKeeper: ak,
		bankKeeper:    bk,
		stakingKeeper: sk,
		distrKeeper:   dk,
		govAuthority:  govAuthority,
	}
}

func (k Keeper) VaultAddress() sdk.AccAddress {
	return authtypes.NewModuleAddress(types.ModuleName)
}

func (k Keeper) GetParams(ctx context.Context) types.Params {
	kv := k.storeService.OpenKVStore(ctx)
	bz, err := kv.Get(types.ParamsKey)
	if err != nil || len(bz) == 0 {
		return *types.DefaultGenesisState().Params
	}
	var p types.Params
	k.cdc.MustUnmarshal(bz, &p)
	return p
}

func (k Keeper) SetParams(ctx context.Context, p types.Params) {
	kv := k.storeService.OpenKVStore(ctx)
	_ = kv.Set(types.ParamsKey, k.cdc.MustMarshal(&p))
}

func (k Keeper) isAuthorized(authority string, p types.Params) bool {
	if authority == "" {
		return false
	}
	if authority == k.govAuthority {
		return true
	}
	return p.AdminAuthority != "" && authority == p.AdminAuthority
}

func (k Keeper) GetAllocation(ctx context.Context, addr string) (types.Allocation, bool) {
	kv := k.storeService.OpenKVStore(ctx)
	bz, err := kv.Get(types.AllocationKey(addr))
	if err != nil || len(bz) == 0 {
		return types.Allocation{}, false
	}
	var a types.Allocation
	k.cdc.MustUnmarshal(bz, &a)
	return a, true
}

func (k Keeper) SetAllocationRecord(ctx context.Context, a types.Allocation) {
	kv := k.storeService.OpenKVStore(ctx)
	_ = kv.Set(types.AllocationKey(a.UserAddress), k.cdc.MustMarshal(&a))
}

func (k Keeper) GetAllAllocations(ctx context.Context) []*types.Allocation {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	kvStore := runtime.KVStoreAdapter(k.storeService.OpenKVStore(sdkCtx))
	it := storetypes.KVStorePrefixIterator(kvStore, types.AllocationKeyPrefix)
	defer it.Close()

	var out []*types.Allocation
	for ; it.Valid(); it.Next() {
		var a types.Allocation
		k.cdc.MustUnmarshal(it.Value(), &a)
		out = append(out, &a)
	}
	return out
}

func parseUplanAmount(raw string) (math.Int, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimSuffix(s, "uplan")
	v, ok := math.NewIntFromString(s)
	if !ok || v.IsNegative() {
		return math.ZeroInt(), fmt.Errorf("invalid uplan amount %q", raw)
	}
	return v, nil
}

func (k Keeper) ComputeVestedAndClaimable(now int64, p types.Params, a types.Allocation) (math.Int, math.Int) {
	total, ok := math.NewIntFromString(a.TotalAllocated)
	if !ok || total.IsZero() {
		return math.ZeroInt(), math.ZeroInt()
	}
	opUnlocked, ok := math.NewIntFromString(a.OperatorUnlocked)
	if !ok || opUnlocked.IsNegative() {
		opUnlocked = math.ZeroInt()
	}
	claimed, ok := math.NewIntFromString(a.ClaimedAmount)
	if !ok || claimed.IsNegative() {
		claimed = math.ZeroInt()
	}

	vested := math.ZeroInt()
	if p.ClaimStartTime > 0 && now >= p.ClaimStartTime && p.QuarterSeconds > 0 && p.VestingQuarters > 0 {
		elapsed := now - p.ClaimStartTime
		completedQuarters := uint64(elapsed / p.QuarterSeconds)
		if completedQuarters >= p.VestingQuarters {
			vested = total
		} else if completedQuarters > 0 {
			vested = total.Mul(math.NewIntFromUint64(completedQuarters)).Quo(math.NewIntFromUint64(p.VestingQuarters))
		}
	}

	unlocked := vested.Add(opUnlocked)
	if unlocked.GT(total) {
		unlocked = total
	}
	if unlocked.LTE(claimed) {
		return vested, math.ZeroInt()
	}
	return vested, unlocked.Sub(claimed)
}

func (k Keeper) InitGenesis(ctx sdk.Context, gs types.GenesisState) {
	// Ensure claim module account is registered
	_ = k.accountKeeper.GetModuleAccount(ctx, types.ModuleName)
	p := *types.DefaultGenesisState().Params
	if gs.Params != nil {
		p = *gs.Params
	}
	if p.ClaimStartTime == 0 {
		p.ClaimStartTime = ctx.BlockTime().Unix()
	}
	k.SetParams(ctx, p)
	for _, a := range gs.Allocations {
		if a != nil {
			if a.OperatorUnlocked == "" {
				a.OperatorUnlocked = "0"
			}
			if a.ClaimedAmount == "" {
				a.ClaimedAmount = "0"
			}
			k.SetAllocationRecord(ctx, *a)
		}
	}
}

func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	p := k.GetParams(ctx)
	return &types.GenesisState{
		Params:      &p,
		Allocations: k.GetAllAllocations(ctx),
	}
}

// --- MSG SERVER ---

var _ types.MsgServer = Keeper{}

func (k Keeper) StakeVault(goCtx context.Context, msg *types.MsgStakeVault) (*types.MsgStakeVaultResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	if !k.isAuthorized(msg.Authority, p) {
		return nil, fmt.Errorf("unauthorized: %s is not claim vault authority", msg.Authority)
	}
	amt, err := parseUplanAmount(msg.Amount)
	if err != nil || !amt.IsPositive() {
		return nil, fmt.Errorf("stake amount must be positive uplan: %w", err)
	}
	valAddr, err := sdk.ValAddressFromBech32(msg.ValidatorAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid validator address: %w", err)
	}
	validator, err := k.stakingKeeper.GetValidator(ctx, valAddr)
	if err != nil {
		return nil, fmt.Errorf("validator not found: %w", err)
	}
	if validator.IsJailed() || !validator.IsBonded() {
		return nil, fmt.Errorf("validator %s is jailed or not bonded", msg.ValidatorAddress)
	}

	vaultAddr := k.VaultAddress()
	if _, err := k.stakingKeeper.Delegate(ctx, vaultAddr, amt, stakingtypes.Unbonded, validator, true); err != nil {
		return nil, fmt.Errorf("failed to stake claim vault on validator: %w", err)
	}
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"claim_stake_vault",
		sdk.NewAttribute("validator", msg.ValidatorAddress),
		sdk.NewAttribute("amount", amt.String()+"uplan"),
	))
	return &types.MsgStakeVaultResponse{StakedAmount: amt.String() + "uplan"}, nil
}

func (k Keeper) UnstakeVault(goCtx context.Context, msg *types.MsgUnstakeVault) (*types.MsgUnstakeVaultResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	if !k.isAuthorized(msg.Authority, p) {
		return nil, fmt.Errorf("unauthorized: %s is not claim vault authority", msg.Authority)
	}
	amt, err := parseUplanAmount(msg.Amount)
	if err != nil || !amt.IsPositive() {
		return nil, fmt.Errorf("unstake amount must be positive uplan: %w", err)
	}
	valAddr, err := sdk.ValAddressFromBech32(msg.ValidatorAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid validator address: %w", err)
	}
	vaultAddr := k.VaultAddress()
	shares, err := k.stakingKeeper.ValidateUnbondAmount(ctx, vaultAddr, valAddr, amt)
	if err != nil {
		return nil, err
	}
	compTime, _, err := k.stakingKeeper.Undelegate(ctx, vaultAddr, valAddr, shares)
	if err != nil {
		return nil, err
	}
	return &types.MsgUnstakeVaultResponse{CompletionTime: compTime.UTC().Format(time.RFC3339)}, nil
}

func (k Keeper) HarvestVaultRewards(goCtx context.Context, msg *types.MsgHarvestVaultRewards) (*types.MsgHarvestVaultRewardsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	if !k.isAuthorized(msg.Authority, p) {
		return nil, fmt.Errorf("unauthorized: %s is not claim vault authority", msg.Authority)
	}
	valAddr, err := sdk.ValAddressFromBech32(msg.ValidatorAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid validator address: %w", err)
	}
	destStr := msg.Recipient
	if destStr == "" {
		destStr = p.RewardRecipient
	}
	if destStr == "" {
		destStr = msg.Authority
	}
	destAddr, err := sdk.AccAddressFromBech32(destStr)
	if err != nil {
		return nil, fmt.Errorf("invalid reward recipient %s: %w", destStr, err)
	}

	vaultAddr := k.VaultAddress()
	rewards, err := k.distrKeeper.WithdrawDelegationRewards(ctx, vaultAddr, valAddr)
	if err != nil {
		return nil, fmt.Errorf("withdraw delegation rewards failed: %w", err)
	}
	if !rewards.IsZero() && !destAddr.Equals(vaultAddr) {
		if err := k.bankKeeper.SendCoins(ctx, vaultAddr, destAddr, rewards); err != nil {
			return nil, fmt.Errorf("transfer harvested rewards failed: %w", err)
		}
	}
	return &types.MsgHarvestVaultRewardsResponse{
		HarvestedAmount: rewards.String(),
		Recipient:       destAddr.String(),
	}, nil
}

func (k Keeper) TransferVaultFunds(goCtx context.Context, msg *types.MsgTransferVaultFunds) (*types.MsgTransferVaultFundsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	if !k.isAuthorized(msg.Authority, p) {
		return nil, fmt.Errorf("unauthorized: %s is not claim vault authority", msg.Authority)
	}
	toAddr, err := sdk.AccAddressFromBech32(msg.ToAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid destination address: %w", err)
	}
	amt, err := parseUplanAmount(msg.Amount)
	if err != nil || !amt.IsPositive() {
		return nil, fmt.Errorf("transfer amount must be positive uplan: %w", err)
	}

	// Holder Protection Reserve Invariant (for Osmosis Verified / CoinGecko audits):
	// Registered 2022 holder allocations awaiting payout remain 100% backed by (liquid + staked + unbonding) vault reserves,
	// while all unallocated / surplus / expired funds can be freely deployed into ecosystem work.
	vaultAddr := k.VaultAddress()
	liquid := k.bankKeeper.GetBalance(ctx, vaultAddr, "uplan").Amount
	staked := math.ZeroInt()
	if dels, err := k.stakingKeeper.GetAllDelegatorDelegations(ctx, vaultAddr); err == nil {
		for _, d := range dels {
			if valAddr, err := sdk.ValAddressFromBech32(d.ValidatorAddress); err == nil {
				if val, err := k.stakingKeeper.GetValidator(ctx, valAddr); err == nil {
					staked = staked.Add(val.TokensFromSharesTruncated(d.Shares).TruncateInt())
				}
			}
		}
	}
	unbonding := math.ZeroInt()
	if ubds, err := k.stakingKeeper.GetAllUnbondingDelegations(ctx, vaultAddr); err == nil {
		for _, u := range ubds {
			for _, e := range u.Entries {
				unbonding = unbonding.Add(e.Balance)
			}
		}
	}
	unclaimedAllocated := math.ZeroInt()
	for _, a := range k.GetAllAllocations(ctx) {
		tot, _ := math.NewIntFromString(a.TotalAllocated)
		clm, _ := math.NewIntFromString(a.ClaimedAmount)
		if tot.GT(clm) {
			unclaimedAllocated = unclaimedAllocated.Add(tot.Sub(clm))
		}
	}
	if liquid.Add(staked).Add(unbonding).Sub(amt).LT(unclaimedAllocated) {
		return nil, fmt.Errorf("cannot dip into registered holder backing (%s uplan protected)", unclaimedAllocated.String())
	}

	coin := sdk.NewCoin("uplan", amt)
	if err := k.bankKeeper.SendCoins(ctx, vaultAddr, toAddr, sdk.NewCoins(coin)); err != nil {
		return nil, err
	}
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"claim_transfer_vault",
		sdk.NewAttribute("to", msg.ToAddress),
		sdk.NewAttribute("amount", coin.String()),
		sdk.NewAttribute("memo", msg.Memo),
	))
	return &types.MsgTransferVaultFundsResponse{TransferredAmount: coin.String()}, nil
}

func (k Keeper) SetAllocation(goCtx context.Context, msg *types.MsgSetAllocation) (*types.MsgSetAllocationResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	if !k.isAuthorized(msg.Authority, p) {
		return nil, fmt.Errorf("unauthorized: %s is not claim vault authority", msg.Authority)
	}
	if _, err := sdk.AccAddressFromBech32(msg.UserAddress); err != nil {
		return nil, fmt.Errorf("invalid user address: %w", err)
	}
	tot, err := parseUplanAmount(msg.TotalAllocated)
	if err != nil {
		return nil, err
	}
	opUnl := math.ZeroInt()
	if msg.OperatorUnlocked != "" {
		opUnl, err = parseUplanAmount(msg.OperatorUnlocked)
		if err != nil {
			return nil, err
		}
	}
	existing, found := k.GetAllocation(ctx, msg.UserAddress)
	claimed := "0"
	if found && existing.ClaimedAmount != "" {
		claimed = existing.ClaimedAmount
	}
	claimedInt, _ := math.NewIntFromString(claimed)
	if tot.LT(claimedInt) {
		return nil, fmt.Errorf("total_allocated (%s) cannot be less than already claimed (%s)", tot.String(), claimed)
	}
	// Ensure total unclaimed allocations remain backed by vault total (liquid + staked + unbonding)
	vaultAddr := k.VaultAddress()
	vaultTotal := k.bankKeeper.GetBalance(ctx, vaultAddr, "uplan").Amount
	if dels, err := k.stakingKeeper.GetAllDelegatorDelegations(ctx, vaultAddr); err == nil {
		for _, d := range dels {
			if valAddr, err := sdk.ValAddressFromBech32(d.ValidatorAddress); err == nil {
				if val, err := k.stakingKeeper.GetValidator(ctx, valAddr); err == nil {
					vaultTotal = vaultTotal.Add(val.TokensFromSharesTruncated(d.Shares).TruncateInt())
				}
			}
		}
	}
	if ubds, err := k.stakingKeeper.GetAllUnbondingDelegations(ctx, vaultAddr); err == nil {
		for _, u := range ubds {
			for _, e := range u.Entries {
				vaultTotal = vaultTotal.Add(e.Balance)
			}
		}
	}
	otherUnclaimed := math.ZeroInt()
	for _, a := range k.GetAllAllocations(ctx) {
		if a.UserAddress == msg.UserAddress {
			continue
		}
		at, _ := math.NewIntFromString(a.TotalAllocated)
		ac, _ := math.NewIntFromString(a.ClaimedAmount)
		if at.GT(ac) {
			otherUnclaimed = otherUnclaimed.Add(at.Sub(ac))
		}
	}
	newUnclaimed := tot.Sub(claimedInt)
	if otherUnclaimed.Add(newUnclaimed).GT(vaultTotal) {
		return nil, fmt.Errorf("total unclaimed allocations (%s uplan) exceed vault backing (%s uplan)", otherUnclaimed.Add(newUnclaimed).String(), vaultTotal.String())
	}
	k.SetAllocationRecord(ctx, types.Allocation{
		UserAddress:      msg.UserAddress,
		LegacyId:         msg.LegacyId,
		TotalAllocated:   tot.String(),
		OperatorUnlocked: opUnl.String(),
		ClaimedAmount:    claimed,
	})
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"claim_set_allocation",
		sdk.NewAttribute("user", msg.UserAddress),
		sdk.NewAttribute("legacy_id", msg.LegacyId),
		sdk.NewAttribute("total_allocated", tot.String()),
	))
	return &types.MsgSetAllocationResponse{}, nil
}

func (k Keeper) ClaimUnlocked(goCtx context.Context, msg *types.MsgClaimUnlocked) (*types.MsgClaimUnlockedResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	if !p.ClaimsEnabled {
		return nil, fmt.Errorf("claims are currently paused")
	}
	claimerAddr, err := sdk.AccAddressFromBech32(msg.Claimer)
	if err != nil {
		return nil, fmt.Errorf("invalid claimer address: %w", err)
	}
	alloc, found := k.GetAllocation(ctx, msg.Claimer)
	if !found {
		return nil, fmt.Errorf("no 2022 claim allocation found for %s", msg.Claimer)
	}
	_, claimable := k.ComputeVestedAndClaimable(ctx.BlockTime().Unix(), p, alloc)
	if !claimable.IsPositive() {
		return nil, fmt.Errorf("nothing unlocked to claim right now (already claimed %s uplan of %s uplan)", alloc.ClaimedAmount, alloc.TotalAllocated)
	}
	coin := sdk.NewCoin("uplan", claimable)
	if err := k.bankKeeper.SendCoins(ctx, k.VaultAddress(), claimerAddr, sdk.NewCoins(coin)); err != nil {
		return nil, fmt.Errorf("vault liquid buffer insufficient for payout (admin can unstake tranche): %w", err)
	}
	prevClaimed, _ := math.NewIntFromString(alloc.ClaimedAmount)
	alloc.ClaimedAmount = prevClaimed.Add(claimable).String()
	k.SetAllocationRecord(ctx, alloc)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"claim_unlocked",
		sdk.NewAttribute("claimer", msg.Claimer),
		sdk.NewAttribute("amount", coin.String()),
	))
	return &types.MsgClaimUnlockedResponse{ClaimedAmount: coin.String()}, nil
}

func (k Keeper) UpdateClaimParams(goCtx context.Context, msg *types.MsgUpdateClaimParams) (*types.MsgUpdateClaimParamsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	if !k.isAuthorized(msg.Authority, p) {
		return nil, fmt.Errorf("unauthorized: %s is not claim vault authority", msg.Authority)
	}
	if msg.VestingQuarters == 0 || msg.QuarterSeconds <= 0 {
		return nil, fmt.Errorf("vesting_quarters and quarter_seconds must be positive")
	}
	adminAuth := msg.AdminAuthority
	if adminAuth == "" && msg.Authority != k.govAuthority {
		adminAuth = p.AdminAuthority
	}
	if adminAuth != "" {
		if _, err := sdk.AccAddressFromBech32(adminAuth); err != nil {
			return nil, fmt.Errorf("invalid admin_authority: %w", err)
		}
	}
	rewRec := msg.RewardRecipient
	if rewRec == "" {
		rewRec = p.RewardRecipient
	}
	if rewRec != "" {
		if _, err := sdk.AccAddressFromBech32(rewRec); err != nil {
			return nil, fmt.Errorf("invalid reward_recipient: %w", err)
		}
	}
	k.SetParams(ctx, types.Params{
		AdminAuthority:  adminAuth,
		RewardRecipient: rewRec,
		ClaimStartTime:  msg.ClaimStartTime,
		VestingQuarters: msg.VestingQuarters,
		QuarterSeconds:  msg.QuarterSeconds,
		ClaimsEnabled:   msg.ClaimsEnabled,
	})
	return &types.MsgUpdateClaimParamsResponse{}, nil
}

// --- QUERY SERVER ---

var _ types.QueryServer = Keeper{}

func (k Keeper) VaultStatus(goCtx context.Context, _ *types.QueryVaultStatusRequest) (*types.QueryVaultStatusResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	vaultAddr := k.VaultAddress()
	liquid := k.bankKeeper.GetBalance(ctx, vaultAddr, "uplan").Amount

	staked := math.ZeroInt()
	dels, err := k.stakingKeeper.GetAllDelegatorDelegations(ctx, vaultAddr)
	if err == nil {
		for _, d := range dels {
			valAddr, err := sdk.ValAddressFromBech32(d.ValidatorAddress)
			if err == nil {
				if val, err := k.stakingKeeper.GetValidator(ctx, valAddr); err == nil {
					staked = staked.Add(val.TokensFromSharesTruncated(d.Shares).TruncateInt())
				}
			}
		}
	}

	totAlloc := math.ZeroInt()
	totClaimed := math.ZeroInt()
	for _, a := range k.GetAllAllocations(ctx) {
		if v, ok := math.NewIntFromString(a.TotalAllocated); ok {
			totAlloc = totAlloc.Add(v)
		}
		if c, ok := math.NewIntFromString(a.ClaimedAmount); ok {
			totClaimed = totClaimed.Add(c)
		}
	}

	return &types.QueryVaultStatusResponse{
		Params:              &p,
		VaultAddress:        vaultAddr.String(),
		VaultLiquidUplan:    liquid.String(),
		VaultStakedUplan:    staked.String(),
		TotalAllocatedUplan: totAlloc.String(),
		TotalClaimedUplan:   totClaimed.String(),
	}, nil
}

func (k Keeper) Allocation(goCtx context.Context, req *types.QueryAllocationRequest) (*types.QueryAllocationResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	alloc, found := k.GetAllocation(ctx, req.UserAddress)
	if !found {
		return nil, fmt.Errorf("allocation not found for %s", req.UserAddress)
	}
	vested, claimable := k.ComputeVestedAndClaimable(ctx.BlockTime().Unix(), p, alloc)
	return &types.QueryAllocationResponse{
		Allocation:        &alloc,
		VestedNowUplan:    vested.String(),
		ClaimableNowUplan: claimable.String(),
	}, nil
}
