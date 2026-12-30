package types

import (
	"fmt"

	"cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
	proto "github.com/cosmos/gogoproto/proto"
)

const (
	ModuleName = "claim"
	StoreKey   = ModuleName
	RouterKey  = ModuleName
)

var (
	ParamsKey            = []byte{0x01}
	AllocationKeyPrefix  = []byte{0x02}
)

func AllocationKey(addr string) []byte {
	key := make([]byte, 0, len(AllocationKeyPrefix)+len(addr))
	key = append(key, AllocationKeyPrefix...)
	return append(key, []byte(addr)...)
}

// --- TX MESSAGES (exact order in plan/claim/v1/tx.proto) ---

type MsgStakeVault struct {
	Authority        string `protobuf:"bytes,1,opt,name=authority,proto3" json:"authority,omitempty"`
	ValidatorAddress string `protobuf:"bytes,2,opt,name=validator_address,json=validatorAddress,proto3" json:"validator_address,omitempty"`
	Amount           string `protobuf:"bytes,3,opt,name=amount,proto3" json:"amount,omitempty"`
}

func (m *MsgStakeVault) Reset()                       { *m = MsgStakeVault{} }
func (m *MsgStakeVault) String() string               { return proto.CompactTextString(m) }
func (*MsgStakeVault) ProtoMessage()                  {}
func (*MsgStakeVault) Descriptor() ([]byte, []int)    { return fileDescriptorClaimTx, []int{0} }
func (m *MsgStakeVault) XXX_Unmarshal(b []byte) error { return xxxMsgStakeVault.Unmarshal(m, b) }
func (m *MsgStakeVault) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgStakeVault.Marshal(b, m, d)
}
func (m *MsgStakeVault) XXX_Merge(s proto.Message) { xxxMsgStakeVault.Merge(m, s) }
func (m *MsgStakeVault) XXX_Size() int             { return xxxMsgStakeVault.Size(m) }
func (m *MsgStakeVault) XXX_DiscardUnknown()       { xxxMsgStakeVault.DiscardUnknown(m) }

var xxxMsgStakeVault proto.InternalMessageInfo

type MsgStakeVaultResponse struct {
	StakedAmount string `protobuf:"bytes,1,opt,name=staked_amount,json=stakedAmount,proto3" json:"staked_amount,omitempty"`
}

func (m *MsgStakeVaultResponse) Reset()                    { *m = MsgStakeVaultResponse{} }
func (m *MsgStakeVaultResponse) String() string            { return proto.CompactTextString(m) }
func (*MsgStakeVaultResponse) ProtoMessage()               {}
func (*MsgStakeVaultResponse) Descriptor() ([]byte, []int) { return fileDescriptorClaimTx, []int{1} }
func (m *MsgStakeVaultResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgStakeVaultResp.Unmarshal(m, b)
}
func (m *MsgStakeVaultResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgStakeVaultResp.Marshal(b, m, d)
}
func (m *MsgStakeVaultResponse) XXX_Merge(s proto.Message) { xxxMsgStakeVaultResp.Merge(m, s) }
func (m *MsgStakeVaultResponse) XXX_Size() int             { return xxxMsgStakeVaultResp.Size(m) }
func (m *MsgStakeVaultResponse) XXX_DiscardUnknown()       { xxxMsgStakeVaultResp.DiscardUnknown(m) }

var xxxMsgStakeVaultResp proto.InternalMessageInfo

type MsgUnstakeVault struct {
	Authority        string `protobuf:"bytes,1,opt,name=authority,proto3" json:"authority,omitempty"`
	ValidatorAddress string `protobuf:"bytes,2,opt,name=validator_address,json=validatorAddress,proto3" json:"validator_address,omitempty"`
	Amount           string `protobuf:"bytes,3,opt,name=amount,proto3" json:"amount,omitempty"`
}

func (m *MsgUnstakeVault) Reset()                       { *m = MsgUnstakeVault{} }
func (m *MsgUnstakeVault) String() string               { return proto.CompactTextString(m) }
func (*MsgUnstakeVault) ProtoMessage()                  {}
func (*MsgUnstakeVault) Descriptor() ([]byte, []int)    { return fileDescriptorClaimTx, []int{2} }
func (m *MsgUnstakeVault) XXX_Unmarshal(b []byte) error { return xxxMsgUnstakeVault.Unmarshal(m, b) }
func (m *MsgUnstakeVault) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgUnstakeVault.Marshal(b, m, d)
}
func (m *MsgUnstakeVault) XXX_Merge(s proto.Message) { xxxMsgUnstakeVault.Merge(m, s) }
func (m *MsgUnstakeVault) XXX_Size() int             { return xxxMsgUnstakeVault.Size(m) }
func (m *MsgUnstakeVault) XXX_DiscardUnknown()       { xxxMsgUnstakeVault.DiscardUnknown(m) }

var xxxMsgUnstakeVault proto.InternalMessageInfo

