package simapp

import (
	"testing"
	"time"

	"cosmossdk.io/log"
	"cosmossdk.io/math"
	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/crypto/keys/ed25519"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	lockvaulttypes "github.com/plan-network/plan-core/x/lockvault/types"
)

func TestLockVaultMinterAndAnytimeClaim(t *testing.T) {
	cfg := sdk.GetConfig()
	if cfg.GetBech32AccountAddrPrefix() != "plan" {
		cfg.SetBech32PrefixForAccount("plan", "planpub")
		cfg.SetBech32PrefixForValidator("planvaloper", "planvaloperpub")
		cfg.SetBech32PrefixForConsensusNode("planvalcons", "planvalconspub")
	}

	app := NewSimApp(log.NewNopLogger(), dbm.NewMemDB(), nil, true, simtestutil.NewAppOptionsWithFlagHome(t.TempDir()))

	startTime := time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC)
	ctx := app.BaseApp.NewUncachedContext(false, cmtproto.Header{
		Height:  1,
		ChainID: "plancoin-1",
		Time:    startTime,
	})

	// Configure staking defaults with bond denom = uplan
	sParams := stakingtypes.DefaultParams()
	sParams.BondDenom = "uplan"
	if err := app.StakingKeeper.SetParams(ctx, sParams); err != nil {
		t.Fatalf("set staking params: %v", err)
	}
	if err := app.DistrKeeper.FeePool.Set(ctx, distrtypes.InitialFeePool()); err != nil {
		t.Fatalf("set initial fee pool: %v", err)
	}

	// Create 1 active bonded validator
	valAccKey := secp256k1.GenPrivKey()
	valAccAddr := sdk.AccAddress(valAccKey.PubKey().Address())
	valAddr := sdk.ValAddress(valAccAddr)
	valConsPub := ed25519.GenPrivKey().PubKey()

	val, err := stakingtypes.NewValidator(valAddr.String(), valConsPub, stakingtypes.Description{Moniker: "pool-val-1"})
	if err != nil {
		t.Fatalf("new validator: %v", err)
	}
	val.Status = stakingtypes.Bonded
	val.Tokens = math.NewInt(1_000_000_000_000)
	val.DelegatorShares = math.LegacyNewDec(1_000_000_000_000)
	if err := app.StakingKeeper.SetValidator(ctx, val); err != nil {
		t.Fatalf("set validator: %v", err)
	}
	if err := app.StakingKeeper.SetValidatorByPowerIndex(ctx, val); err != nil {
		t.Fatalf("set val power index: %v", err)
	}
	if err := app.StakingKeeper.Hooks().AfterValidatorCreated(ctx, valAddr); err != nil {
		t.Fatalf("AfterValidatorCreated hook: %v", err)
	}
	// Fund bonded pool to back initial validator tokens
	if err := app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, sdk.NewCoins(sdk.NewCoin("uplan", math.NewInt(1_000_000_000_000)))); err != nil {
		t.Fatalf("mint bonded: %v", err)
	}
	if err := app.BankKeeper.SendCoinsFromModuleToModule(ctx, minttypes.ModuleName, stakingtypes.BondedPoolName, sdk.NewCoins(sdk.NewCoin("uplan", math.NewInt(1_000_000_000_000)))); err != nil {
		t.Fatalf("fund bonded pool: %v", err)
	}

	// Create Pool Hub operator account and fund with 600,000 PLAN (vault buffer stays 0!)
	opKey := secp256k1.GenPrivKey()
	opAddr := sdk.AccAddress(opKey.PubKey().Address())
	app.AccountKeeper.SetAccount(ctx, app.AccountKeeper.NewAccountWithAddress(ctx, opAddr))
	initialOp := math.NewInt(600_000_000_000) // 600,000 PLAN
	if err := app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, sdk.NewCoins(sdk.NewCoin("uplan", initialOp))); err != nil {
		t.Fatalf("mint operator funds: %v", err)
	}
	if err := app.BankKeeper.SendCoinsFromModuleToAccount(ctx, minttypes.ModuleName, opAddr, sdk.NewCoins(sdk.NewCoin("uplan", initialOp))); err != nil {
		t.Fatalf("send operator funds: %v", err)
	}

	// Initialize lockvault module account exactly as live genesis does
	app.LockVaultKeeper.InitGenesis(ctx, *lockvaulttypes.DefaultGenesisState())

	// Gov authority configures Tier-2 Pool rates: 20%/mo (24000 bps) for 6m, 25%/mo (30000 bps) for 12m
	govAddr := authtypes.NewModuleAddress("gov").String()
	_, err = app.LockVaultKeeper.UpdateLockParams(ctx, &lockvaulttypes.MsgUpdateLockParams{
		Authority:                govAddr,
		AdminAuthority:           govAddr,
		DefaultValidator:         valAddr.String(),
		Apr_6MBps:                24000, // 20% / month (240% APR)
		Apr_12MBps:               30000, // 25% / month (300% APR)
		LocksEnabled:             true,
		MinLockUplan:             "250000000000", // 250,000 PLAN
		RequireCertifiedOperator: true,
	})
	if err != nil {
		t.Fatalf("UpdateLockParams failed: %v", err)
	}
	_, err = app.LockVaultKeeper.SetCertifiedOperator(ctx, &lockvaulttypes.MsgSetCertifiedOperator{
		Authority:       govAddr,
		OperatorAddress: opAddr.String(),
		Certified:       true,
	})
	if err != nil {
		t.Fatalf("SetCertifiedOperator failed: %v", err)
	}

	// Verify lockvault module starts with ZERO liquid reward buffer!
	if bal := app.BankKeeper.GetBalance(ctx, app.LockVaultKeeper.VaultAddress(), "uplan").Amount; !bal.IsZero() {
		t.Fatalf("expected 0 initial vault buffer, got %s", bal.String())
	}

	// 1) Create 6-month lock (250,000 PLAN) and 12-month lock (250,000 PLAN)
	resp6, err := app.LockVaultKeeper.CreateLock(ctx, &lockvaulttypes.MsgCreateLock{
		Creator:          opAddr.String(),
		Amount:           "250000000000uplan",
		DurationMonths:   6,
		ValidatorAddress: valAddr.String(),
	})
	if err != nil {
		t.Fatalf("CreateLock 6m failed: %v", err)
	}
	resp12, err := app.LockVaultKeeper.CreateLock(ctx, &lockvaulttypes.MsgCreateLock{
		Creator:          opAddr.String(),
		Amount:           "250000000000uplan",
		DurationMonths:   12,
		ValidatorAddress: valAddr.String(),
	})
	if err != nil {
		t.Fatalf("CreateLock 12m failed: %v", err)
	}

	// Operator should now hold 100,000 PLAN liquid (500,000 PLAN locked & delegated!)
	if got := app.BankKeeper.GetBalance(ctx, opAddr, "uplan").Amount; !got.Equal(math.NewInt(100_000_000_000)) {
		t.Fatalf("expected 100,000 PLAN left on operator, got %s", got.String())
	}

	// 2) Advance 10 days -> Unlock MUST fail (principal locked), ClaimLockRewards MUST succeed via on-chain MintCoins!
	day10Ctx := ctx.WithBlockTime(startTime.Add(10 * 24 * time.Hour))
	if _, err := app.LockVaultKeeper.Unlock(day10Ctx, &lockvaulttypes.MsgUnlock{Owner: opAddr.String(), LockId: resp6.LockId}); err == nil {
		t.Fatalf("expected early Unlock on day 10 to FAIL, but it succeeded")
	}
	if _, err := app.LockVaultKeeper.Unlock(day10Ctx, &lockvaulttypes.MsgUnlock{Owner: opAddr.String(), LockId: resp12.LockId}); err == nil {
		t.Fatalf("expected early Unlock 12m on day 10 to FAIL, but it succeeded")
	}

	supplyBefore := app.BankKeeper.GetSupply(day10Ctx, "uplan").Amount
	claim6D10, err := app.LockVaultKeeper.ClaimLockRewards(day10Ctx, &lockvaulttypes.MsgClaimLockRewards{
		Owner:  opAddr.String(),
		LockId: resp6.LockId,
	})
	if err != nil {
		t.Fatalf("ClaimLockRewards 6m on day 10 failed: %v", err)
	}
	claim12D10, err := app.LockVaultKeeper.ClaimLockRewards(day10Ctx, &lockvaulttypes.MsgClaimLockRewards{
		Owner:  opAddr.String(),
		LockId: resp12.LockId,
	})
	if err != nil {
		t.Fatalf("ClaimLockRewards 12m on day 10 failed: %v", err)
	}

	// Exact math check: 250,000 * 240% * 10/365 = 16,438.356164 PLAN; 250,000 * 300% * 10/365 = 20,547.945205 PLAN
	if claim6D10.RewardedAmount != "16438356164uplan" {
		t.Fatalf("unexpected 6m day-10 reward: got %s, want 16438356164uplan", claim6D10.RewardedAmount)
	}
	if claim12D10.RewardedAmount != "20547945205uplan" {
		t.Fatalf("unexpected 12m day-10 reward: got %s, want 20547945205uplan", claim12D10.RewardedAmount)
	}
	supplyAfter := app.BankKeeper.GetSupply(day10Ctx, "uplan").Amount
	wantMinted := math.NewInt(16438356164 + 20547945205)
	if !supplyAfter.Sub(supplyBefore).Equal(wantMinted) {
		t.Fatalf("expected supply increase %s, got %s", wantMinted, supplyAfter.Sub(supplyBefore))
	}

	// Repeat claim at same timestamp MUST return 0uplan (anti-double-claim!)
	dupClaim, err := app.LockVaultKeeper.ClaimLockRewards(day10Ctx, &lockvaulttypes.MsgClaimLockRewards{
		Owner:  opAddr.String(),
		LockId: resp6.LockId,
	})
	if err != nil || dupClaim.RewardedAmount != "0uplan" {
		t.Fatalf("expected 0uplan on duplicate same-second claim, got %+v err=%v", dupClaim, err)
	}

	// 3) Advance to Day 30 (+20 more days) -> Claim again smoothly!
	day30Ctx := ctx.WithBlockTime(startTime.Add(30 * 24 * time.Hour))
	claim6D30, err := app.LockVaultKeeper.ClaimLockRewards(day30Ctx, &lockvaulttypes.MsgClaimLockRewards{
		Owner:  opAddr.String(),
		LockId: resp6.LockId,
	})
	if err != nil || claim6D30.RewardedAmount != "32876712328uplan" {
		t.Fatalf("unexpected 6m day-30 reward: got %+v err=%v", claim6D30, err)
	}
	claim12D30, err := app.LockVaultKeeper.ClaimLockRewards(day30Ctx, &lockvaulttypes.MsgClaimLockRewards{
		Owner:  opAddr.String(),
		LockId: resp12.LockId,
	})
	if err != nil || claim12D30.RewardedAmount != "41095890410uplan" {
		t.Fatalf("unexpected 12m day-30 reward: got %+v err=%v", claim12D30, err)
	}

	// 4) Test x/gov rate adjustment DOWN to 0% AND UP to 30%/mo (36000 bps)!
	_, err = app.LockVaultKeeper.UpdateLockParams(day30Ctx, &lockvaulttypes.MsgUpdateLockParams{
		Authority:                govAddr,
		AdminAuthority:           govAddr,
		DefaultValidator:         valAddr.String(),
		Apr_6MBps:                0, // Paused to 0%
		Apr_12MBps:               30000,
		LocksEnabled:             true,
		MinLockUplan:             "250000000000",
		RequireCertifiedOperator: true,
	})
	if err != nil {
		t.Fatalf("UpdateLockParams down to 0 failed: %v", err)
	}
	day40Ctx := ctx.WithBlockTime(startTime.Add(40 * 24 * time.Hour))
	claimZero, err := app.LockVaultKeeper.ClaimLockRewards(day40Ctx, &lockvaulttypes.MsgClaimLockRewards{
		Owner:  opAddr.String(),
		LockId: resp6.LockId,
	})
	if err != nil || claimZero.RewardedAmount != "0uplan" {
		t.Fatalf("expected 0uplan while rate=0, got %+v err=%v", claimZero, err)
	}

	// Now raise 6m rate UP to 36000 bps (30%/mo) and verify x/gov can scale UP too!
	_, err = app.LockVaultKeeper.UpdateLockParams(day40Ctx, &lockvaulttypes.MsgUpdateLockParams{
		Authority:                govAddr,
		AdminAuthority:           govAddr,
		DefaultValidator:         valAddr.String(),
		Apr_6MBps:                36000,
		Apr_12MBps:               30000,
		LocksEnabled:             true,
		MinLockUplan:             "250000000000",
		RequireCertifiedOperator: true,
	})
	if err != nil {
		t.Fatalf("UpdateLockParams up to 36000 failed: %v", err)
	}
	// Reset LastClaimTime at day 40 by checking day 50 accrual from day 30 (20 days at 36000 bps)
	day50Ctx := ctx.WithBlockTime(startTime.Add(50 * 24 * time.Hour))
	claimUp, err := app.LockVaultKeeper.ClaimLockRewards(day50Ctx, &lockvaulttypes.MsgClaimLockRewards{
		Owner:  opAddr.String(),
		LockId: resp6.LockId,
	})
	if err != nil || claimUp.RewardedAmount == "0uplan" {
		t.Fatalf("expected positive reward after x/gov scale UP, got %+v err=%v", claimUp, err)
	}

	// 5) Mature Day 181 -> Unlock 6m lock MUST succeed, pay remaining minted rewards, and enter UNBONDING!
	day181Ctx := ctx.WithBlockTime(startTime.Add(181 * 24 * time.Hour))
	unlockResp, err := app.LockVaultKeeper.Unlock(day181Ctx, &lockvaulttypes.MsgUnlock{
		Owner:  opAddr.String(),
		LockId: resp6.LockId,
	})
	if err != nil || unlockResp.Status != "UNBONDING" {
		t.Fatalf("expected Unlock on day 181 -> UNBONDING, got %+v err=%v", unlockResp, err)
	}

	_ = abci.ResponseFinalizeBlock{}
	t.Logf("PASS: 6m D10=%s, 12m D10=%s, 6m D30=%s, 12m D30=%s, UpClaim=%s, D181=%s",
		claim6D10.RewardedAmount, claim12D10.RewardedAmount, claim6D30.RewardedAmount, claim12D30.RewardedAmount, claimUp.RewardedAmount, unlockResp.Status)
}

