package keeper

import (
	"context"
	"fmt"
	"strings"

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

	"github.com/plan-network/plan-core/x/lockvault/types"
)

const SecondsPerYear = int64(31536000)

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
	SetModuleAccount(ctx context.Context, macc sdk.ModuleAccountI)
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

func (k Keeper) GetParams(ctx context.Context) types.LockParams {
	kv := k.storeService.OpenKVStore(ctx)
	bz, err := kv.Get(types.ParamsKey)
	if err != nil || len(bz) == 0 {
		return *types.DefaultGenesisState().Params
	}
	var p types.LockParams
	k.cdc.MustUnmarshal(bz, &p)
	return p
}

func (k Keeper) SetParams(ctx context.Context, p types.LockParams) {
	kv := k.storeService.OpenKVStore(ctx)
	_ = kv.Set(types.ParamsKey, k.cdc.MustMarshal(&p))
}

func (k Keeper) isAuthorized(authority string, p types.LockParams) bool {
	if authority == "" {
		return false
	}
	if authority == k.govAuthority {
		return true
	}
	return p.AdminAuthority != "" && authority == p.AdminAuthority
}

// IsCertifiedOperator checks Gate #3: Address holds Pool Hub / Validator Operator license
// OR is itself the self-delegator operator account of an active bonded non-jailed validator!
func (k Keeper) IsCertifiedOperator(ctx sdk.Context, addr string, p types.LockParams) bool {
	if k.isAuthorized(addr, p) {
		return true
	}
	kv := k.storeService.OpenKVStore(ctx)
	bz, err := kv.Get(types.CertifiedOperatorKey(addr))
	if err == nil && len(bz) > 0 && bz[0] == 1 {
		return true
	}
	// Also qualify if this wallet directly operates an active bonded non-jailed validator node 24/7!
	accAddr, err := sdk.AccAddressFromBech32(addr)
	if err == nil {
		valAddr := sdk.ValAddress(accAddr)
		if val, err := k.stakingKeeper.GetValidator(ctx, valAddr); err == nil {
			if val.IsBonded() && !val.IsJailed() {
				return true
			}
		}
	}
	return false
}

func (k Keeper) SetCertifiedOperatorFlag(ctx context.Context, addr string, certified bool) {
	kv := k.storeService.OpenKVStore(ctx)
	if certified {
		_ = kv.Set(types.CertifiedOperatorKey(addr), []byte{1})
	} else {
		_ = kv.Delete(types.CertifiedOperatorKey(addr))
	}
}

func (k Keeper) GetAllCertifiedOperators(ctx context.Context) []string {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	kvStore := runtime.KVStoreAdapter(k.storeService.OpenKVStore(sdkCtx))
	it := storetypes.KVStorePrefixIterator(kvStore, types.CertifiedOpKeyPrefix)
	defer it.Close()

	var out []string
	for ; it.Valid(); it.Next() {
		if len(it.Value()) > 0 && it.Value()[0] == 1 {
			addr := string(it.Key()[len(types.CertifiedOpKeyPrefix):])
			out = append(out, addr)
		}
	}
	return out
}

func (k Keeper) NextLockID(ctx context.Context) uint64 {
	kv := k.storeService.OpenKVStore(ctx)
	bz, err := kv.Get(types.NextLockIDKey)
	var id uint64 = 1
	if err == nil && len(bz) == 8 {
		id = sdk.BigEndianToUint64(bz)
	}
	_ = kv.Set(types.NextLockIDKey, sdk.Uint64ToBigEndian(id+1))
	return id
}

func (k Keeper) SetNextLockID(ctx context.Context, id uint64) {
	kv := k.storeService.OpenKVStore(ctx)
	_ = kv.Set(types.NextLockIDKey, sdk.Uint64ToBigEndian(id))
}

func (k Keeper) GetLock(ctx context.Context, id uint64) (types.LockRecord, bool) {
	kv := k.storeService.OpenKVStore(ctx)
	bz, err := kv.Get(types.LockKey(id))
	if err != nil || len(bz) == 0 {
		return types.LockRecord{}, false
	}
	var rec types.LockRecord
	k.cdc.MustUnmarshal(bz, &rec)
	return rec, true
}

func (k Keeper) SetLock(ctx context.Context, rec types.LockRecord) {
	kv := k.storeService.OpenKVStore(ctx)
	_ = kv.Set(types.LockKey(rec.Id), k.cdc.MustMarshal(&rec))
}