type MsgUnstakeVaultResponse struct {
	CompletionTime string `protobuf:"bytes,1,opt,name=completion_time,json=completionTime,proto3" json:"completion_time,omitempty"`
}

func (m *MsgUnstakeVaultResponse) Reset()                    { *m = MsgUnstakeVaultResponse{} }
func (m *MsgUnstakeVaultResponse) String() string            { return proto.CompactTextString(m) }
func (*MsgUnstakeVaultResponse) ProtoMessage()               {}
func (*MsgUnstakeVaultResponse) Descriptor() ([]byte, []int) { return fileDescriptorClaimTx, []int{3} }
func (m *MsgUnstakeVaultResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgUnstakeVaultResp.Unmarshal(m, b)
}
func (m *MsgUnstakeVaultResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgUnstakeVaultResp.Marshal(b, m, d)
}
func (m *MsgUnstakeVaultResponse) XXX_Merge(s proto.Message) { xxxMsgUnstakeVaultResp.Merge(m, s) }
func (m *MsgUnstakeVaultResponse) XXX_Size() int             { return xxxMsgUnstakeVaultResp.Size(m) }
func (m *MsgUnstakeVaultResponse) XXX_DiscardUnknown()       { xxxMsgUnstakeVaultResp.DiscardUnknown(m) }

var xxxMsgUnstakeVaultResp proto.InternalMessageInfo

type MsgHarvestVaultRewards struct {
	Authority        string `protobuf:"bytes,1,opt,name=authority,proto3" json:"authority,omitempty"`
	ValidatorAddress string `protobuf:"bytes,2,opt,name=validator_address,json=validatorAddress,proto3" json:"validator_address,omitempty"`
	Recipient        string `protobuf:"bytes,3,opt,name=recipient,proto3" json:"recipient,omitempty"`
}

func (m *MsgHarvestVaultRewards) Reset()                    { *m = MsgHarvestVaultRewards{} }
func (m *MsgHarvestVaultRewards) String() string            { return proto.CompactTextString(m) }
func (*MsgHarvestVaultRewards) ProtoMessage()               {}
func (*MsgHarvestVaultRewards) Descriptor() ([]byte, []int) { return fileDescriptorClaimTx, []int{4} }
func (m *MsgHarvestVaultRewards) XXX_Unmarshal(b []byte) error {
	return xxxMsgHarvestVault.Unmarshal(m, b)
}
func (m *MsgHarvestVaultRewards) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgHarvestVault.Marshal(b, m, d)
}
func (m *MsgHarvestVaultRewards) XXX_Merge(s proto.Message) { xxxMsgHarvestVault.Merge(m, s) }
func (m *MsgHarvestVaultRewards) XXX_Size() int             { return xxxMsgHarvestVault.Size(m) }
func (m *MsgHarvestVaultRewards) XXX_DiscardUnknown()       { xxxMsgHarvestVault.DiscardUnknown(m) }

var xxxMsgHarvestVault proto.InternalMessageInfo

type MsgHarvestVaultRewardsResponse struct {
	HarvestedAmount string `protobuf:"bytes,1,opt,name=harvested_amount,json=harvestedAmount,proto3" json:"harvested_amount,omitempty"`
	Recipient       string `protobuf:"bytes,2,opt,name=recipient,proto3" json:"recipient,omitempty"`
}

func (m *MsgHarvestVaultRewardsResponse) Reset()         { *m = MsgHarvestVaultRewardsResponse{} }
func (m *MsgHarvestVaultRewardsResponse) String() string { return proto.CompactTextString(m) }
func (*MsgHarvestVaultRewardsResponse) ProtoMessage()    {}
func (*MsgHarvestVaultRewardsResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorClaimTx, []int{5}
}
func (m *MsgHarvestVaultRewardsResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgHarvestVaultResp.Unmarshal(m, b)
}
func (m *MsgHarvestVaultRewardsResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgHarvestVaultResp.Marshal(b, m, d)
}
func (m *MsgHarvestVaultRewardsResponse) XXX_Merge(s proto.Message) {
	xxxMsgHarvestVaultResp.Merge(m, s)
}
func (m *MsgHarvestVaultRewardsResponse) XXX_Size() int       { return xxxMsgHarvestVaultResp.Size(m) }
func (m *MsgHarvestVaultRewardsResponse) XXX_DiscardUnknown() { xxxMsgHarvestVaultResp.DiscardUnknown(m) }

var xxxMsgHarvestVaultResp proto.InternalMessageInfo

type MsgTransferVaultFunds struct {
	Authority string `protobuf:"bytes,1,opt,name=authority,proto3" json:"authority,omitempty"`
	ToAddress string `protobuf:"bytes,2,opt,name=to_address,json=toAddress,proto3" json:"to_address,omitempty"`
	Amount    string `protobuf:"bytes,3,opt,name=amount,proto3" json:"amount,omitempty"`
	Memo      string `protobuf:"bytes,4,opt,name=memo,proto3" json:"memo,omitempty"`
}

