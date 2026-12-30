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

func TestAllocationKeyNoAliasing(t *testing.T) {
	k1 := AllocationKey("plan1aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	k2 := AllocationKey("plan1bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	if bytes.Equal(k1, k2) {
		t.Fatal("AllocationKey aliased underlying buffer")
	}
	if k1[0] != AllocationKeyPrefix[0] || k2[0] != AllocationKeyPrefix[0] {
		t.Fatal("AllocationKey missing prefix byte")
	}
}

func TestGenesisStateValidate(t *testing.T) {
	validAddr := sdk.AccAddress(bytes.Repeat([]byte{0x11}, 20)).String()

	gs := DefaultGenesisState()
	if err := gs.Validate(); err != nil {
		t.Fatalf("expected default genesis valid, got %v", err)
	}

	gsNilAlloc := DefaultGenesisState()
	gsNilAlloc.Allocations = []*Allocation{nil}
	if err := gsNilAlloc.Validate(); err == nil {
		t.Fatal("expected error for nil allocation")
	}

	gsDup := DefaultGenesisState()
	gsDup.Allocations = []*Allocation{
		{UserAddress: validAddr, TotalAllocated: "100", ClaimedAmount: "0"},
		{UserAddress: validAddr, TotalAllocated: "200", ClaimedAmount: "0"},
	}
	if err := gsDup.Validate(); err == nil {
		t.Fatal("expected error for duplicate allocation address")
	}

	gsOverClaim := DefaultGenesisState()
	gsOverClaim.Allocations = []*Allocation{
		{UserAddress: validAddr, TotalAllocated: "100", ClaimedAmount: "150"},
	}
	if err := gsOverClaim.Validate(); err == nil {
		t.Fatal("expected error when claimed_amount > total_allocated")
	}

	gsNeg := DefaultGenesisState()
	gsNeg.Allocations = []*Allocation{
		{UserAddress: validAddr, TotalAllocated: "-5"},
	}
	if err := gsNeg.Validate(); err == nil {
		t.Fatal("expected error for negative total_allocated")
	}

	gsBadAdmin := DefaultGenesisState()
	gsBadAdmin.Params.AdminAuthority = "invalid_addr"
	if err := gsBadAdmin.Validate(); err == nil {
		t.Fatal("expected error for invalid admin_authority")
	}
}
