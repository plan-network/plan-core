package cli

import (
	"strconv"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/spf13/cobra"

	"github.com/plan-network/plan-core/x/lockvault/types"
)

func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "PlanCoin 2.0 Tier-2 Validator LockVault transactions (250k+ PLAN + Operator License + 6/12m lock)",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}

	lockCmd := &cobra.Command{
		Use:   "lock [amount-uplan] [months:6|12] [optional-validator-addr]",
		Short: "Lock >=250,000 PLAN for 6 or 12 months in Tier-2 Validator Pool (requires Certified Operator / Active Validator)",
		Args:  cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			months, err := strconv.ParseUint(args[1], 10, 64)
			if err != nil {
				return err
			}
			val := ""
			if len(args) == 3 {
				val = args[2]
			}
			autoReinv, _ := cmd.Flags().GetBool("auto-reinvest")
			msg := &types.MsgCreateLock{
				Creator:          clientCtx.GetFromAddress().String(),
				Amount:           args[0],
				DurationMonths:   months,
				ValidatorAddress: val,
				AutoReinvest:     autoReinv,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	lockCmd.Flags().Bool("auto-reinvest", false, "Enable automatic per-block compounding for this Tier-2 pool lock")
	flags.AddTxFlagsToCmd(lockCmd)

	claimCmd := &cobra.Command{
		Use:   "claim-rewards [lock-id]",
		Short: "Claim accrued Tier-2 rewards for an active lock",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return err
			}
			msg := &types.MsgClaimLockRewards{
				Owner:  clientCtx.GetFromAddress().String(),
				LockId: id,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(claimCmd)

	unlockCmd := &cobra.Command{
		Use:   "unlock [lock-id]",
		Short: "Unlock principal after 6 or 12 month maturity",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return err
			}
			msg := &types.MsgUnlock{
				Owner:  clientCtx.GetFromAddress().String(),
				LockId: id,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(unlockCmd)

	certifyCmd := &cobra.Command{
		Use:   "certify-operator [operator-address] [certified:true|false] [optional-note]",
		Short: "Grant or revoke Certified Pool Hub / Validator Operator license for Tier-2 LockVault",
		Args:  cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			cert, err := strconv.ParseBool(args[1])
			if err != nil {
				return err
			}
			note := ""
			if len(args) == 3 {
				note = args[2]
			}
			msg := &types.MsgSetCertifiedOperator{
				Authority:       clientCtx.GetFromAddress().String(),
				OperatorAddress: args[0],
				Certified:       cert,
				Note:            note,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(certifyCmd)

	paramsCmd := &cobra.Command{
		Use:   "update-params [admin-addr] [default-val] [apr-6m-bps] [apr-12m-bps] [enabled:true|false] [min-lock-uplan] [require-cert:true|false]",
		Short: "Smoothly update Tier-2 APR rates (down to 0%), min threshold (e.g. 250000000000), and operator license gate",
		Args:  cobra.RangeArgs(5, 7),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			apr6, err := strconv.ParseUint(args[2], 10, 64)
			if err != nil {
				return err
			}
			apr12, err := strconv.ParseUint(args[3], 10, 64)
			if err != nil {
				return err
			}
			en, err := strconv.ParseBool(args[4])
			if err != nil {
				return err
			}
			minLock := "250000000000"
			if len(args) >= 6 {
				minLock = args[5]
			}
			reqCert := true
			if len(args) >= 7 {
				reqCert, err = strconv.ParseBool(args[6])
				if err != nil {
					return err
				}
			}
			msg := &types.MsgUpdateLockParams{
				Authority:                clientCtx.GetFromAddress().String(),
				AdminAuthority:           args[0],
				DefaultValidator:         args[1],
				Apr_6MBps:                apr6,
				Apr_12MBps:               apr12,
				LocksEnabled:             en,
				MinLockUplan:             minLock,
				RequireCertifiedOperator: reqCert,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(paramsCmd)

	harvestCmd := &cobra.Command{
		Use:   "harvest-staking [validator-addr]",
		Short: "Harvest validator PoS staking rewards accrued inside the LockVault pool",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			msg := &types.MsgHarvestPoolStaking{
				Authority:        clientCtx.GetFromAddress().String(),
				ValidatorAddress: args[0],
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(harvestCmd)

	reinvestCmd := &cobra.Command{
		Use:   "reinvest-rewards [lock-id]",
		Short: "Compound accrued Tier-2 pool rewards directly into principal (available every block, no cooldown)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return err
			}
			msg := &types.MsgReinvestLockRewards{
				Owner:  clientCtx.GetFromAddress().String(),
				LockId: id,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(reinvestCmd)

	autoReinvestCmd := &cobra.Command{
		Use:   "set-auto-reinvest [lock-id] [true|false]",
		Short: "Enable or disable automatic per-block compounding for a Tier-2 pool lock",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return err
			}
			enabled, err := strconv.ParseBool(args[1])
			if err != nil {
				return err
			}
			msg := &types.MsgSetAutoReinvest{
				Owner:        clientCtx.GetFromAddress().String(),
				LockId:       id,
				AutoReinvest: enabled,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(autoReinvestCmd)

	cmd.AddCommand(lockCmd, claimCmd, unlockCmd, certifyCmd, paramsCmd, harvestCmd, reinvestCmd, autoReinvestCmd)
	return cmd
}

func GetQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "Querying commands for PlanCoin 2.0 Tier-2 LockVault",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}

	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Query LockVault pool status, staked mining balance, min threshold, and certified operators",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			qc := types.NewQueryClient(clientCtx)
			res, err := qc.PoolStatus(cmd.Context(), &types.QueryPoolStatusRequest{})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(statusCmd)

	locksCmd := &cobra.Command{
		Use:   "locks [owner-address]",
		Short: "Query all 6/12-month locks owned by an address",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			qc := types.NewQueryClient(clientCtx)
			res, err := qc.LocksByOwner(cmd.Context(), &types.QueryLocksByOwnerRequest{Owner: args[0]})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(locksCmd)

	tier1CooldownCmd := &cobra.Command{
		Use:   "tier1-cooldown [address]",
		Short: "Query 12-hour manual reinvest cooldown status for a regular Tier-1 wallet",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			qc := types.NewQueryClient(clientCtx)
			res, err := qc.Tier1ReinvestStatus(cmd.Context(), &types.QueryTier1ReinvestStatusRequest{Address: args[0]})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(tier1CooldownCmd)

	cmd.AddCommand(statusCmd, locksCmd, tier1CooldownCmd)
	return cmd
}