func (k Keeper) GetAllLocks(ctx context.Context) []*types.LockRecord {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	kvStore := runtime.KVStoreAdapter(k.storeService.OpenKVStore(sdkCtx))
	it := storetypes.KVStorePrefixIterator(kvStore, types.LockKeyPrefix)
	defer it.Close()

	var out []*types.LockRecord
	for ; it.Valid(); it.Next() {
		var rec types.LockRecord
		k.cdc.MustUnmarshal(it.Value(), &rec)
		out = append(out, &rec)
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

// reservedUnbondingPrincipal returns total principal uplan owed to UNBONDING locks
// so reward payouts can NEVER spend another user's unbonded principal!
func (k Keeper) reservedUnbondingPrincipal(ctx sdk.Context) math.Int {
	reserved := math.ZeroInt()
	for _, rec := range k.GetAllLocks(ctx) {
		if rec.Status == "UNBONDING" {
			if amt, ok := math.NewIntFromString(rec.Amount); ok && amt.IsPositive() {
				reserved = reserved.Add(amt)
			}
		}
	}
	return reserved
}

// availableRewardBuffer returns strictly the liquid uplan above all reserved UNBONDING principals.
func (k Keeper) availableRewardBuffer(ctx sdk.Context) math.Int {
	liquid := k.bankKeeper.GetBalance(ctx, k.VaultAddress(), "uplan").Amount
	reserved := k.reservedUnbondingPrincipal(ctx)
	if liquid.LTE(reserved) {
		return math.ZeroInt()
	}
	return liquid.Sub(reserved)
}

// ensureMinterPermission guarantees that even an upgraded existing chain whose lockvault
// ModuleAccount was persisted before v2.0.2 (with empty permissions) cleanly receives
// authtypes.Minter in x/auth state without requiring a genesis reset.
func (k Keeper) ensureMinterPermission(ctx sdk.Context) {
	acc := k.accountKeeper.GetModuleAccount(ctx, types.ModuleName)
	if acc == nil || acc.HasPermission(authtypes.Minter) {
		return
	}
	if macc, ok := acc.(*authtypes.ModuleAccount); ok {
		perms := make([]string, 0, len(macc.Permissions)+1)
		perms = append(perms, macc.Permissions...)
		perms = append(perms, authtypes.Minter)
		macc.Permissions = perms
		k.accountKeeper.SetModuleAccount(ctx, macc)
	}
}

// ensureRewardLiquidity uses collected validator staking rewards first (strictly preserving
// reserved UNBONDING principals) and mints the exact remaining shortfall for certified Tier-2
// pool locks so mining rewards can ALWAYS be claimed at any time during the 6m/12m lock period.
func (k Keeper) ensureRewardLiquidity(ctx sdk.Context, reward math.Int) (math.Int, error) {
	if !reward.IsPositive() {
		return math.ZeroInt(), nil
	}
	avail := k.availableRewardBuffer(ctx)
	if avail.GTE(reward) {
		return math.ZeroInt(), nil
	}
	k.ensureMinterPermission(ctx)
	deficit := reward.Sub(avail)
	if err := k.bankKeeper.MintCoins(ctx, types.ModuleName, sdk.NewCoins(sdk.NewCoin("uplan", deficit))); err != nil {
		return math.ZeroInt(), fmt.Errorf("failed to mint lockvault pool rewards (%s uplan): %w", deficit.String(), err)
	}
	return deficit, nil
}

func (k Keeper) computeAccruedReward(ctx sdk.Context, now int64, p types.LockParams, rec types.LockRecord) math.Int {
	if rec.Status != "ACTIVE" {
		return math.ZeroInt()
	}
	// Uptime Fuse (Gate #3): While the validator is jailed/unbonded, reward claiming pauses cleanly.
	// Downtime seconds are skipped block-by-block in EndBlocker so offline time is never retroactively paid,
	// while previously earned rewards from online periods are preserved once the validator is back online.
	if valAddr, err := sdk.ValAddressFromBech32(rec.ValidatorAddress); err == nil {
		if val, err := k.stakingKeeper.GetValidator(ctx, valAddr); err == nil {
			if val.IsJailed() || !val.IsBonded() {
				return math.ZeroInt()
			}
		}
	}

	endTs := now
	if endTs > rec.UnlockTime {
		endTs = rec.UnlockTime
	}
	if endTs <= rec.LastClaimTime {
		return math.ZeroInt()
	}
	// Effective APR follows the live governance/admin parameter for this tier (6m or 12m),
	// allowing x/gov to smoothly adjust mining speed either down (to 0%) or up as the ecosystem grows.
	aprBps := p.Apr_6MBps
	if rec.DurationMonths >= 12 {
		aprBps = p.Apr_12MBps
	}
	if aprBps == 0 {
		return math.ZeroInt()
	}
	amt, ok := math.NewIntFromString(rec.Amount)
	if !ok || !amt.IsPositive() {
		return math.ZeroInt()
	}
	elapsed := endTs - rec.LastClaimTime
	denom := math.NewInt(10000 * SecondsPerYear)
	return amt.Mul(math.NewIntFromUint64(aprBps)).Mul(math.NewInt(elapsed)).Quo(denom)
}

func (k Keeper) GetTier1CooldownSeconds(ctx context.Context) uint64 {
	p := k.GetParams(ctx)
	if p.Tier1ReinvestCooldownSeconds == 0 {
		return types.DefaultTier1ReinvestCooldown
	}
	return p.Tier1ReinvestCooldownSeconds
}

func (k Keeper) GetTier1LastReinvest(ctx context.Context, addr string) int64 {
	kv := k.storeService.OpenKVStore(ctx)
	bz, err := kv.Get(types.Tier1LastReinvestKey(addr))
	if err != nil || len(bz) != 8 {
		return 0
	}
	return int64(sdk.BigEndianToUint64(bz))
}

func (k Keeper) SetTier1LastReinvest(ctx context.Context, addr string, ts int64) {
	if ts < 0 {
		ts = 0
	}
	kv := k.storeService.OpenKVStore(ctx)
	_ = kv.Set(types.Tier1LastReinvestKey(addr), sdk.Uint64ToBigEndian(uint64(ts)))
}

func (k Keeper) GetTier1LastWithdraw(ctx context.Context, addr string) int64 {
	kv := k.storeService.OpenKVStore(ctx)
	bz, err := kv.Get(types.Tier1LastWithdrawKey(addr))
	if err != nil || len(bz) != 8 {
		return 0
	}
	return int64(sdk.BigEndianToUint64(bz))
}

func (k Keeper) SetTier1LastWithdraw(ctx context.Context, addr string, ts int64) {
	if ts < 0 {
		ts = 0
	}
	kv := k.storeService.OpenKVStore(ctx)
	_ = kv.Set(types.Tier1LastWithdrawKey(addr), sdk.Uint64ToBigEndian(uint64(ts)))
}

// reinvestLockInternal compounds accrued Tier-2 pool rewards directly into the active lock's
// principal and delegates them to the lock's validator (callable every block manually or automatically).
func (k Keeper) reinvestLockInternal(ctx sdk.Context, p types.LockParams, rec *types.LockRecord, now int64, mode string) (math.Int, math.Int, error) {
	if rec.Status != "ACTIVE" {
		return math.ZeroInt(), math.ZeroInt(), fmt.Errorf("lock #%d is %s: cannot reinvest", rec.Id, rec.Status)
	}
	if now >= rec.UnlockTime {
		return math.ZeroInt(), math.ZeroInt(), nil
	}
	vaultAddr := k.VaultAddress()
	valAddr, err := sdk.ValAddressFromBech32(rec.ValidatorAddress)
	if err != nil {
		return math.ZeroInt(), math.ZeroInt(), fmt.Errorf("invalid validator address: %w", err)
	}
	validator, err := k.stakingKeeper.GetValidator(ctx, valAddr)
	if err != nil || validator.IsJailed() || !validator.IsBonded() {
		return math.ZeroInt(), math.ZeroInt(), nil
	}

	_, _ = k.distrKeeper.WithdrawDelegationRewards(ctx, vaultAddr, valAddr)

	reward := k.computeAccruedReward(ctx, now, p, *rec)
	if !reward.IsPositive() {
		return math.ZeroInt(), math.ZeroInt(), nil
	}
	minted, err := k.ensureRewardLiquidity(ctx, reward)
	if err != nil {
		return math.ZeroInt(), math.ZeroInt(), err
	}
	if _, err := k.stakingKeeper.Delegate(ctx, vaultAddr, reward, stakingtypes.Unbonded, validator, true); err != nil {
		return math.ZeroInt(), math.ZeroInt(), fmt.Errorf("failed to delegate reinvested pool rewards: %w", err)
	}
	oldAmt, ok := math.NewIntFromString(rec.Amount)
	if !ok || !oldAmt.IsPositive() {
		return math.ZeroInt(), math.ZeroInt(), fmt.Errorf("corrupted lock principal %q", rec.Amount)
	}
	newPrincipal := oldAmt.Add(reward)
	rec.Amount = newPrincipal.String()
	rec.LastClaimTime = now
	k.SetLock(ctx, *rec)

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"lockvault_reinvest_rewards",
		sdk.NewAttribute("lock_id", fmt.Sprintf("%d", rec.Id)),
		sdk.NewAttribute("owner", rec.Owner),
		sdk.NewAttribute("reinvested_uplan", reward.String()+"uplan"),
		sdk.NewAttribute("minted_uplan", minted.String()+"uplan"),
		sdk.NewAttribute("new_principal", newPrincipal.String()+"uplan"),
		sdk.NewAttribute("mode", mode),
	))
	return reward, newPrincipal, nil
}