func (m *MsgTransferVaultFunds) Reset()                    { *m = MsgTransferVaultFunds{} }
func (m *MsgTransferVaultFunds) String() string            { return proto.CompactTextString(m) }
func (*MsgTransferVaultFunds) ProtoMessage()               {}
func (*MsgTransferVaultFunds) Descriptor() ([]byte, []int) { return fileDescriptorClaimTx, []int{6} }
func (m *MsgTransferVaultFunds) XXX_Unmarshal(b []byte) error {
	return xxxMsgTransferVault.Unmarshal(m, b)
}
func (m *MsgTransferVaultFunds) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgTransferVault.Marshal(b, m, d)
}
func (m *MsgTransferVaultFunds) XXX_Merge(s proto.Message) { xxxMsgTransferVault.Merge(m, s) }
func (m *MsgTransferVaultFunds) XXX_Size() int             { return xxxMsgTransferVault.Size(m) }
func (m *MsgTransferVaultFunds) XXX_DiscardUnknown()       { xxxMsgTransferVault.DiscardUnknown(m) }

var xxxMsgTransferVault proto.InternalMessageInfo

type MsgTransferVaultFundsResponse struct {
	TransferredAmount string `protobuf:"bytes,1,opt,name=transferred_amount,json=transferredAmount,proto3" json:"transferred_amount,omitempty"`
}

func (m *MsgTransferVaultFundsResponse) Reset()         { *m = MsgTransferVaultFundsResponse{} }
func (m *MsgTransferVaultFundsResponse) String() string { return proto.CompactTextString(m) }
func (*MsgTransferVaultFundsResponse) ProtoMessage()    {}
func (*MsgTransferVaultFundsResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorClaimTx, []int{7}
}
func (m *MsgTransferVaultFundsResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgTransferVaultResp.Unmarshal(m, b)
}
func (m *MsgTransferVaultFundsResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgTransferVaultResp.Marshal(b, m, d)
}
func (m *MsgTransferVaultFundsResponse) XXX_Merge(s proto.Message) {
	xxxMsgTransferVaultResp.Merge(m, s)
}
func (m *MsgTransferVaultFundsResponse) XXX_Size() int       { return xxxMsgTransferVaultResp.Size(m) }
func (m *MsgTransferVaultFundsResponse) XXX_DiscardUnknown() { xxxMsgTransferVaultResp.DiscardUnknown(m) }

var xxxMsgTransferVaultResp proto.InternalMessageInfo

type MsgSetAllocation struct {
	Authority        string `protobuf:"bytes,1,opt,name=authority,proto3" json:"authority,omitempty"`
	UserAddress      string `protobuf:"bytes,2,opt,name=user_address,json=userAddress,proto3" json:"user_address,omitempty"`
	LegacyId         string `protobuf:"bytes,3,opt,name=legacy_id,json=legacyId,proto3" json:"legacy_id,omitempty"`
	TotalAllocated   string `protobuf:"bytes,4,opt,name=total_allocated,json=totalAllocated,proto3" json:"total_allocated,omitempty"`
	OperatorUnlocked string `protobuf:"bytes,5,opt,name=operator_unlocked,json=operatorUnlocked,proto3" json:"operator_unlocked,omitempty"`
}

func (m *MsgSetAllocation) Reset()                       { *m = MsgSetAllocation{} }
func (m *MsgSetAllocation) String() string               { return proto.CompactTextString(m) }
func (*MsgSetAllocation) ProtoMessage()                  {}
func (*MsgSetAllocation) Descriptor() ([]byte, []int)    { return fileDescriptorClaimTx, []int{8} }
func (m *MsgSetAllocation) XXX_Unmarshal(b []byte) error { return xxxMsgSetAlloc.Unmarshal(m, b) }
func (m *MsgSetAllocation) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgSetAlloc.Marshal(b, m, d)
}
func (m *MsgSetAllocation) XXX_Merge(s proto.Message) { xxxMsgSetAlloc.Merge(m, s) }
func (m *MsgSetAllocation) XXX_Size() int             { return xxxMsgSetAlloc.Size(m) }
func (m *MsgSetAllocation) XXX_DiscardUnknown()       { xxxMsgSetAlloc.DiscardUnknown(m) }

var xxxMsgSetAlloc proto.InternalMessageInfo

type MsgSetAllocationResponse struct{}

