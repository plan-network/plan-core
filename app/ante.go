package simapp

import (
	"errors"
	"fmt"

	circuitante "cosmossdk.io/x/circuit/ante"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/x/auth/ante"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/authz"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	ibcante "github.com/cosmos/ibc-go/v8/modules/core/ante"
	"github.com/cosmos/ibc-go/v8/modules/core/keeper"

	claimtypes "github.com/plan-network/plan-core/x/claim/types"
	lockvaultkeeper "github.com/plan-network/plan-core/x/lockvault/keeper"
	lockvaulttypes "github.com/plan-network/plan-core/x/lockvault/types"
)

// HandlerOptions are the options required for constructing a default SDK AnteHandler.
type HandlerOptions struct {
	ante.HandlerOptions
	CircuitKeeper   circuitante.CircuitBreaker
	IBCKeeper       *keeper.Keeper
	StakingKeeper   *stakingkeeper.Keeper
	LockVaultKeeper *lockvaultkeeper.Keeper
}

// Tier1ReinvestGuardDecorator enforces PlanCoin 2.0's two-tier reinvest policy on-chain:
//   - Tier-2 Certified Pool Vaults (x/lockvault): unlimited manual or automatic per-block reinvest.
//   - Tier-1 Regular Wallets (x/staking): manual reinvest ONLY (x/authz auto-compound bots are
//     blocked) and strictly once every 12 hours (configurable via x/gov).
type Tier1ReinvestGuardDecorator struct {
	stakingKeeper   *stakingkeeper.Keeper
	lockVaultKeeper *lockvaultkeeper.Keeper
}

func NewTier1ReinvestGuardDecorator(sk *stakingkeeper.Keeper, lk *lockvaultkeeper.Keeper) Tier1ReinvestGuardDecorator {
	return Tier1ReinvestGuardDecorator{
		stakingKeeper:   sk,
		lockVaultKeeper: lk,
	}
}

func isStakingOrRewardTypeURL(url string) bool {
	return url == sdk.MsgTypeURL(&stakingtypes.MsgDelegate{}) ||
		url == sdk.MsgTypeURL(&distrtypes.MsgWithdrawDelegatorReward{})
}