func (k Keeper) InitGenesis(ctx sdk.Context, gs types.LockGenesisState) {
	_ = k.accountKeeper.GetModuleAccount(ctx, types.ModuleName)
	p := *types.DefaultGenesisState().Params
	if gs.Params != nil {
		p = *gs.Params
	}
	if p.MinLockUplan == "" {
		p.MinLockUplan = "250000000000"
	}
	if p.Tier1ReinvestCooldownSeconds == 0 {
		p.Tier1ReinvestCooldownSeconds = types.DefaultTier1ReinvestCooldown
	}
	k.SetParams(ctx, p)
	nextID := gs.NextLockId
	if nextID == 0 {
		nextID = 1
	}
	k.SetNextLockID(ctx, nextID)
	for _, op := range gs.CertifiedOperators {
		if op != "" {
			k.SetCertifiedOperatorFlag(ctx, op, true)
		}
	}
	for _, l := range gs.Locks {
		if l != nil {
			k.SetLock(ctx, *l)
		}
	}
}

func (k Keeper) ExportGenesis(ctx sdk.Context) *types.LockGenesisState {
	p := k.GetParams(ctx)
	kv := k.storeService.OpenKVStore(ctx)
	bz, _ := kv.Get(types.NextLockIDKey)
	var nextID uint64 = 1
	if len(bz) == 8 {
		nextID = sdk.BigEndianToUint64(bz)
	}
	return &types.LockGenesisState{
		Params:             &p,
		NextLockId:         nextID,
		Locks:              k.GetAllLocks(ctx),
		CertifiedOperators: k.GetAllCertifiedOperators(ctx),
	}
}