func (m *MsgSetAllocationResponse) Reset()                    { *m = MsgSetAllocationResponse{} }
func (m *MsgSetAllocationResponse) String() string            { return proto.CompactTextString(m) }
func (*MsgSetAllocationResponse) ProtoMessage()               {}
func (*MsgSetAllocationResponse) Descriptor() ([]byte, []int) { return fileDescriptorClaimTx, []int{9} }
func (m *MsgSetAllocationResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgSetAllocResp.Unmarshal(m, b)
}
func (m *MsgSetAllocationResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgSetAllocResp.Marshal(b, m, d)
}
func (m *MsgSetAllocationResponse) XXX_Merge(s proto.Message) { xxxMsgSetAllocResp.Merge(m, s) }
func (m *MsgSetAllocationResponse) XXX_Size() int             { return xxxMsgSetAllocResp.Size(m) }
func (m *MsgSetAllocationResponse) XXX_DiscardUnknown()       { xxxMsgSetAllocResp.DiscardUnknown(m) }

var xxxMsgSetAllocResp proto.InternalMessageInfo

type MsgClaimUnlocked struct {
	Claimer string `protobuf:"bytes,1,opt,name=claimer,proto3" json:"claimer,omitempty"`
}

func (m *MsgClaimUnlocked) Reset()                       { *m = MsgClaimUnlocked{} }
func (m *MsgClaimUnlocked) String() string               { return proto.CompactTextString(m) }
func (*MsgClaimUnlocked) ProtoMessage()                  {}
func (*MsgClaimUnlocked) Descriptor() ([]byte, []int)    { return fileDescriptorClaimTx, []int{10} }
func (m *MsgClaimUnlocked) XXX_Unmarshal(b []byte) error { return xxxMsgClaimUnlocked.Unmarshal(m, b) }
func (m *MsgClaimUnlocked) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgClaimUnlocked.Marshal(b, m, d)
}
func (m *MsgClaimUnlocked) XXX_Merge(s proto.Message) { xxxMsgClaimUnlocked.Merge(m, s) }
func (m *MsgClaimUnlocked) XXX_Size() int             { return xxxMsgClaimUnlocked.Size(m) }
func (m *MsgClaimUnlocked) XXX_DiscardUnknown()       { xxxMsgClaimUnlocked.DiscardUnknown(m) }

var xxxMsgClaimUnlocked proto.InternalMessageInfo

type MsgClaimUnlockedResponse struct {
	ClaimedAmount string `protobuf:"bytes,1,opt,name=claimed_amount,json=claimedAmount,proto3" json:"claimed_amount,omitempty"`
}

func (m *MsgClaimUnlockedResponse) Reset()                    { *m = MsgClaimUnlockedResponse{} }
func (m *MsgClaimUnlockedResponse) String() string            { return proto.CompactTextString(m) }
func (*MsgClaimUnlockedResponse) ProtoMessage()               {}
func (*MsgClaimUnlockedResponse) Descriptor() ([]byte, []int) { return fileDescriptorClaimTx, []int{11} }
func (m *MsgClaimUnlockedResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgClaimUnlockedResp.Unmarshal(m, b)
}
func (m *MsgClaimUnlockedResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgClaimUnlockedResp.Marshal(b, m, d)
}
func (m *MsgClaimUnlockedResponse) XXX_Merge(s proto.Message) { xxxMsgClaimUnlockedResp.Merge(m, s) }
func (m *MsgClaimUnlockedResponse) XXX_Size() int             { return xxxMsgClaimUnlockedResp.Size(m) }
func (m *MsgClaimUnlockedResponse) XXX_DiscardUnknown()       { xxxMsgClaimUnlockedResp.DiscardUnknown(m) }

var xxxMsgClaimUnlockedResp proto.InternalMessageInfo

type MsgUpdateClaimParams struct {
	Authority       string `protobuf:"bytes,1,opt,name=authority,proto3" json:"authority,omitempty"`
	AdminAuthority  string `protobuf:"bytes,2,opt,name=admin_authority,json=adminAuthority,proto3" json:"admin_authority,omitempty"`
	RewardRecipient string `protobuf:"bytes,3,opt,name=reward_recipient,json=rewardRecipient,proto3" json:"reward_recipient,omitempty"`
	ClaimStartTime  int64  `protobuf:"varint,4,opt,name=claim_start_time,json=claimStartTime,proto3" json:"claim_start_time,omitempty"`
	VestingQuarters uint64 `protobuf:"varint,5,opt,name=vesting_quarters,json=vestingQuarters,proto3" json:"vesting_quarters,omitempty"`
	QuarterSeconds  int64  `protobuf:"varint,6,opt,name=quarter_seconds,json=quarterSeconds,proto3" json:"quarter_seconds,omitempty"`
	ClaimsEnabled   bool   `protobuf:"varint,7,opt,name=claims_enabled,json=claimsEnabled,proto3" json:"claims_enabled,omitempty"`
}