func TestLockVaultMinterAutoHealExistingAccount(t *testing.T) {
	cfg := sdk.GetConfig()
	if cfg.GetBech32AccountAddrPrefix() != "plan" {
		cfg.SetBech32PrefixForAccount("plan", "planpub")
		cfg.SetBech32PrefixForValidator("planvaloper", "planvaloperpub")
		cfg.SetBech32PrefixForConsensusNode("planvalcons", "planvalconspub")
	}

	app := NewSimApp(log.NewNopLogger(), dbm.NewMemDB(), nil, true, simtestutil.NewAppOptionsWithFlagHome(t.TempDir()))
	ctx := app.BaseApp.NewUncachedContext(false, cmtproto.Header{
		Height:  32464,
		ChainID: "plancoin-2-test-1",
		Time:    time.Date(2026, 12, 28, 16, 0, 0, 0, time.UTC),
	})

	// Simulate pre-v2.0.2 chain state: lockvault ModuleAccount exists with EMPTY permissions []
	legacyAcc := authtypes.NewEmptyModuleAccount(lockvaulttypes.ModuleName)
	legacyAccI := app.AccountKeeper.NewAccount(ctx, legacyAcc).(sdk.ModuleAccountI)
	app.AccountKeeper.SetModuleAccount(ctx, legacyAccI)

	before := app.AccountKeeper.GetModuleAccount(ctx, lockvaulttypes.ModuleName)
	if before.HasPermission(authtypes.Minter) {
		t.Fatalf("expected legacy account to lack minter permission before EndBlocker")
	}

	// EndBlocker must NOT mutate x/auth on blocks without minting (preserves historical AppHash on blocksync!)
	if err := app.LockVaultKeeper.EndBlocker(ctx); err != nil {
		t.Fatalf("EndBlocker failed: %v", err)
	}
	stillBefore := app.AccountKeeper.GetModuleAccount(ctx, lockvaulttypes.ModuleName)
	if stillBefore.HasPermission(authtypes.Minter) {
		t.Fatalf("EndBlocker must not mutate legacy account on idle blocks")
	}

	// Set up bonded validator + certified operator + 1 active lock, then call real ClaimLockRewards:
	// ensureRewardLiquidity must atomically add authtypes.Minter preserving AccountNumber and mint cleanly.
	origAccNum := stillBefore.GetAccountNumber()
	sParams := stakingtypes.DefaultParams()
	sParams.BondDenom = "uplan"
	if err := app.StakingKeeper.SetParams(ctx, sParams); err != nil {
		t.Fatalf("set staking params: %v", err)
	}
	if err := app.DistrKeeper.FeePool.Set(ctx, distrtypes.InitialFeePool()); err != nil {
		t.Fatalf("set fee pool: %v", err)
	}
	valAccKey := secp256k1.GenPrivKey()
	valAddr := sdk.ValAddress(sdk.AccAddress(valAccKey.PubKey().Address()))
	val, err := stakingtypes.NewValidator(valAddr.String(), ed25519.GenPrivKey().PubKey(), stakingtypes.Description{Moniker: "heal-val"})
	if err != nil {
		t.Fatalf("new validator: %v", err)
	}
	val.Status = stakingtypes.Bonded
	val.Tokens = math.NewInt(1_000_000_000_000)
	val.DelegatorShares = math.LegacyNewDec(1_000_000_000_000)
	_ = app.StakingKeeper.SetValidator(ctx, val)
	_ = app.StakingKeeper.SetValidatorByPowerIndex(ctx, val)
	_ = app.StakingKeeper.Hooks().AfterValidatorCreated(ctx, valAddr)
	_ = app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, sdk.NewCoins(sdk.NewCoin("uplan", math.NewInt(1_300_000_000_000))))
	_ = app.BankKeeper.SendCoinsFromModuleToModule(ctx, minttypes.ModuleName, stakingtypes.BondedPoolName, sdk.NewCoins(sdk.NewCoin("uplan", math.NewInt(1_000_000_000_000))))

	opAddr := sdk.AccAddress(secp256k1.GenPrivKey().PubKey().Address())
	app.AccountKeeper.SetAccount(ctx, app.AccountKeeper.NewAccountWithAddress(ctx, opAddr))
	_ = app.BankKeeper.SendCoinsFromModuleToAccount(ctx, minttypes.ModuleName, opAddr, sdk.NewCoins(sdk.NewCoin("uplan", math.NewInt(300_000_000_000))))

	govAddr := authtypes.NewModuleAddress("gov").String()
	app.LockVaultKeeper.InitGenesis(ctx, *lockvaulttypes.DefaultGenesisState())
	_, err = app.LockVaultKeeper.SetCertifiedOperator(ctx, &lockvaulttypes.MsgSetCertifiedOperator{
		Authority:       govAddr,
		OperatorAddress: opAddr.String(),
		Certified:       true,
	})
	if err != nil {
		t.Fatalf("SetCertifiedOperator: %v", err)
	}
	lockResp, err := app.LockVaultKeeper.CreateLock(ctx, &lockvaulttypes.MsgCreateLock{
		Creator:          opAddr.String(),
		Amount:           "250000000000uplan",
		DurationMonths:   6,
		ValidatorAddress: valAddr.String(),
	})
	if err != nil {
		t.Fatalf("CreateLock: %v", err)
	}

	laterCtx := ctx.WithBlockTime(ctx.BlockTime().Add(24 * time.Hour))
	claimResp, err := app.LockVaultKeeper.ClaimLockRewards(laterCtx, &lockvaulttypes.MsgClaimLockRewards{
		Owner:  opAddr.String(),
		LockId: lockResp.LockId,
	})
	if err != nil || claimResp.RewardedAmount == "0uplan" {
		t.Fatalf("ClaimLockRewards failed on legacy module account: resp=%+v err=%v", claimResp, err)
	}
	after := app.AccountKeeper.GetModuleAccount(laterCtx, lockvaulttypes.ModuleName)
	if !after.HasPermission(authtypes.Minter) {
		t.Fatalf("expected upgraded lockvault account to have minter permission, got %v", after.GetPermissions())
	}
	if after.GetAccountNumber() != origAccNum {
		t.Fatalf("account number changed: got %d want %d", after.GetAccountNumber(), origAccNum)
	}
}
