package simapp

import (
	"testing"
	"time"

	"cosmossdk.io/log"
	"cosmossdk.io/math"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/crypto/keys/ed25519"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/authz"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	lockvaulttypes "github.com/plan-network/plan-core/x/lockvault/types"
)

// Minimal sdk.Tx wrapper backed by real TxBuilder so AnteHandle receives a standard Cosmos SDK tx.
func buildTestTx(t *testing.T, app *SimApp, msgs ...sdk.Msg) sdk.Tx {
	t.Helper()
	tb := app.TxConfig().NewTxBuilder()
	if err := tb.SetMsgs(msgs...); err != nil {
		t.Fatalf("SetMsgs: %v", err)
	}
	return tb.GetTx()
}

func TestTwoTierReinvestPolicyEndToEnd(t *testing.T) {
	cfg := sdk.GetConfig()
	if cfg.GetBech32AccountAddrPrefix() != "plan" {
		cfg.SetBech32PrefixForAccount("plan", "planpub")
		cfg.SetBech32PrefixForValidator("planvaloper", "planvaloperpub")
		cfg.SetBech32PrefixForConsensusNode("planvalcons", "planvalconspub")
	}

	app := NewSimApp(log.NewNopLogger(), dbm.NewMemDB(), nil, true, simtestutil.NewAppOptionsWithFlagHome(t.TempDir()))
	startTime := time.Date(2027, 1, 15, 10, 0, 0, 0, time.UTC)
	ctx := app.BaseApp.NewUncachedContext(false, cmtproto.Header{
		Height:  10,
		ChainID: "plancoin-1",
		Time:    startTime,
	})

	sParams := stakingtypes.DefaultParams()
	sParams.BondDenom = "uplan"
	if err := app.StakingKeeper.SetParams(ctx, sParams); err != nil {
		t.Fatalf("set staking params: %v", err)
	}
	if err := app.DistrKeeper.FeePool.Set(ctx, distrtypes.InitialFeePool()); err != nil {
		t.Fatalf("set fee pool: %v", err)
	}

	// Setup active bonded validator
	valAccAddr := sdk.AccAddress(secp256k1.GenPrivKey().PubKey().Address())
	valAddr := sdk.ValAddress(valAccAddr)
	val, err := stakingtypes.NewValidator(valAddr.String(), ed25519.GenPrivKey().PubKey(), stakingtypes.Description{Moniker: "plan-pool-val"})
	if err != nil {
		t.Fatalf("new validator: %v", err)
	}
	val.Status = stakingtypes.Bonded
	val.Tokens = math.NewInt(1_000_000_000_000)
	val.DelegatorShares = math.LegacyNewDec(1_000_000_000_000)
	_ = app.StakingKeeper.SetValidator(ctx, val)
	_ = app.StakingKeeper.SetValidatorByPowerIndex(ctx, val)
	_ = app.StakingKeeper.Hooks().AfterValidatorCreated(ctx, valAddr)
	_ = app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, sdk.NewCoins(sdk.NewCoin("uplan", math.NewInt(1_000_000_000_000))))
	_ = app.BankKeeper.SendCoinsFromModuleToModule(ctx, minttypes.ModuleName, stakingtypes.BondedPoolName, sdk.NewCoins(sdk.NewCoin("uplan", math.NewInt(1_000_000_000_000))))

	// Setup Tier-2 Pool Operator + Tier-1 Regular User + Bot Grantee
	poolOpAddr := sdk.AccAddress(secp256k1.GenPrivKey().PubKey().Address())
	regularUserAddr := sdk.AccAddress(secp256k1.GenPrivKey().PubKey().Address())
	botAddr := sdk.AccAddress(secp256k1.GenPrivKey().PubKey().Address())
	for _, a := range []sdk.AccAddress{poolOpAddr, regularUserAddr, botAddr} {
		app.AccountKeeper.SetAccount(ctx, app.AccountKeeper.NewAccountWithAddress(ctx, a))
	}
	_ = app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, sdk.NewCoins(sdk.NewCoin("uplan", math.NewInt(600_000_000_000))))
	_ = app.BankKeeper.SendCoinsFromModuleToAccount(ctx, minttypes.ModuleName, poolOpAddr, sdk.NewCoins(sdk.NewCoin("uplan", math.NewInt(600_000_000_000))))
	_ = app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, sdk.NewCoins(sdk.NewCoin("uplan", math.NewInt(10_000_000_000))))
	_ = app.BankKeeper.SendCoinsFromModuleToAccount(ctx, minttypes.ModuleName, regularUserAddr, sdk.NewCoins(sdk.NewCoin("uplan", math.NewInt(10_000_000_000))))

	app.LockVaultKeeper.InitGenesis(ctx, *lockvaulttypes.DefaultGenesisState())
	govAddr := authtypes.NewModuleAddress("gov").String()
	_, err = app.LockVaultKeeper.UpdateLockParams(ctx, &lockvaulttypes.MsgUpdateLockParams{
		Authority:                    govAddr,
		AdminAuthority:               govAddr,
		DefaultValidator:             valAddr.String(),
		Apr_6MBps:                    24000, // 20%/mo
		Apr_12MBps:                   30000, // 25%/mo
		LocksEnabled:                 true,
		MinLockUplan:                 "250000000000",
		RequireCertifiedOperator:     true,
		Tier1ReinvestCooldownSeconds: 43200, // 12 hours for regular Tier-1 wallets
	})
	if err != nil {
		t.Fatalf("UpdateLockParams: %v", err)
	}
	_, err = app.LockVaultKeeper.SetCertifiedOperator(ctx, &lockvaulttypes.MsgSetCertifiedOperator{
		Authority:       govAddr,
		OperatorAddress: poolOpAddr.String(),
		Certified:       true,
	})
	if err != nil {
		t.Fatalf("SetCertifiedOperator: %v", err)
	}

	// =========================================================================
	// PART 1: TIER-2 POOL VAULT — MANUAL EVERY-SECOND & AUTO PER-BLOCK REINVEST
	// =========================================================================

	// 1A) Manual reinvest every 5 seconds (ZERO cooldown!)
	lockManual, err := app.LockVaultKeeper.CreateLock(ctx, &lockvaulttypes.MsgCreateLock{
		Creator:          poolOpAddr.String(),
		Amount:           "250000000000uplan",
		DurationMonths:   6,
		ValidatorAddress: valAddr.String(),
		AutoReinvest:     false,
	})
	if err != nil {
		t.Fatalf("CreateLock manual: %v", err)
	}

	// +5 seconds -> manual reinvest #1 MUST succeed!
	t5 := ctx.WithBlockTime(startTime.Add(5 * time.Second))
	r1, err := app.LockVaultKeeper.ReinvestLockRewards(t5, &lockvaulttypes.MsgReinvestLockRewards{
		Owner:  poolOpAddr.String(),
		LockId: lockManual.LockId,
	})
	if err != nil || r1.ReinvestedAmount == "0uplan" {
		t.Fatalf("expected positive Tier-2 manual reinvest at +5s, got %+v err=%v", r1, err)
	}

	// +6 seconds (literally 1 SECOND later!) -> manual reinvest #2 MUST also succeed!
	t6 := ctx.WithBlockTime(startTime.Add(6 * time.Second))
	r2, err := app.LockVaultKeeper.ReinvestLockRewards(t6, &lockvaulttypes.MsgReinvestLockRewards{
		Owner:  poolOpAddr.String(),
		LockId: lockManual.LockId,
	})
	if err != nil || r2.ReinvestedAmount == "0uplan" {
		t.Fatalf("expected positive Tier-2 manual reinvest 1 second later (+6s), got %+v err=%v", r2, err)
	}

	// 1B) Automatic per-block reinvest in EndBlocker!
	lockAuto, err := app.LockVaultKeeper.CreateLock(ctx, &lockvaulttypes.MsgCreateLock{
		Creator:          poolOpAddr.String(),
		Amount:           "250000000000uplan",
		DurationMonths:   12,
		ValidatorAddress: valAddr.String(),
		AutoReinvest:     true,
	})
	if err != nil {
		t.Fatalf("CreateLock auto: %v", err)
	}
	prevPrincipal := math.NewInt(250_000_000_000)
	for step := 1; step <= 3; step++ {
		blkCtx := ctx.WithBlockHeight(int64(10 + step)).WithBlockTime(startTime.Add(time.Duration(step*5) * time.Second))
		if err := app.LockVaultKeeper.EndBlocker(blkCtx); err != nil {
			t.Fatalf("EndBlocker step %d failed: %v", step, err)
		}
		rec, ok := app.LockVaultKeeper.GetLock(blkCtx, lockAuto.LockId)
		if !ok {
			t.Fatalf("auto lock missing")
		}
		curPrincipal, _ := math.NewIntFromString(rec.Amount)
		if !curPrincipal.GT(prevPrincipal) {
			t.Fatalf("step %d: expected auto-reinvest principal to grow > %s, got %s", step, prevPrincipal, curPrincipal)
		}
		prevPrincipal = curPrincipal
	}

	// Toggle auto-reinvest OFF -> then ClaimLockRewards works cleanly!
	t30 := ctx.WithBlockTime(startTime.Add(30 * time.Second))
	setResp, err := app.LockVaultKeeper.SetAutoReinvest(t30, &lockvaulttypes.MsgSetAutoReinvest{
		Owner:        poolOpAddr.String(),
		LockId:       lockAuto.LockId,
		AutoReinvest: false,
	})
	if err != nil || setResp.AutoReinvest {
		t.Fatalf("SetAutoReinvest(false) failed: %+v err=%v", setResp, err)
	}
	t40 := ctx.WithBlockTime(startTime.Add(40 * time.Second))
	claimAfterToggle, err := app.LockVaultKeeper.ClaimLockRewards(t40, &lockvaulttypes.MsgClaimLockRewards{
		Owner:  poolOpAddr.String(),
		LockId: lockAuto.LockId,
	})
	if err != nil || claimAfterToggle.RewardedAmount == "0uplan" {
		t.Fatalf("ClaimLockRewards after disabling auto-reinvest failed: %+v err=%v", claimAfterToggle, err)
	}

	// =========================================================================
	// PART 2: TIER-1 REGULAR WALLETS — 12H MANUAL ONLY, ZERO AUTO-BOTS!
	// =========================================================================
	guard := NewTier1ReinvestGuardDecorator(app.StakingKeeper, &app.LockVaultKeeper)
	noopNext := func(c sdk.Context, tx sdk.Tx, sim bool) (sdk.Context, error) { return c, nil }

	// 2A) Anti-lazy authz auto-compound bot MUST be blocked for regular wallets!
	exp := startTime.Add(365 * 24 * time.Hour)
	grantMsg, err := authz.NewMsgGrant(regularUserAddr, botAddr, authz.NewGenericAuthorization(sdk.MsgTypeURL(&stakingtypes.MsgDelegate{})), &exp)
	if err != nil {
		t.Fatalf("NewMsgGrant: %v", err)
	}
	if _, err := guard.AnteHandle(ctx, buildTestTx(t, app, grantMsg), false, noopNext); err == nil {
		t.Fatalf("expected Tier-1 authz MsgGrant for MsgDelegate to be BLOCKED")
	}

	execMsg := authz.NewMsgExec(botAddr, []sdk.Msg{
		&stakingtypes.MsgDelegate{
			DelegatorAddress: regularUserAddr.String(),
			ValidatorAddress: valAddr.String(),
			Amount:           sdk.NewCoin("uplan", math.NewInt(1_000_000)),
		},
	})
	if _, err := guard.AnteHandle(ctx, buildTestTx(t, app, &execMsg), false, noopNext); err == nil {
		t.Fatalf("expected Tier-1 authz MsgExec for MsgDelegate to be BLOCKED")
	}

	// 2B) First-time delegate for regular user -> ALLOWED!
	delMsg := &stakingtypes.MsgDelegate{
		DelegatorAddress: regularUserAddr.String(),
		ValidatorAddress: valAddr.String(),
		Amount:           sdk.NewCoin("uplan", math.NewInt(50_000_000)),
	}
	if _, err := guard.AnteHandle(ctx, buildTestTx(t, app, delMsg), false, noopNext); err != nil {
		t.Fatalf("first Tier-1 delegate should succeed: %v", err)
	}
	// Actually perform delegation in staking keeper so existing delegation exists
	if _, err := app.StakingKeeper.Delegate(ctx, regularUserAddr, math.NewInt(50_000_000), stakingtypes.Unbonded, val, true); err != nil {
		t.Fatalf("staking delegate: %v", err)
	}

	// 2C) First manual 1-click reinvest (Withdraw + Delegate) -> ALLOWED!
	wdMsg := &distrtypes.MsgWithdrawDelegatorReward{
		DelegatorAddress: regularUserAddr.String(),
		ValidatorAddress: valAddr.String(),
	}
	reinvTx := buildTestTx(t, app, wdMsg, delMsg)
	if _, err := guard.AnteHandle(ctx, reinvTx, false, noopNext); err != nil {
		t.Fatalf("first manual Tier-1 reinvest should succeed: %v", err)
	}

	// Query Tier1ReinvestStatus MUST show 43200s cooldown & next available = startTime + 12h!
	qStatus, err := app.LockVaultKeeper.Tier1ReinvestStatus(ctx, &lockvaulttypes.QueryTier1ReinvestStatusRequest{
		Address: regularUserAddr.String(),
	})
	if err != nil || qStatus.CooldownSeconds != 43200 || qStatus.IsExemptOperator || qStatus.NextAvailableTime != startTime.Unix()+43200 {
		t.Fatalf("unexpected Tier1ReinvestStatus: %+v err=%v", qStatus, err)
	}

	// 2D) Second manual reinvest 1 minute later -> MUST BE REJECTED!
	ctx1Min := ctx.WithBlockTime(startTime.Add(1 * time.Minute))
	if _, err := guard.AnteHandle(ctx1Min, reinvTx, false, noopNext); err == nil {
		t.Fatalf("expected 2nd Tier-1 reinvest after 1 minute to be BLOCKED")
	}

	// 2E) Second manual reinvest at 11h 59m 59s -> STILL BLOCKED!
	ctxAlmost12h := ctx.WithBlockTime(startTime.Add(12*time.Hour - 1*time.Second))
	if _, err := guard.AnteHandle(ctxAlmost12h, reinvTx, false, noopNext); err == nil {
		t.Fatalf("expected 2nd Tier-1 reinvest at 11h59m59s to be BLOCKED")
	}

	// 2F) Pure WithdrawDelegatorReward (spending rewards) within 12h -> STILL ALLOWED!
	if _, err := guard.AnteHandle(ctx1Min, buildTestTx(t, app, wdMsg), false, noopNext); err != nil {
		t.Fatalf("pure reward withdraw should remain allowed: %v", err)
	}
	// But trying to bypass 12h via 2-step (Delegate right after Withdraw) -> BLOCKED!
	if _, err := guard.AnteHandle(ctx1Min, buildTestTx(t, app, delMsg), false, noopNext); err == nil {
		t.Fatalf("expected 2-step Withdraw->Delegate bypass within 12h to be BLOCKED")
	}

	// 2G) At 12h 00m 00s -> Manual reinvest ALLOWED AGAIN!
	ctx12h := ctx.WithBlockTime(startTime.Add(12 * time.Hour))
	if _, err := guard.AnteHandle(ctx12h, reinvTx, false, noopNext); err != nil {
		t.Fatalf("expected manual Tier-1 reinvest at exactly 12h to SUCCEED, got: %v", err)
	}

	// 2H) Certified Tier-2 Pool Operator is EXEMPT from 12h limit even on x/staking!
	opReinvTx := buildTestTx(t, app,
		&distrtypes.MsgWithdrawDelegatorReward{DelegatorAddress: poolOpAddr.String(), ValidatorAddress: valAddr.String()},
		&stakingtypes.MsgDelegate{DelegatorAddress: poolOpAddr.String(), ValidatorAddress: valAddr.String(), Amount: sdk.NewCoin("uplan", math.NewInt(1_000_000))},
	)
	if _, err := guard.AnteHandle(ctx, opReinvTx, false, noopNext); err != nil {
		t.Fatalf("pool operator reinvest #1 failed: %v", err)
	}
	if _, err := guard.AnteHandle(t5, opReinvTx, false, noopNext); err != nil {
		t.Fatalf("pool operator reinvest #2 (5s later) should be exempt & succeed: %v", err)
	}

	t.Logf("PASS: Tier-2 manual (+5s=%s, +6s=%s) & auto 3 blocks (principal=%s) OK | Tier-1 12h manual cooldown & anti-authz bot guard OK!",
		r1.ReinvestedAmount, r2.ReinvestedAmount, prevPrincipal.String())
}