func (m *MsgUpdateClaimParams) Reset()                    { *m = MsgUpdateClaimParams{} }
func (m *MsgUpdateClaimParams) String() string            { return proto.CompactTextString(m) }
func (*MsgUpdateClaimParams) ProtoMessage()               {}
func (*MsgUpdateClaimParams) Descriptor() ([]byte, []int) { return fileDescriptorClaimTx, []int{12} }
func (m *MsgUpdateClaimParams) XXX_Unmarshal(b []byte) error {
	return xxxMsgUpdateClaimParams.Unmarshal(m, b)
}
func (m *MsgUpdateClaimParams) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgUpdateClaimParams.Marshal(b, m, d)
}
func (m *MsgUpdateClaimParams) XXX_Merge(s proto.Message) { xxxMsgUpdateClaimParams.Merge(m, s) }
func (m *MsgUpdateClaimParams) XXX_Size() int             { return xxxMsgUpdateClaimParams.Size(m) }
func (m *MsgUpdateClaimParams) XXX_DiscardUnknown()       { xxxMsgUpdateClaimParams.DiscardUnknown(m) }

var xxxMsgUpdateClaimParams proto.InternalMessageInfo

type MsgUpdateClaimParamsResponse struct{}

func (m *MsgUpdateClaimParamsResponse) Reset()                    { *m = MsgUpdateClaimParamsResponse{} }
func (m *MsgUpdateClaimParamsResponse) String() string            { return proto.CompactTextString(m) }
func (*MsgUpdateClaimParamsResponse) ProtoMessage()               {}
func (*MsgUpdateClaimParamsResponse) Descriptor() ([]byte, []int) { return fileDescriptorClaimTx, []int{13} }
func (m *MsgUpdateClaimParamsResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgUpdateClaimParamsResp.Unmarshal(m, b)
}
func (m *MsgUpdateClaimParamsResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgUpdateClaimParamsResp.Marshal(b, m, d)
}
func (m *MsgUpdateClaimParamsResponse) XXX_Merge(s proto.Message) {
	xxxMsgUpdateClaimParamsResp.Merge(m, s)
}
func (m *MsgUpdateClaimParamsResponse) XXX_Size() int { return xxxMsgUpdateClaimParamsResp.Size(m) }
func (m *MsgUpdateClaimParamsResponse) XXX_DiscardUnknown() {
	xxxMsgUpdateClaimParamsResp.DiscardUnknown(m)
}

var xxxMsgUpdateClaimParamsResp proto.InternalMessageInfo

// --- STATE & QUERY MESSAGES (exact order in plan/claim/v1/query.proto) ---

type Params struct {
	AdminAuthority  string `protobuf:"bytes,1,opt,name=admin_authority,json=adminAuthority,proto3" json:"admin_authority,omitempty"`
	RewardRecipient string `protobuf:"bytes,2,opt,name=reward_recipient,json=rewardRecipient,proto3" json:"reward_recipient,omitempty"`
	ClaimStartTime  int64  `protobuf:"varint,3,opt,name=claim_start_time,json=claimStartTime,proto3" json:"claim_start_time,omitempty"`
	VestingQuarters uint64 `protobuf:"varint,4,opt,name=vesting_quarters,json=vestingQuarters,proto3" json:"vesting_quarters,omitempty"`
	QuarterSeconds  int64  `protobuf:"varint,5,opt,name=quarter_seconds,json=quarterSeconds,proto3" json:"quarter_seconds,omitempty"`
	ClaimsEnabled   bool   `protobuf:"varint,6,opt,name=claims_enabled,json=claimsEnabled,proto3" json:"claims_enabled,omitempty"`
}

func (m *Params) Reset()                       { *m = Params{} }
func (m *Params) String() string               { return proto.CompactTextString(m) }
func (*Params) ProtoMessage()                  {}
func (*Params) Descriptor() ([]byte, []int)    { return fileDescriptorClaimQuery, []int{0} }
func (m *Params) XXX_Unmarshal(b []byte) error { return xxxClaimParams.Unmarshal(m, b) }
func (m *Params) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxClaimParams.Marshal(b, m, d)
}
func (m *Params) XXX_Merge(s proto.Message) { xxxClaimParams.Merge(m, s) }
func (m *Params) XXX_Size() int             { return xxxClaimParams.Size(m) }
func (m *Params) XXX_DiscardUnknown()       { xxxClaimParams.DiscardUnknown(m) }

var xxxClaimParams proto.InternalMessageInfo

type Allocation struct {
	UserAddress      string `protobuf:"bytes,1,opt,name=user_address,json=userAddress,proto3" json:"user_address,omitempty"`
	LegacyId         string `protobuf:"bytes,2,opt,name=legacy_id,json=legacyId,proto3" json:"legacy_id,omitempty"`
	TotalAllocated   string `protobuf:"bytes,3,opt,name=total_allocated,json=totalAllocated,proto3" json:"total_allocated,omitempty"`
	OperatorUnlocked string `protobuf:"bytes,4,opt,name=operator_unlocked,json=operatorUnlocked,proto3" json:"operator_unlocked,omitempty"`
	ClaimedAmount    string `protobuf:"bytes,5,opt,name=claimed_amount,json=claimedAmount,proto3" json:"claimed_amount,omitempty"`
}