func (d Tier1ReinvestGuardDecorator) AnteHandle(ctx sdk.Context, tx sdk.Tx, simulate bool, next sdk.AnteHandler) (sdk.Context, error) {
	if d.lockVaultKeeper == nil || ctx.BlockHeight() <= 1 {
		return next(ctx, tx, simulate)
	}

	p := d.lockVaultKeeper.GetParams(ctx)
	cooldown := int64(d.lockVaultKeeper.GetTier1CooldownSeconds(ctx))
	now := ctx.BlockTime().Unix()
	vaultAddr := authtypes.NewModuleAddress(lockvaulttypes.ModuleName).String()
	claimAddr := authtypes.NewModuleAddress(claimtypes.ModuleName).String()
	isDeliver := !ctx.IsCheckTx() && !ctx.IsReCheckTx() && !simulate

	isExempt := func(addr string) bool {
		if addr == "" || addr == vaultAddr || addr == claimAddr {
			return true
		}
		return d.lockVaultKeeper.IsCertifiedOperator(ctx, addr, p)
	}

	hasWithdraw := make(map[string]bool)
	delegateVals := make(map[string][]string)

	for _, msg := range tx.GetMsgs() {
		switch m := msg.(type) {
		case *authz.MsgGrant:
			// Anti-lazy auto-bot guard: regular Tier-1 wallets cannot grant auto-compound rights to bots.
			if !isExempt(m.Granter) {
				if auth, err := m.GetAuthorization(); err == nil && auth != nil {
					if isStakingOrRewardTypeURL(auth.MsgTypeURL()) {
						return ctx, fmt.Errorf("tier-1 wallets cannot grant automated reinvest/staking to bots (manual reinvest once every 12 hours only)")
					}
				} else if m.Grant.Authorization != nil && isStakingOrRewardTypeURL(m.Grant.Authorization.TypeUrl) {
					return ctx, fmt.Errorf("tier-1 wallets cannot grant automated reinvest/staking to bots (manual reinvest once every 12 hours only)")
				}
			}
		case *authz.MsgExec:
			// Block any x/authz execution of staking/reward-claim on behalf of a regular Tier-1 wallet.
			for _, anyMsg := range m.Msgs {
				if anyMsg == nil {
					continue
				}
				switch im := anyMsg.GetCachedValue().(type) {
				case *stakingtypes.MsgDelegate:
					if !isExempt(im.DelegatorAddress) {
						return ctx, fmt.Errorf("tier-1 wallets prohibit automated authz reinvest bots (manual reinvest once every 12 hours only)")
					}
				case *distrtypes.MsgWithdrawDelegatorReward:
					if !isExempt(im.DelegatorAddress) {
						return ctx, fmt.Errorf("tier-1 wallets prohibit automated authz reward-claim bots (manual reinvest once every 12 hours only)")
					}
				default:
					if isStakingOrRewardTypeURL(anyMsg.TypeUrl) && !isExempt(m.Grantee) {
						return ctx, fmt.Errorf("tier-1 wallets prohibit automated authz reinvest bots (manual reinvest once every 12 hours only)")
					}
				}
			}
		case *distrtypes.MsgWithdrawDelegatorReward:
			hasWithdraw[m.DelegatorAddress] = true
		case *stakingtypes.MsgDelegate:
			delegateVals[m.DelegatorAddress] = append(delegateVals[m.DelegatorAddress], m.ValidatorAddress)
		}
	}

	// Collect all unique Tier-1 delegators touched by withdraw/delegate in this tx.
	seen := make(map[string]bool)
	for addr := range hasWithdraw {
		seen[addr] = true
	}
	for addr := range delegateVals {
		seen[addr] = true
	}

	for addr := range seen {
		if isExempt(addr) {
			continue
		}
		wd := hasWithdraw[addr]
		vals := delegateVals[addr]
		del := len(vals) > 0
		lastReinv := d.lockVaultKeeper.GetTier1LastReinvest(ctx, addr)
		lastWd := d.lockVaultKeeper.GetTier1LastWithdraw(ctx, addr)

		if wd && del {
			// Case 1: 1-Click Compound (Withdraw + Delegate in one tx)
			if lastReinv > 0 && now-lastReinv < cooldown {
				rem := cooldown - (now - lastReinv)
				return ctx, fmt.Errorf("tier-1 manual reinvest is allowed once every 12 hours (%d seconds remaining)", rem)
			}
			if isDeliver {
				d.lockVaultKeeper.SetTier1LastReinvest(ctx, addr, now)
			}
			continue
		}

		if wd && !del {
			// Case 2: Pure reward withdrawal to liquid balance — always allowed, records timestamp
			// so a follow-up MsgDelegate cannot bypass the 12-hour reinvest cooldown.
			if isDeliver {
				d.lockVaultKeeper.SetTier1LastWithdraw(ctx, addr, now)
			}
			continue
		}

		if del && !wd {
			// Case 3: Pure MsgDelegate — check for 2-step reinvest or rapid Cosmos auto-claim loop
			hasExistingDel := false
			if d.stakingKeeper != nil {
				if accAddr, err := sdk.AccAddressFromBech32(addr); err == nil {
					for _, valStr := range vals {
						if valAddr, err := sdk.ValAddressFromBech32(valStr); err == nil {
							if existing, err := d.stakingKeeper.GetDelegation(ctx, accAddr, valAddr); err == nil && existing.Shares.IsPositive() {
								hasExistingDel = true
								break
							}
						}
					}
				}
			}

			recentWithdraw := lastWd > 0 && now-lastWd < cooldown
			if lastReinv > 0 && now-lastReinv < cooldown && (recentWithdraw || hasExistingDel) {
				rem := cooldown - (now - lastReinv)
				return ctx, fmt.Errorf("tier-1 manual reinvest cooldown active: once every 12 hours (%d seconds remaining)", rem)
			}

			if isDeliver {
				if recentWithdraw {
					// User withdrew rewards (manually or via prior Cosmos auto-claim) and is now re-delegating them:
					// count this as their manual reinvest and start the 12-hour timer!
					d.lockVaultKeeper.SetTier1LastReinvest(ctx, addr, now)
				} else if hasExistingDel {
					// Calling MsgDelegate on an existing delegation triggers Cosmos auto-claim to liquid balance;
					// mark lastWithdraw so a rapid second delegate cannot loop-compound faster than 12 hours.
					d.lockVaultKeeper.SetTier1LastWithdraw(ctx, addr, now)
				}
			}
		}
	}

	return next(ctx, tx, simulate)
}

// NewAnteHandler returns an AnteHandler that checks and increments sequence
// numbers, checks signatures & account numbers, deducts fees from the first
// signer, and enforces PlanCoin 2.0's Tier-1 manual 12h reinvest guard.
func NewAnteHandler(options HandlerOptions) (sdk.AnteHandler, error) {
	if options.AccountKeeper == nil {
		return nil, errors.New("account keeper is required for ante builder")
	}

	if options.BankKeeper == nil {
		return nil, errors.New("bank keeper is required for ante builder")
	}

	if options.SignModeHandler == nil {
		return nil, errors.New("sign mode handler is required for ante builder")
	}

	anteDecorators := []sdk.AnteDecorator{
		ante.NewSetUpContextDecorator(), // outermost AnteDecorator. SetUpContext must be called first
		circuitante.NewCircuitBreakerDecorator(options.CircuitKeeper),
		ante.NewExtensionOptionsDecorator(options.ExtensionOptionChecker),
		ante.NewValidateBasicDecorator(),
		ante.NewTxTimeoutHeightDecorator(),
		ante.NewValidateMemoDecorator(options.AccountKeeper),
		ante.NewConsumeGasForTxSizeDecorator(options.AccountKeeper),
		ante.NewDeductFeeDecorator(options.AccountKeeper, options.BankKeeper, options.FeegrantKeeper, options.TxFeeChecker),
		ante.NewSetPubKeyDecorator(options.AccountKeeper), // SetPubKeyDecorator must be called before all signature verification decorators
		ante.NewValidateSigCountDecorator(options.AccountKeeper),
		ante.NewSigGasConsumeDecorator(options.AccountKeeper, options.SigGasConsumer),
		ante.NewSigVerificationDecorator(options.AccountKeeper, options.SignModeHandler),
		ante.NewIncrementSequenceDecorator(options.AccountKeeper),
		ibcante.NewRedundantRelayDecorator(options.IBCKeeper),
		NewTier1ReinvestGuardDecorator(options.StakingKeeper, options.LockVaultKeeper),
	}

	return sdk.ChainAnteDecorators(anteDecorators...), nil
}
