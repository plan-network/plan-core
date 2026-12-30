package types

import (
	"bytes"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func init() {
	cfg := sdk.GetConfig()
	if cfg.GetBech32AccountAddrPrefix() != "plan" {
		cfg.SetBech32PrefixForAccount("plan", "planpub")
		cfg.SetBech32PrefixForValidator("planvaloper", "planvaloperpub")
		cfg.SetBech32PrefixForConsensusNode("planvalcons", "planvalconspub")
	}
}

func TestKeysNoAliasing(t *testing.T) {
	l1 := LockKey(1)
	l2 := LockKey(2)
	if bytes.Equal(l1, l2) {
		t.Fatal("LockKey aliased underlying buffer")
	}
	c1 := CertifiedOperatorKey("plan1aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	c2 := CertifiedOperatorKey("plan1bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	if bytes.Equal(c1, c2) {
		t.Fatal("CertifiedOperatorKey aliased underlying buffer")
	}
}

func TestLockGenesisStateValidate(t *testing.T) {
	validAcc := sdk.AccAddress(bytes.Repeat([]byte{0x22}, 20)).String()

	gs := DefaultGenesisState()
	if err := gs.Validate(); err != nil {
		t.Fatalf("expected default genesis valid, got %v", err)
	}

	gsHighApr := DefaultGenesisState()
	gsHighApr.Params.Apr_12MBps = 50001
	if err := gsHighApr.Validate(); err == nil {
		t.Fatal("expected error for APR above safety cap 50000")
	}

	gsBadAdmin := DefaultGenesisState()
	gsBadAdmin.Params.AdminAuthority = "bad"
	if err := gsBadAdmin.Validate(); err == nil {
		t.Fatal("expected error for invalid admin_authority")
	}

	gsDupID := DefaultGenesisState()
	gsDupID.Locks = []*LockRecord{
		{Id: 1, Owner: validAcc, Amount: "1000"},
		{Id: 1, Owner: validAcc, Amount: "2000"},
	}
	if err := gsDupID.Validate(); err == nil {
		t.Fatal("expected error for duplicate lock id")
	}

	gsNilLock := DefaultGenesisState()
	gsNilLock.Locks = []*LockRecord{nil}
	if err := gsNilLock.Validate(); err == nil {
		t.Fatal("expected error for nil lock")
	}
}