func (m *Allocation) Reset()                       { *m = Allocation{} }
func (m *Allocation) String() string               { return proto.CompactTextString(m) }
func (*Allocation) ProtoMessage()                  {}
func (*Allocation) Descriptor() ([]byte, []int)    { return fileDescriptorClaimQuery, []int{1} }
func (m *Allocation) XXX_Unmarshal(b []byte) error { return xxxClaimAlloc.Unmarshal(m, b) }
func (m *Allocation) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxClaimAlloc.Marshal(b, m, d)
}
func (m *Allocation) XXX_Merge(s proto.Message) { xxxClaimAlloc.Merge(m, s) }
func (m *Allocation) XXX_Size() int             { return xxxClaimAlloc.Size(m) }
func (m *Allocation) XXX_DiscardUnknown()       { xxxClaimAlloc.DiscardUnknown(m) }

var xxxClaimAlloc proto.InternalMessageInfo

type GenesisState struct {
	Params      *Params       `protobuf:"bytes,1,opt,name=params,proto3" json:"params,omitempty"`
	Allocations []*Allocation `protobuf:"bytes,2,rep,name=allocations,proto3" json:"allocations,omitempty"`
}

func (m *GenesisState) Reset()                       { *m = GenesisState{} }
func (m *GenesisState) String() string               { return proto.CompactTextString(m) }
func (*GenesisState) ProtoMessage()                  {}
func (*GenesisState) Descriptor() ([]byte, []int)    { return fileDescriptorClaimQuery, []int{2} }
func (m *GenesisState) XXX_Unmarshal(b []byte) error { return xxxClaimGenesis.Unmarshal(m, b) }
func (m *GenesisState) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxClaimGenesis.Marshal(b, m, d)
}
func (m *GenesisState) XXX_Merge(s proto.Message) { xxxClaimGenesis.Merge(m, s) }
func (m *GenesisState) XXX_Size() int             { return xxxClaimGenesis.Size(m) }
func (m *GenesisState) XXX_DiscardUnknown()       { xxxClaimGenesis.DiscardUnknown(m) }

var xxxClaimGenesis proto.InternalMessageInfo

func DefaultGenesisState() *GenesisState {
	return &GenesisState{
		Params: &Params{
			AdminAuthority:  "",
			RewardRecipient: "",
			ClaimStartTime:  0,
			VestingQuarters: 12,      // 3 years = 12 quarters (8.333% per 90 days)
			QuarterSeconds:  7776000, // 90 days
			ClaimsEnabled:   true,
		},
		Allocations: []*Allocation{},
	}
}

func (gs GenesisState) Validate() error {
	if gs.Params == nil {
		return fmt.Errorf("claim params cannot be nil")
	}
	if gs.Params.VestingQuarters == 0 {
		return fmt.Errorf("vesting_quarters must be > 0")
	}
	if gs.Params.QuarterSeconds <= 0 {
		return fmt.Errorf("quarter_seconds must be > 0")
	}
	if gs.Params.AdminAuthority != "" {
		if _, err := sdk.AccAddressFromBech32(gs.Params.AdminAuthority); err != nil {
			return fmt.Errorf("invalid admin_authority %s: %w", gs.Params.AdminAuthority, err)
		}
	}
	if gs.Params.RewardRecipient != "" {
		if _, err := sdk.AccAddressFromBech32(gs.Params.RewardRecipient); err != nil {
			return fmt.Errorf("invalid reward_recipient %s: %w", gs.Params.RewardRecipient, err)
		}
	}
	seen := make(map[string]bool, len(gs.Allocations))
	for i, a := range gs.Allocations {
		if a == nil {
			return fmt.Errorf("allocation at index %d is nil", i)
		}
		if _, err := sdk.AccAddressFromBech32(a.UserAddress); err != nil {
			return fmt.Errorf("invalid allocation address %s: %w", a.UserAddress, err)
		}
		if seen[a.UserAddress] {
			return fmt.Errorf("duplicate allocation address %s", a.UserAddress)
		}
		seen[a.UserAddress] = true
		tot, ok := math.NewIntFromString(a.TotalAllocated)
		if !ok || tot.IsNegative() {
			return fmt.Errorf("invalid total_allocated %s", a.TotalAllocated)
		}
		if a.OperatorUnlocked != "" {
			op, ok := math.NewIntFromString(a.OperatorUnlocked)
			if !ok || op.IsNegative() {
				return fmt.Errorf("invalid operator_unlocked %s", a.OperatorUnlocked)
			}
		}
		if a.ClaimedAmount != "" {
			clm, ok := math.NewIntFromString(a.ClaimedAmount)
			if !ok || clm.IsNegative() || clm.GT(tot) {
				return fmt.Errorf("invalid claimed_amount %s (total %s)", a.ClaimedAmount, a.TotalAllocated)
			}
		}
	}
	return nil
}

type QueryVaultStatusRequest struct{}