func (k Keeper) EndBlocker(ctx sdk.Context) error {
	now := ctx.BlockTime().Unix()
	vaultAddr := k.VaultAddress()
	p := k.GetParams(ctx)
	for _, rec := range k.GetAllLocks(ctx) {
		if rec.Status == "ACTIVE" && now < rec.UnlockTime {
			// Gate #3 Downtime Skip: If validator is jailed/unbonded in this block, advance LastClaimTime by 1 block (5s)
			// so offline duration is NEVER paid retroactively after unjailing, while past online accruals remain intact.
			if valAddr, err := sdk.ValAddressFromBech32(rec.ValidatorAddress); err == nil {
				if val, err := k.stakingKeeper.GetValidator(ctx, valAddr); err == nil {
					if val.IsJailed() || !val.IsBonded() {
						nextTs := rec.LastClaimTime + 5
						if nextTs > now {
							nextTs = now
						}
						if nextTs > rec.LastClaimTime {
							rec.LastClaimTime = nextTs
							k.SetLock(ctx, *rec)
						}
						continue
					}
				}
			}
			// Tier-2 Pool Auto-Reinvest: runs automatically every block (5s) strictly for opted-in certified pool locks.
			if rec.AutoReinvest {
				_, _, _ = k.reinvestLockInternal(ctx, p, rec, now, "auto")
			}
			continue
		}
		if rec.Status == "UNBONDING" && rec.UnbondingEndTime > 0 && now >= rec.UnbondingEndTime {
			amt, ok := math.NewIntFromString(rec.Amount)
			if !ok || !amt.IsPositive() {
				continue
			}
			bal := k.bankKeeper.GetBalance(ctx, vaultAddr, "uplan").Amount
			if bal.GTE(amt) {
				ownerAddr, err := sdk.AccAddressFromBech32(rec.Owner)
				if err == nil {
					if err := k.bankKeeper.SendCoins(ctx, vaultAddr, ownerAddr, sdk.NewCoins(sdk.NewCoin("uplan", amt))); err == nil {
						rec.Status = "RELEASED"
						k.SetLock(ctx, *rec)
						ctx.EventManager().EmitEvent(sdk.NewEvent(
							"lockvault_released",
							sdk.NewAttribute("lock_id", fmt.Sprintf("%d", rec.Id)),
							sdk.NewAttribute("owner", rec.Owner),
							sdk.NewAttribute("amount", amt.String()+"uplan"),
						))
					}
				}
			}
		}
	}
	return nil
}

// --- MSG SERVER ---

var _ types.MsgServer = Keeper{}

