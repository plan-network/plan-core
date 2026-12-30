package main

import (
	"os"

	"cosmossdk.io/log"

	svrcmd "github.com/cosmos/cosmos-sdk/server/cmd"
	sdk "github.com/cosmos/cosmos-sdk/types"

	planapp "github.com/plan-network/plan-core/app"
	"github.com/plan-network/plan-core/cmd/pland/cmd"
)

func initPlanNetworkConfig() {
	sdk.DefaultBondDenom = "uplan"
	cfg := sdk.GetConfig()
	cfg.SetBech32PrefixForAccount("plan", "planpub")
	cfg.SetBech32PrefixForValidator("planvaloper", "planvaloperpub")
	cfg.SetBech32PrefixForConsensusNode("planvalcons", "planvalconspub")
	cfg.Seal()
}

func main() {
	initPlanNetworkConfig()
	rootCmd := cmd.NewRootCmd()
	if err := svrcmd.Execute(rootCmd, "PLAN", planapp.DefaultNodeHome); err != nil {
		log.NewLogger(rootCmd.OutOrStderr()).Error("failure when running pland", "err", err)
		os.Exit(1)
	}
}