func (m *QueryVaultStatusRequest) Reset()                    { *m = QueryVaultStatusRequest{} }
func (m *QueryVaultStatusRequest) String() string            { return proto.CompactTextString(m) }
func (*QueryVaultStatusRequest) ProtoMessage()               {}
func (*QueryVaultStatusRequest) Descriptor() ([]byte, []int) { return fileDescriptorClaimQuery, []int{3} }
func (m *QueryVaultStatusRequest) XXX_Unmarshal(b []byte) error {
	return xxxQVaultReq.Unmarshal(m, b)
}
func (m *QueryVaultStatusRequest) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxQVaultReq.Marshal(b, m, d)
}
func (m *QueryVaultStatusRequest) XXX_Merge(s proto.Message) { xxxQVaultReq.Merge(m, s) }
func (m *QueryVaultStatusRequest) XXX_Size() int             { return xxxQVaultReq.Size(m) }
func (m *QueryVaultStatusRequest) XXX_DiscardUnknown()       { xxxQVaultReq.DiscardUnknown(m) }

var xxxQVaultReq proto.InternalMessageInfo

type QueryVaultStatusResponse struct {
	Params              *Params `protobuf:"bytes,1,opt,name=params,proto3" json:"params,omitempty"`
	VaultAddress        string  `protobuf:"bytes,2,opt,name=vault_address,json=vaultAddress,proto3" json:"vault_address,omitempty"`
	VaultLiquidUplan    string  `protobuf:"bytes,3,opt,name=vault_liquid_uplan,json=vaultLiquidUplan,proto3" json:"vault_liquid_uplan,omitempty"`
	VaultStakedUplan    string  `protobuf:"bytes,4,opt,name=vault_staked_uplan,json=vaultStakedUplan,proto3" json:"vault_staked_uplan,omitempty"`
	TotalAllocatedUplan string  `protobuf:"bytes,5,opt,name=total_allocated_uplan,json=totalAllocatedUplan,proto3" json:"total_allocated_uplan,omitempty"`
	TotalClaimedUplan   string  `protobuf:"bytes,6,opt,name=total_claimed_uplan,json=totalClaimedUplan,proto3" json:"total_claimed_uplan,omitempty"`
}

func (m *QueryVaultStatusResponse) Reset()         { *m = QueryVaultStatusResponse{} }
func (m *QueryVaultStatusResponse) String() string { return proto.CompactTextString(m) }
func (*QueryVaultStatusResponse) ProtoMessage()    {}
func (*QueryVaultStatusResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorClaimQuery, []int{4}
}
func (m *QueryVaultStatusResponse) XXX_Unmarshal(b []byte) error {
	return xxxQVaultResp.Unmarshal(m, b)
}
func (m *QueryVaultStatusResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxQVaultResp.Marshal(b, m, d)
}
func (m *QueryVaultStatusResponse) XXX_Merge(s proto.Message) { xxxQVaultResp.Merge(m, s) }
func (m *QueryVaultStatusResponse) XXX_Size() int             { return xxxQVaultResp.Size(m) }
func (m *QueryVaultStatusResponse) XXX_DiscardUnknown()       { xxxQVaultResp.DiscardUnknown(m) }

var xxxQVaultResp proto.InternalMessageInfo

type QueryAllocationRequest struct {
	UserAddress string `protobuf:"bytes,1,opt,name=user_address,json=userAddress,proto3" json:"user_address,omitempty"`
}

func (m *QueryAllocationRequest) Reset()                    { *m = QueryAllocationRequest{} }
func (m *QueryAllocationRequest) String() string            { return proto.CompactTextString(m) }
func (*QueryAllocationRequest) ProtoMessage()               {}
func (*QueryAllocationRequest) Descriptor() ([]byte, []int) { return fileDescriptorClaimQuery, []int{5} }
func (m *QueryAllocationRequest) XXX_Unmarshal(b []byte) error {
	return xxxQAllocReq.Unmarshal(m, b)
}
func (m *QueryAllocationRequest) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxQAllocReq.Marshal(b, m, d)
}
func (m *QueryAllocationRequest) XXX_Merge(s proto.Message) { xxxQAllocReq.Merge(m, s) }
func (m *QueryAllocationRequest) XXX_Size() int             { return xxxQAllocReq.Size(m) }
func (m *QueryAllocationRequest) XXX_DiscardUnknown()       { xxxQAllocReq.DiscardUnknown(m) }

var xxxQAllocReq proto.InternalMessageInfo

type QueryAllocationResponse struct {
	Allocation        *Allocation `protobuf:"bytes,1,opt,name=allocation,proto3" json:"allocation,omitempty"`
	VestedNowUplan    string      `protobuf:"bytes,2,opt,name=vested_now_uplan,json=vestedNowUplan,proto3" json:"vested_now_uplan,omitempty"`
	ClaimableNowUplan string      `protobuf:"bytes,3,opt,name=claimable_now_uplan,json=claimableNowUplan,proto3" json:"claimable_now_uplan,omitempty"`
}