func (k Keeper) CreateLock(goCtx context.Context, msg *types.MsgCreateLock) (*types.MsgCreateLockResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	if !p.LocksEnabled {
		return nil, fmt.Errorf("new Tier-2 locks are currently paused")
	}
	// Gate #2: Mandatory 6 or 12 months principal lock
	if msg.DurationMonths != 6 && msg.DurationMonths != 12 {
		return nil, fmt.Errorf("duration_months must be 6 or 12")
	}
	creatorAddr, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, fmt.Errorf("invalid creator address: %w", err)
	}
	amt, err := parseUplanAmount(msg.Amount)
	if err != nil || !amt.IsPositive() {
		return nil, fmt.Errorf("amount must be positive uplan: %w", err)
	}

	// Gate #1: Huge Institutional Minimum Threshold (e.g. 250,000 PLAN) — small wallets use Tier-1 (1-1.5%/mo) or Pool Hub!
	minLock, ok := math.NewIntFromString(p.MinLockUplan)
	if ok && minLock.IsPositive() && amt.LT(minLock) {
		return nil, fmt.Errorf("Tier-2 Validator Pool requires at least %s uplan (smaller balances mine at Tier-1 1-1.5%%/mo or join Pool Hub)", minLock.String())
	}

	// Gate #3A: Must hold Active Validator Node or Certified Pool Hub Operator License!
	if p.RequireCertifiedOperator && !k.IsCertifiedOperator(ctx, msg.Creator, p) {
		return nil, fmt.Errorf("Tier-2 Validator Pool requires an active 24/7 Validator Node or Certified Pool Hub Operator license (use Tier-1 staking or join Pool Hub)")
	}

	valStr := msg.ValidatorAddress
	if valStr == "" {
		valStr = p.DefaultValidator
	}
	var validator stakingtypes.Validator
	if valStr != "" {
		valAddr, err := sdk.ValAddressFromBech32(valStr)
		if err != nil {
			return nil, fmt.Errorf("invalid validator address: %w", err)
		}
		validator, err = k.stakingKeeper.GetValidator(ctx, valAddr)
		if err != nil {
			return nil, fmt.Errorf("validator not found: %w", err)
		}
	} else {
		vals, err := k.stakingKeeper.GetBondedValidatorsByPower(ctx)
		if err != nil || len(vals) == 0 {
			return nil, fmt.Errorf("no bonded validator available for mining")
		}
		validator = vals[0]
		valStr = validator.OperatorAddress
	}

	// Gate #3B: Target validator node MUST be actively online, bonded, and NOT jailed!
	if validator.IsJailed() || !validator.IsBonded() {
		return nil, fmt.Errorf("target validator %s is jailed or offline — Tier-2 requires an active 24/7 bonded node", valStr)
	}

	if err := k.bankKeeper.SendCoinsFromAccountToModule(ctx, creatorAddr, types.ModuleName, sdk.NewCoins(sdk.NewCoin("uplan", amt))); err != nil {
		return nil, err
	}
	vaultAddr := k.VaultAddress()
	if _, err := k.stakingKeeper.Delegate(ctx, vaultAddr, amt, stakingtypes.Unbonded, validator, true); err != nil {
		return nil, fmt.Errorf("failed to stake locked coins for mining: %w", err)
	}

	now := ctx.BlockTime().Unix()
	lockDays := int64(180)
	apr := p.Apr_6MBps
	if msg.DurationMonths == 12 {
		lockDays = 365
		apr = p.Apr_12MBps
	}
	unlockTs := now + lockDays*86400
	id := k.NextLockID(ctx)
	rec := types.LockRecord{
		Id:               id,
		Owner:            msg.Creator,
		Amount:           amt.String(),
		DurationMonths:   msg.DurationMonths,
		AprBps:           apr,
		StartTime:        now,
		UnlockTime:       unlockTs,
		LastClaimTime:    now,
		ValidatorAddress: valStr,
		Status:           "ACTIVE",
		UnbondingEndTime: 0,
		AutoReinvest:     msg.AutoReinvest,
	}
	k.SetLock(ctx, rec)
	return &types.MsgCreateLockResponse{
		LockId:          id,
		UnlockTime:      unlockTs,
		StakedValidator: valStr,
	}, nil
}

func (k Keeper) ClaimLockRewards(goCtx context.Context, msg *types.MsgClaimLockRewards) (*types.MsgClaimLockRewardsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	rec, found := k.GetLock(ctx, msg.LockId)
	if !found {
		return nil, fmt.Errorf("lock #%d not found", msg.LockId)
	}
	if rec.Owner != msg.Owner {
		return nil, fmt.Errorf("not lock owner")
	}
	if rec.Status != "ACTIVE" {
		return nil, fmt.Errorf("lock #%d is %s: rewards can only be claimed while ACTIVE", msg.LockId, rec.Status)
	}
	p := k.GetParams(ctx)
	vaultAddr := k.VaultAddress()

	if valAddr, err := sdk.ValAddressFromBech32(rec.ValidatorAddress); err == nil {
		_, _ = k.distrKeeper.WithdrawDelegationRewards(ctx, vaultAddr, valAddr)
	}

	now := ctx.BlockTime().Unix()
	reward := k.computeAccruedReward(ctx, now, p, rec)
	if !reward.IsPositive() {
		return &types.MsgClaimLockRewardsResponse{RewardedAmount: "0uplan"}, nil
	}
	// Commingled-accounting protection: NEVER spend principal reserved for UNBONDING locks;
	// use harvested validator staking rewards first and mint strictly the exact shortfall on-chain.
	minted, err := k.ensureRewardLiquidity(ctx, reward)
	if err != nil {
		return nil, err
	}
	ownerAddr, err := sdk.AccAddressFromBech32(rec.Owner)
	if err != nil {
		return nil, err
	}
	coin := sdk.NewCoin("uplan", reward)
	if err := k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, ownerAddr, sdk.NewCoins(coin)); err != nil {
		return nil, err
	}
	if now > rec.UnlockTime {
		rec.LastClaimTime = rec.UnlockTime
	} else {
		rec.LastClaimTime = now
	}
	k.SetLock(ctx, rec)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"lockvault_claim_rewards",
		sdk.NewAttribute("lock_id", fmt.Sprintf("%d", rec.Id)),
		sdk.NewAttribute("owner", rec.Owner),
		sdk.NewAttribute("amount", coin.String()),
		sdk.NewAttribute("minted_uplan", minted.String()+"uplan"),
	))
	return &types.MsgClaimLockRewardsResponse{RewardedAmount: coin.String()}, nil
}

func (k Keeper) Unlock(goCtx context.Context, msg *types.MsgUnlock) (*types.MsgUnlockResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	rec, found := k.GetLock(ctx, msg.LockId)
	if !found {
		return nil, fmt.Errorf("lock #%d not found", msg.LockId)
	}
	if rec.Owner != msg.Owner {
		return nil, fmt.Errorf("not lock owner")
	}
	if rec.Status != "ACTIVE" {
		return nil, fmt.Errorf("lock #%d is already %s", msg.LockId, rec.Status)
	}
	now := ctx.BlockTime().Unix()
	if now < rec.UnlockTime {
		return nil, fmt.Errorf("lock #%d matures at unix %d (%d seconds remaining)", msg.LockId, rec.UnlockTime, rec.UnlockTime-now)
	}

	vaultAddr := k.VaultAddress()
	valAddr, err := sdk.ValAddressFromBech32(rec.ValidatorAddress)
	if err != nil {
		return nil, err
	}
	_, _ = k.distrKeeper.WithdrawDelegationRewards(ctx, vaultAddr, valAddr)

	p := k.GetParams(ctx)
	reward := k.computeAccruedReward(ctx, now, p, rec)
	ownerAddr, _ := sdk.AccAddressFromBech32(rec.Owner)
	if reward.IsPositive() {
		// Pay full accrued final reward (minting shortfall if needed, never touching unbonding principals!)
		if _, err := k.ensureRewardLiquidity(ctx, reward); err == nil {
			if err := k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, ownerAddr, sdk.NewCoins(sdk.NewCoin("uplan", reward))); err == nil {
				rec.LastClaimTime = rec.UnlockTime
			}
		}
	}

	amt, _ := math.NewIntFromString(rec.Amount)
	del, delErr := k.stakingKeeper.GetDelegation(ctx, vaultAddr, valAddr)
	if delErr != nil || !del.Shares.IsPositive() {
		// Fallback if already unbonded into liquid vault
		avail := k.bankKeeper.GetBalance(ctx, vaultAddr, "uplan").Amount.Sub(k.reservedUnbondingPrincipal(ctx))
		if avail.GTE(amt) {
			if err := k.bankKeeper.SendCoins(ctx, vaultAddr, ownerAddr, sdk.NewCoins(sdk.NewCoin("uplan", amt))); err == nil {
				rec.Status = "RELEASED"
				k.SetLock(ctx, rec)
				return &types.MsgUnlockResponse{
					Status:                  "RELEASED",
					ReleasedAmount:          amt.String() + "uplan",
					UnbondingCompletionTime: now,
				}, nil
			}
		}
		return nil, fmt.Errorf("no active validator delegation found for lock #%d", msg.LockId)
	}

	// Fair pro-rata slashing protection: if total active principal on this validator exceeds validator's actual remaining tokens,
	// scale this lock's unbond proportionally so first-out cannot drain other active locks' slashed remainder!
	totalActiveOnVal := math.ZeroInt()
	for _, l := range k.GetAllLocks(ctx) {
		if l.Status == "ACTIVE" && l.ValidatorAddress == rec.ValidatorAddress {
			if la, ok := math.NewIntFromString(l.Amount); ok && la.IsPositive() {
				totalActiveOnVal = totalActiveOnVal.Add(la)
			}
		}
	}
	unbondAmt := amt
	if val, vErr := k.stakingKeeper.GetValidator(ctx, valAddr); vErr == nil && totalActiveOnVal.IsPositive() {
		actualTokens := val.TokensFromSharesTruncated(del.Shares).TruncateInt()
		if actualTokens.LT(totalActiveOnVal) {
			unbondAmt = amt.Mul(actualTokens).Quo(totalActiveOnVal)
			if unbondAmt.IsPositive() && unbondAmt.LT(amt) {
				rec.Amount = unbondAmt.String()
			}
		}
	}

	shares, err := k.stakingKeeper.ValidateUnbondAmount(ctx, vaultAddr, valAddr, unbondAmt)
	if err != nil || shares.GT(del.Shares) {
		shares = del.Shares
		if val, vErr := k.stakingKeeper.GetValidator(ctx, valAddr); vErr == nil {
			effTokens := val.TokensFromSharesTruncated(shares).TruncateInt()
			if effTokens.IsPositive() && effTokens.LT(unbondAmt) {
				rec.Amount = effTokens.String()
			}
		}
	}
	compTime, _, uErr := k.stakingKeeper.Undelegate(ctx, vaultAddr, valAddr, shares)
	if uErr != nil {
		return nil, fmt.Errorf("validator undelegate failed: %w", uErr)
	}
	compUnix := compTime.Unix()

	rec.Status = "UNBONDING"
	rec.UnbondingEndTime = compUnix
	k.SetLock(ctx, rec)
	return &types.MsgUnlockResponse{
		Status:                  "UNBONDING",
		ReleasedAmount:          "0uplan",
		UnbondingCompletionTime: compUnix,
	}, nil
}