func (m *QueryAllocationResponse) Reset()                    { *m = QueryAllocationResponse{} }
func (m *QueryAllocationResponse) String() string            { return proto.CompactTextString(m) }
func (*QueryAllocationResponse) ProtoMessage()               {}
func (*QueryAllocationResponse) Descriptor() ([]byte, []int) { return fileDescriptorClaimQuery, []int{6} }
func (m *QueryAllocationResponse) XXX_Unmarshal(b []byte) error {
	return xxxQAllocResp.Unmarshal(m, b)
}
func (m *QueryAllocationResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxQAllocResp.Marshal(b, m, d)
}
func (m *QueryAllocationResponse) XXX_Merge(s proto.Message) { xxxQAllocResp.Merge(m, s) }
func (m *QueryAllocationResponse) XXX_Size() int             { return xxxQAllocResp.Size(m) }
func (m *QueryAllocationResponse) XXX_DiscardUnknown()       { xxxQAllocResp.DiscardUnknown(m) }

var xxxQAllocResp proto.InternalMessageInfo

func init() {
	proto.RegisterType((*MsgStakeVault)(nil), "plan.claim.v1.MsgStakeVault")
	proto.RegisterType((*MsgStakeVaultResponse)(nil), "plan.claim.v1.MsgStakeVaultResponse")
	proto.RegisterType((*MsgUnstakeVault)(nil), "plan.claim.v1.MsgUnstakeVault")
	proto.RegisterType((*MsgUnstakeVaultResponse)(nil), "plan.claim.v1.MsgUnstakeVaultResponse")
	proto.RegisterType((*MsgHarvestVaultRewards)(nil), "plan.claim.v1.MsgHarvestVaultRewards")
	proto.RegisterType((*MsgHarvestVaultRewardsResponse)(nil), "plan.claim.v1.MsgHarvestVaultRewardsResponse")
	proto.RegisterType((*MsgTransferVaultFunds)(nil), "plan.claim.v1.MsgTransferVaultFunds")
	proto.RegisterType((*MsgTransferVaultFundsResponse)(nil), "plan.claim.v1.MsgTransferVaultFundsResponse")
	proto.RegisterType((*MsgSetAllocation)(nil), "plan.claim.v1.MsgSetAllocation")
	proto.RegisterType((*MsgSetAllocationResponse)(nil), "plan.claim.v1.MsgSetAllocationResponse")
	proto.RegisterType((*MsgClaimUnlocked)(nil), "plan.claim.v1.MsgClaimUnlocked")
	proto.RegisterType((*MsgClaimUnlockedResponse)(nil), "plan.claim.v1.MsgClaimUnlockedResponse")
	proto.RegisterType((*MsgUpdateClaimParams)(nil), "plan.claim.v1.MsgUpdateClaimParams")
	proto.RegisterType((*MsgUpdateClaimParamsResponse)(nil), "plan.claim.v1.MsgUpdateClaimParamsResponse")

	proto.RegisterType((*Params)(nil), "plan.claim.v1.Params")
	proto.RegisterType((*Allocation)(nil), "plan.claim.v1.Allocation")
	proto.RegisterType((*GenesisState)(nil), "plan.claim.v1.GenesisState")
	proto.RegisterType((*QueryVaultStatusRequest)(nil), "plan.claim.v1.QueryVaultStatusRequest")
	proto.RegisterType((*QueryVaultStatusResponse)(nil), "plan.claim.v1.QueryVaultStatusResponse")
	proto.RegisterType((*QueryAllocationRequest)(nil), "plan.claim.v1.QueryAllocationRequest")
	proto.RegisterType((*QueryAllocationResponse)(nil), "plan.claim.v1.QueryAllocationResponse")
}

func RegisterLegacyAminoCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgStakeVault{}, "plan/claim/MsgStakeVault", nil)
	cdc.RegisterConcrete(&MsgUnstakeVault{}, "plan/claim/MsgUnstakeVault", nil)
	cdc.RegisterConcrete(&MsgHarvestVaultRewards{}, "plan/claim/MsgHarvestVaultRewards", nil)
	cdc.RegisterConcrete(&MsgTransferVaultFunds{}, "plan/claim/MsgTransferVaultFunds", nil)
	cdc.RegisterConcrete(&MsgSetAllocation{}, "plan/claim/MsgSetAllocation", nil)
	cdc.RegisterConcrete(&MsgClaimUnlocked{}, "plan/claim/MsgClaimUnlocked", nil)
	cdc.RegisterConcrete(&MsgUpdateClaimParams{}, "plan/claim/MsgUpdateClaimParams", nil)
}

func RegisterInterfaces(registry codectypes.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgStakeVault{},
		&MsgUnstakeVault{},
		&MsgHarvestVaultRewards{},
		&MsgTransferVaultFunds{},
		&MsgSetAllocation{},
		&MsgClaimUnlocked{},
		&MsgUpdateClaimParams{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}