func (k Keeper) HarvestPoolStaking(goCtx context.Context, msg *types.MsgHarvestPoolStaking) (*types.MsgHarvestPoolStakingResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	if !k.isAuthorized(msg.Authority, p) {
		return nil, fmt.Errorf("unauthorized")
	}
	valAddr, err := sdk.ValAddressFromBech32(msg.ValidatorAddress)
	if err != nil {
		return nil, err
	}
	rewards, err := k.distrKeeper.WithdrawDelegationRewards(ctx, k.VaultAddress(), valAddr)
	if err != nil {
		return nil, err
	}
	return &types.MsgHarvestPoolStakingResponse{HarvestedAmount: rewards.String()}, nil
}

func (k Keeper) UpdateLockParams(goCtx context.Context, msg *types.MsgUpdateLockParams) (*types.MsgUpdateLockParamsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	if !k.isAuthorized(msg.Authority, p) {
		return nil, fmt.Errorf("unauthorized: %s is not lockvault authority", msg.Authority)
	}
	if msg.Apr_6MBps > 50000 || msg.Apr_12MBps > 50000 {
		return nil, fmt.Errorf("APR bps exceeds safety cap (50000)")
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
	defVal := msg.DefaultValidator
	if defVal == "" {
		defVal = p.DefaultValidator
	}
	if defVal != "" {
		if _, err := sdk.ValAddressFromBech32(defVal); err != nil {
			return nil, fmt.Errorf("invalid default_validator: %w", err)
		}
	}
	minL := p.MinLockUplan
	if msg.MinLockUplan != "" {
		v, err := parseUplanAmount(msg.MinLockUplan)
		if err != nil {
			return nil, fmt.Errorf("invalid min_lock_uplan: %w", err)
		}
		minL = v.String()
	}
	cooldownSec := p.Tier1ReinvestCooldownSeconds
	if cooldownSec == 0 {
		cooldownSec = types.DefaultTier1ReinvestCooldown
	}
	if msg.Tier1ReinvestCooldownSeconds > 0 {
		cooldownSec = msg.Tier1ReinvestCooldownSeconds
	}
	k.SetParams(ctx, types.LockParams{
		AdminAuthority:               adminAuth,
		DefaultValidator:             defVal,
		Apr_6MBps:                    msg.Apr_6MBps,
		Apr_12MBps:                   msg.Apr_12MBps,
		LocksEnabled:                 msg.LocksEnabled,
		MinLockUplan:                 minL,
		RequireCertifiedOperator:     msg.RequireCertifiedOperator,
		Tier1ReinvestCooldownSeconds: cooldownSec,
	})
	return &types.MsgUpdateLockParamsResponse{}, nil
}

func (k Keeper) SetCertifiedOperator(goCtx context.Context, msg *types.MsgSetCertifiedOperator) (*types.MsgSetCertifiedOperatorResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	if !k.isAuthorized(msg.Authority, p) {
		return nil, fmt.Errorf("unauthorized: %s is not lockvault authority", msg.Authority)
	}
	if _, err := sdk.AccAddressFromBech32(msg.OperatorAddress); err != nil {
		return nil, fmt.Errorf("invalid operator address: %w", err)
	}
	k.SetCertifiedOperatorFlag(ctx, msg.OperatorAddress, msg.Certified)
	return &types.MsgSetCertifiedOperatorResponse{}, nil
}

// ReinvestLockRewards allows a Tier-2 certified pool lock owner to compound accrued rewards
// directly into principal on demand at ANY frequency (every block / every second, zero cooldown).
func (k Keeper) ReinvestLockRewards(goCtx context.Context, msg *types.MsgReinvestLockRewards) (*types.MsgReinvestLockRewardsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	rec, found := k.GetLock(ctx, msg.LockId)
	if !found {
		return nil, fmt.Errorf("lock #%d not found", msg.LockId)
	}
	if rec.Owner != msg.Owner {
		return nil, fmt.Errorf("not lock owner")
	}
	if rec.Status != "ACTIVE" {
		return nil, fmt.Errorf("lock #%d is %s: reinvest is only allowed while ACTIVE", msg.LockId, rec.Status)
	}
	now := ctx.BlockTime().Unix()
	if now >= rec.UnlockTime {
		return nil, fmt.Errorf("lock #%d has already matured — call unlock instead of reinvest", msg.LockId)
	}
	p := k.GetParams(ctx)
	reinvested, newPrincipal, err := k.reinvestLockInternal(ctx, p, &rec, now, "manual")
	if err != nil {
		return nil, err
	}
	if !reinvested.IsPositive() {
		return &types.MsgReinvestLockRewardsResponse{
			ReinvestedAmount: "0uplan",
			NewPrincipal:     rec.Amount + "uplan",
		}, nil
	}
	return &types.MsgReinvestLockRewardsResponse{
		ReinvestedAmount: reinvested.String() + "uplan",
		NewPrincipal:     newPrincipal.String() + "uplan",
	}, nil
}

// SetAutoReinvest enables or disables automatic per-block compounding for a Tier-2 pool lock.
func (k Keeper) SetAutoReinvest(goCtx context.Context, msg *types.MsgSetAutoReinvest) (*types.MsgSetAutoReinvestResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	rec, found := k.GetLock(ctx, msg.LockId)
	if !found {
		return nil, fmt.Errorf("lock #%d not found", msg.LockId)
	}
	if rec.Owner != msg.Owner {
		return nil, fmt.Errorf("not lock owner")
	}
	if rec.Status != "ACTIVE" {
		return nil, fmt.Errorf("lock #%d is %s: auto-reinvest can only be changed while ACTIVE", msg.LockId, rec.Status)
	}
	rec.AutoReinvest = msg.AutoReinvest
	k.SetLock(ctx, rec)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"lockvault_set_auto_reinvest",
		sdk.NewAttribute("lock_id", fmt.Sprintf("%d", rec.Id)),
		sdk.NewAttribute("owner", rec.Owner),
		sdk.NewAttribute("auto_reinvest", fmt.Sprintf("%t", rec.AutoReinvest)),
	))
	return &types.MsgSetAutoReinvestResponse{AutoReinvest: rec.AutoReinvest}, nil
}

// --- QUERY SERVER ---

var _ types.QueryServer = Keeper{}

func (k Keeper) PoolStatus(goCtx context.Context, _ *types.QueryPoolStatusRequest) (*types.QueryPoolStatusResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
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

	totLocked := math.ZeroInt()
	var activeCount uint64
	for _, l := range k.GetAllLocks(ctx) {
		if l.Status == "ACTIVE" {
			activeCount++
			if v, ok := math.NewIntFromString(l.Amount); ok {
				totLocked = totLocked.Add(v)
			}
		}
	}

	return &types.QueryPoolStatusResponse{
		Params:             &p,
		VaultAddress:       vaultAddr.String(),
		VaultLiquidUplan:   liquid.String(),
		VaultStakedUplan:   staked.String(),
		TotalLockedUplan:   totLocked.String(),
		ActiveLocksCount:   activeCount,
		CertifiedOperators: k.GetAllCertifiedOperators(ctx),
	}, nil
}

func (k Keeper) LocksByOwner(goCtx context.Context, req *types.QueryLocksByOwnerRequest) (*types.QueryLocksByOwnerResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	var out []*types.LockRecord
	for _, l := range k.GetAllLocks(ctx) {
		if l.Owner == req.Owner {
			out = append(out, l)
		}
	}
	return &types.QueryLocksByOwnerResponse{Locks: out}, nil
}

func (k Keeper) Tier1ReinvestStatus(goCtx context.Context, req *types.QueryTier1ReinvestStatusRequest) (*types.QueryTier1ReinvestStatusResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := k.GetParams(ctx)
	cooldown := k.GetTier1CooldownSeconds(ctx)
	exempt := k.IsCertifiedOperator(ctx, req.Address, p)
	last := k.GetTier1LastReinvest(ctx, req.Address)
	var nextAvail int64
	if !exempt && last > 0 {
		nextAvail = last + int64(cooldown)
	}
	return &types.QueryTier1ReinvestStatusResponse{
		LastReinvestTime:  last,
		NextAvailableTime: nextAvail,
		CooldownSeconds:   cooldown,
		IsExemptOperator:  exempt,
	}, nil
}
