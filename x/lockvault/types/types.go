package types

import (
	"fmt"

	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
	proto "github.com/cosmos/gogoproto/proto"
)

const (
	ModuleName                   = "lockvault"
	StoreKey                     = ModuleName
	RouterKey                    = ModuleName
	DefaultTier1ReinvestCooldown = uint64(43200) // 12 hours manual reinvest cooldown for Tier-1 wallets
)

var (
	ParamsKey               = []byte{0x01}
	NextLockIDKey           = []byte{0x02}
	LockKeyPrefix           = []byte{0x03}
	CertifiedOpKeyPrefix    = []byte{0x04}
	Tier1LastReinvestPrefix = []byte{0x05}
	Tier1LastWithdrawPrefix = []byte{0x06}
)

func LockKey(id uint64) []byte {
	bz := sdk.Uint64ToBigEndian(id)
	key := make([]byte, 0, len(LockKeyPrefix)+len(bz))
	key = append(key, LockKeyPrefix...)
	return append(key, bz...)
}

func CertifiedOperatorKey(addr string) []byte {
	key := make([]byte, 0, len(CertifiedOpKeyPrefix)+len(addr))
	key = append(key, CertifiedOpKeyPrefix...)
	return append(key, []byte(addr)...)
}

func Tier1LastReinvestKey(addr string) []byte {
	key := make([]byte, 0, len(Tier1LastReinvestPrefix)+len(addr))
	key = append(key, Tier1LastReinvestPrefix...)
	return append(key, []byte(addr)...)
}

func Tier1LastWithdrawKey(addr string) []byte {
	key := make([]byte, 0, len(Tier1LastWithdrawPrefix)+len(addr))
	key = append(key, Tier1LastWithdrawPrefix...)
	return append(key, []byte(addr)...)
}

// --- TX MESSAGES (exact order in plan/lockvault/v1/tx.proto) ---

type MsgCreateLock struct {
	Creator          string `protobuf:"bytes,1,opt,name=creator,proto3" json:"creator,omitempty"`
	Amount           string `protobuf:"bytes,2,opt,name=amount,proto3" json:"amount,omitempty"`
	DurationMonths   uint64 `protobuf:"varint,3,opt,name=duration_months,json=durationMonths,proto3" json:"duration_months,omitempty"`
	ValidatorAddress string `protobuf:"bytes,4,opt,name=validator_address,json=validatorAddress,proto3" json:"validator_address,omitempty"`
	AutoReinvest     bool   `protobuf:"varint,5,opt,name=auto_reinvest,json=autoReinvest,proto3" json:"auto_reinvest,omitempty"`
}

func (m *MsgCreateLock) Reset()                       { *m = MsgCreateLock{} }
func (m *MsgCreateLock) String() string               { return proto.CompactTextString(m) }
func (*MsgCreateLock) ProtoMessage()                  {}
func (*MsgCreateLock) Descriptor() ([]byte, []int)    { return fileDescriptorLockVaultTx, []int{0} }
func (m *MsgCreateLock) XXX_Unmarshal(b []byte) error { return xxxMsgCreateLock.Unmarshal(m, b) }
func (m *MsgCreateLock) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgCreateLock.Marshal(b, m, d)
}
func (m *MsgCreateLock) XXX_Merge(s proto.Message) { xxxMsgCreateLock.Merge(m, s) }
func (m *MsgCreateLock) XXX_Size() int             { return xxxMsgCreateLock.Size(m) }
func (m *MsgCreateLock) XXX_DiscardUnknown()       { xxxMsgCreateLock.DiscardUnknown(m) }

var xxxMsgCreateLock proto.InternalMessageInfo

type MsgCreateLockResponse struct {
	LockId          uint64 `protobuf:"varint,1,opt,name=lock_id,json=lockId,proto3" json:"lock_id,omitempty"`
	UnlockTime      int64  `protobuf:"varint,2,opt,name=unlock_time,json=unlockTime,proto3" json:"unlock_time,omitempty"`
	StakedValidator string `protobuf:"bytes,3,opt,name=staked_validator,json=stakedValidator,proto3" json:"staked_validator,omitempty"`
}

func (m *MsgCreateLockResponse) Reset()         { *m = MsgCreateLockResponse{} }
func (m *MsgCreateLockResponse) String() string { return proto.CompactTextString(m) }
func (*MsgCreateLockResponse) ProtoMessage()    {}
func (*MsgCreateLockResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultTx, []int{1}
}
func (m *MsgCreateLockResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgCreateLockResp.Unmarshal(m, b)
}
func (m *MsgCreateLockResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgCreateLockResp.Marshal(b, m, d)
}
func (m *MsgCreateLockResponse) XXX_Merge(s proto.Message) { xxxMsgCreateLockResp.Merge(m, s) }
func (m *MsgCreateLockResponse) XXX_Size() int             { return xxxMsgCreateLockResp.Size(m) }
func (m *MsgCreateLockResponse) XXX_DiscardUnknown()       { xxxMsgCreateLockResp.DiscardUnknown(m) }

var xxxMsgCreateLockResp proto.InternalMessageInfo

type MsgClaimLockRewards struct {
	Owner  string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
	LockId uint64 `protobuf:"varint,2,opt,name=lock_id,json=lockId,proto3" json:"lock_id,omitempty"`
}

func (m *MsgClaimLockRewards) Reset()                    { *m = MsgClaimLockRewards{} }
func (m *MsgClaimLockRewards) String() string            { return proto.CompactTextString(m) }
func (*MsgClaimLockRewards) ProtoMessage()               {}
func (*MsgClaimLockRewards) Descriptor() ([]byte, []int) { return fileDescriptorLockVaultTx, []int{2} }
func (m *MsgClaimLockRewards) XXX_Unmarshal(b []byte) error {
	return xxxMsgClaimLockRew.Unmarshal(m, b)
}
func (m *MsgClaimLockRewards) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgClaimLockRew.Marshal(b, m, d)
}
func (m *MsgClaimLockRewards) XXX_Merge(s proto.Message) { xxxMsgClaimLockRew.Merge(m, s) }
func (m *MsgClaimLockRewards) XXX_Size() int             { return xxxMsgClaimLockRew.Size(m) }
func (m *MsgClaimLockRewards) XXX_DiscardUnknown()       { xxxMsgClaimLockRew.DiscardUnknown(m) }

var xxxMsgClaimLockRew proto.InternalMessageInfo

type MsgClaimLockRewardsResponse struct {
	RewardedAmount string `protobuf:"bytes,1,opt,name=rewarded_amount,json=rewardedAmount,proto3" json:"rewarded_amount,omitempty"`
}

func (m *MsgClaimLockRewardsResponse) Reset()         { *m = MsgClaimLockRewardsResponse{} }
func (m *MsgClaimLockRewardsResponse) String() string { return proto.CompactTextString(m) }
func (*MsgClaimLockRewardsResponse) ProtoMessage()    {}
func (*MsgClaimLockRewardsResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultTx, []int{3}
}
func (m *MsgClaimLockRewardsResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgClaimLockRewResp.Unmarshal(m, b)
}
func (m *MsgClaimLockRewardsResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgClaimLockRewResp.Marshal(b, m, d)
}
func (m *MsgClaimLockRewardsResponse) XXX_Merge(s proto.Message) {
	xxxMsgClaimLockRewResp.Merge(m, s)
}
func (m *MsgClaimLockRewardsResponse) XXX_Size() int       { return xxxMsgClaimLockRewResp.Size(m) }
func (m *MsgClaimLockRewardsResponse) XXX_DiscardUnknown() { xxxMsgClaimLockRewResp.DiscardUnknown(m) }

var xxxMsgClaimLockRewResp proto.InternalMessageInfo

type MsgUnlock struct {
	Owner  string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
	LockId uint64 `protobuf:"varint,2,opt,name=lock_id,json=lockId,proto3" json:"lock_id,omitempty"`
}

func (m *MsgUnlock) Reset()                       { *m = MsgUnlock{} }
func (m *MsgUnlock) String() string               { return proto.CompactTextString(m) }
func (*MsgUnlock) ProtoMessage()                  {}
func (*MsgUnlock) Descriptor() ([]byte, []int)    { return fileDescriptorLockVaultTx, []int{4} }
func (m *MsgUnlock) XXX_Unmarshal(b []byte) error { return xxxMsgUnlock.Unmarshal(m, b) }
func (m *MsgUnlock) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgUnlock.Marshal(b, m, d)
}
func (m *MsgUnlock) XXX_Merge(s proto.Message) { xxxMsgUnlock.Merge(m, s) }
func (m *MsgUnlock) XXX_Size() int             { return xxxMsgUnlock.Size(m) }
func (m *MsgUnlock) XXX_DiscardUnknown()       { xxxMsgUnlock.DiscardUnknown(m) }

var xxxMsgUnlock proto.InternalMessageInfo

type MsgUnlockResponse struct {
	Status                  string `protobuf:"bytes,1,opt,name=status,proto3" json:"status,omitempty"`
	ReleasedAmount          string `protobuf:"bytes,2,opt,name=released_amount,json=releasedAmount,proto3" json:"released_amount,omitempty"`
	UnbondingCompletionTime int64  `protobuf:"varint,3,opt,name=unbonding_completion_time,json=unbondingCompletionTime,proto3" json:"unbonding_completion_time,omitempty"`
}

func (m *MsgUnlockResponse) Reset()                       { *m = MsgUnlockResponse{} }
func (m *MsgUnlockResponse) String() string               { return proto.CompactTextString(m) }
func (*MsgUnlockResponse) ProtoMessage()                  {}
func (*MsgUnlockResponse) Descriptor() ([]byte, []int)    { return fileDescriptorLockVaultTx, []int{5} }
func (m *MsgUnlockResponse) XXX_Unmarshal(b []byte) error { return xxxMsgUnlockResp.Unmarshal(m, b) }
func (m *MsgUnlockResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgUnlockResp.Marshal(b, m, d)
}
func (m *MsgUnlockResponse) XXX_Merge(s proto.Message) { xxxMsgUnlockResp.Merge(m, s) }
func (m *MsgUnlockResponse) XXX_Size() int             { return xxxMsgUnlockResp.Size(m) }
func (m *MsgUnlockResponse) XXX_DiscardUnknown()       { xxxMsgUnlockResp.DiscardUnknown(m) }

var xxxMsgUnlockResp proto.InternalMessageInfo

type MsgHarvestPoolStaking struct {
	Authority        string `protobuf:"bytes,1,opt,name=authority,proto3" json:"authority,omitempty"`
	ValidatorAddress string `protobuf:"bytes,2,opt,name=validator_address,json=validatorAddress,proto3" json:"validator_address,omitempty"`
}

func (m *MsgHarvestPoolStaking) Reset()         { *m = MsgHarvestPoolStaking{} }
func (m *MsgHarvestPoolStaking) String() string { return proto.CompactTextString(m) }
func (*MsgHarvestPoolStaking) ProtoMessage()    {}
func (*MsgHarvestPoolStaking) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultTx, []int{6}
}
func (m *MsgHarvestPoolStaking) XXX_Unmarshal(b []byte) error {
	return xxxMsgHarvestPool.Unmarshal(m, b)
}
func (m *MsgHarvestPoolStaking) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgHarvestPool.Marshal(b, m, d)
}
func (m *MsgHarvestPoolStaking) XXX_Merge(s proto.Message) { xxxMsgHarvestPool.Merge(m, s) }
func (m *MsgHarvestPoolStaking) XXX_Size() int             { return xxxMsgHarvestPool.Size(m) }
func (m *MsgHarvestPoolStaking) XXX_DiscardUnknown()       { xxxMsgHarvestPool.DiscardUnknown(m) }

var xxxMsgHarvestPool proto.InternalMessageInfo

type MsgHarvestPoolStakingResponse struct {
	HarvestedAmount string `protobuf:"bytes,1,opt,name=harvested_amount,json=harvestedAmount,proto3" json:"harvested_amount,omitempty"`
}

func (m *MsgHarvestPoolStakingResponse) Reset()         { *m = MsgHarvestPoolStakingResponse{} }
func (m *MsgHarvestPoolStakingResponse) String() string { return proto.CompactTextString(m) }
func (*MsgHarvestPoolStakingResponse) ProtoMessage()    {}
func (*MsgHarvestPoolStakingResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultTx, []int{7}
}
func (m *MsgHarvestPoolStakingResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgHarvestPoolResp.Unmarshal(m, b)
}
func (m *MsgHarvestPoolStakingResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgHarvestPoolResp.Marshal(b, m, d)
}
func (m *MsgHarvestPoolStakingResponse) XXX_Merge(s proto.Message) {
	xxxMsgHarvestPoolResp.Merge(m, s)
}
func (m *MsgHarvestPoolStakingResponse) XXX_Size() int       { return xxxMsgHarvestPoolResp.Size(m) }
func (m *MsgHarvestPoolStakingResponse) XXX_DiscardUnknown() { xxxMsgHarvestPoolResp.DiscardUnknown(m) }

var xxxMsgHarvestPoolResp proto.InternalMessageInfo

type MsgUpdateLockParams struct {
	Authority                    string `protobuf:"bytes,1,opt,name=authority,proto3" json:"authority,omitempty"`
	AdminAuthority               string `protobuf:"bytes,2,opt,name=admin_authority,json=adminAuthority,proto3" json:"admin_authority,omitempty"`
	DefaultValidator             string `protobuf:"bytes,3,opt,name=default_validator,json=defaultValidator,proto3" json:"default_validator,omitempty"`
	Apr_6MBps                    uint64 `protobuf:"varint,4,opt,name=apr_6m_bps,json=apr6mBps,proto3" json:"apr_6m_bps,omitempty"`
	Apr_12MBps                   uint64 `protobuf:"varint,5,opt,name=apr_12m_bps,json=apr12mBps,proto3" json:"apr_12m_bps,omitempty"`
	LocksEnabled                 bool   `protobuf:"varint,6,opt,name=locks_enabled,json=locksEnabled,proto3" json:"locks_enabled,omitempty"`
	MinLockUplan                 string `protobuf:"bytes,7,opt,name=min_lock_uplan,json=minLockUplan,proto3" json:"min_lock_uplan,omitempty"`
	RequireCertifiedOperator     bool   `protobuf:"varint,8,opt,name=require_certified_operator,json=requireCertifiedOperator,proto3" json:"require_certified_operator,omitempty"`
	Tier1ReinvestCooldownSeconds uint64 `protobuf:"varint,9,opt,name=tier1_reinvest_cooldown_seconds,json=tier1ReinvestCooldownSeconds,proto3" json:"tier1_reinvest_cooldown_seconds,omitempty"`
}

func (m *MsgUpdateLockParams) Reset()                    { *m = MsgUpdateLockParams{} }
func (m *MsgUpdateLockParams) String() string            { return proto.CompactTextString(m) }
func (*MsgUpdateLockParams) ProtoMessage()               {}
func (*MsgUpdateLockParams) Descriptor() ([]byte, []int) { return fileDescriptorLockVaultTx, []int{8} }
func (m *MsgUpdateLockParams) XXX_Unmarshal(b []byte) error {
	return xxxMsgUpdateLockParams.Unmarshal(m, b)
}
func (m *MsgUpdateLockParams) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgUpdateLockParams.Marshal(b, m, d)
}
func (m *MsgUpdateLockParams) XXX_Merge(s proto.Message) { xxxMsgUpdateLockParams.Merge(m, s) }
func (m *MsgUpdateLockParams) XXX_Size() int             { return xxxMsgUpdateLockParams.Size(m) }
func (m *MsgUpdateLockParams) XXX_DiscardUnknown()       { xxxMsgUpdateLockParams.DiscardUnknown(m) }

var xxxMsgUpdateLockParams proto.InternalMessageInfo

type MsgUpdateLockParamsResponse struct{}

func (m *MsgUpdateLockParamsResponse) Reset()         { *m = MsgUpdateLockParamsResponse{} }
func (m *MsgUpdateLockParamsResponse) String() string { return proto.CompactTextString(m) }
func (*MsgUpdateLockParamsResponse) ProtoMessage()    {}
func (*MsgUpdateLockParamsResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultTx, []int{9}
}
func (m *MsgUpdateLockParamsResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgUpdateLockParamsResp.Unmarshal(m, b)
}
func (m *MsgUpdateLockParamsResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgUpdateLockParamsResp.Marshal(b, m, d)
}
func (m *MsgUpdateLockParamsResponse) XXX_Merge(s proto.Message) {
	xxxMsgUpdateLockParamsResp.Merge(m, s)
}
func (m *MsgUpdateLockParamsResponse) XXX_Size() int { return xxxMsgUpdateLockParamsResp.Size(m) }
func (m *MsgUpdateLockParamsResponse) XXX_DiscardUnknown() {
	xxxMsgUpdateLockParamsResp.DiscardUnknown(m)
}

var xxxMsgUpdateLockParamsResp proto.InternalMessageInfo

type MsgSetCertifiedOperator struct {
	Authority       string `protobuf:"bytes,1,opt,name=authority,proto3" json:"authority,omitempty"`
	OperatorAddress string `protobuf:"bytes,2,opt,name=operator_address,json=operatorAddress,proto3" json:"operator_address,omitempty"`
	Certified       bool   `protobuf:"varint,3,opt,name=certified,proto3" json:"certified,omitempty"`
	Note            string `protobuf:"bytes,4,opt,name=note,proto3" json:"note,omitempty"`
}

func (m *MsgSetCertifiedOperator) Reset()         { *m = MsgSetCertifiedOperator{} }
func (m *MsgSetCertifiedOperator) String() string { return proto.CompactTextString(m) }
func (*MsgSetCertifiedOperator) ProtoMessage()    {}
func (*MsgSetCertifiedOperator) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultTx, []int{10}
}
func (m *MsgSetCertifiedOperator) XXX_Unmarshal(b []byte) error {
	return xxxMsgSetCertOp.Unmarshal(m, b)
}
func (m *MsgSetCertifiedOperator) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgSetCertOp.Marshal(b, m, d)
}
func (m *MsgSetCertifiedOperator) XXX_Merge(s proto.Message) { xxxMsgSetCertOp.Merge(m, s) }
func (m *MsgSetCertifiedOperator) XXX_Size() int             { return xxxMsgSetCertOp.Size(m) }
func (m *MsgSetCertifiedOperator) XXX_DiscardUnknown()       { xxxMsgSetCertOp.DiscardUnknown(m) }

var xxxMsgSetCertOp proto.InternalMessageInfo

type MsgSetCertifiedOperatorResponse struct{}

func (m *MsgSetCertifiedOperatorResponse) Reset()         { *m = MsgSetCertifiedOperatorResponse{} }
func (m *MsgSetCertifiedOperatorResponse) String() string { return proto.CompactTextString(m) }
func (*MsgSetCertifiedOperatorResponse) ProtoMessage()    {}
func (*MsgSetCertifiedOperatorResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultTx, []int{11}
}
func (m *MsgSetCertifiedOperatorResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgSetCertOpResp.Unmarshal(m, b)
}
func (m *MsgSetCertifiedOperatorResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgSetCertOpResp.Marshal(b, m, d)
}
func (m *MsgSetCertifiedOperatorResponse) XXX_Merge(s proto.Message) {
	xxxMsgSetCertOpResp.Merge(m, s)
}
func (m *MsgSetCertifiedOperatorResponse) XXX_Size() int       { return xxxMsgSetCertOpResp.Size(m) }
func (m *MsgSetCertifiedOperatorResponse) XXX_DiscardUnknown() { xxxMsgSetCertOpResp.DiscardUnknown(m) }

var xxxMsgSetCertOpResp proto.InternalMessageInfo

type MsgReinvestLockRewards struct {
	Owner  string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
	LockId uint64 `protobuf:"varint,2,opt,name=lock_id,json=lockId,proto3" json:"lock_id,omitempty"`
}

func (m *MsgReinvestLockRewards) Reset()         { *m = MsgReinvestLockRewards{} }
func (m *MsgReinvestLockRewards) String() string { return proto.CompactTextString(m) }
func (*MsgReinvestLockRewards) ProtoMessage()    {}
func (*MsgReinvestLockRewards) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultTx, []int{12}
}
func (m *MsgReinvestLockRewards) XXX_Unmarshal(b []byte) error {
	return xxxMsgReinvestLockRew.Unmarshal(m, b)
}
func (m *MsgReinvestLockRewards) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgReinvestLockRew.Marshal(b, m, d)
}
func (m *MsgReinvestLockRewards) XXX_Merge(s proto.Message) { xxxMsgReinvestLockRew.Merge(m, s) }
func (m *MsgReinvestLockRewards) XXX_Size() int             { return xxxMsgReinvestLockRew.Size(m) }
func (m *MsgReinvestLockRewards) XXX_DiscardUnknown()       { xxxMsgReinvestLockRew.DiscardUnknown(m) }

var xxxMsgReinvestLockRew proto.InternalMessageInfo

type MsgReinvestLockRewardsResponse struct {
	ReinvestedAmount string `protobuf:"bytes,1,opt,name=reinvested_amount,json=reinvestedAmount,proto3" json:"reinvested_amount,omitempty"`
	NewPrincipal     string `protobuf:"bytes,2,opt,name=new_principal,json=newPrincipal,proto3" json:"new_principal,omitempty"`
}

func (m *MsgReinvestLockRewardsResponse) Reset()         { *m = MsgReinvestLockRewardsResponse{} }
func (m *MsgReinvestLockRewardsResponse) String() string { return proto.CompactTextString(m) }
func (*MsgReinvestLockRewardsResponse) ProtoMessage()    {}
func (*MsgReinvestLockRewardsResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultTx, []int{13}
}
func (m *MsgReinvestLockRewardsResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgReinvestLockRewResp.Unmarshal(m, b)
}
func (m *MsgReinvestLockRewardsResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgReinvestLockRewResp.Marshal(b, m, d)
}
func (m *MsgReinvestLockRewardsResponse) XXX_Merge(s proto.Message) {
	xxxMsgReinvestLockRewResp.Merge(m, s)
}
func (m *MsgReinvestLockRewardsResponse) XXX_Size() int {
	return xxxMsgReinvestLockRewResp.Size(m)
}
func (m *MsgReinvestLockRewardsResponse) XXX_DiscardUnknown() {
	xxxMsgReinvestLockRewResp.DiscardUnknown(m)
}

var xxxMsgReinvestLockRewResp proto.InternalMessageInfo

type MsgSetAutoReinvest struct {
	Owner        string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
	LockId       uint64 `protobuf:"varint,2,opt,name=lock_id,json=lockId,proto3" json:"lock_id,omitempty"`
	AutoReinvest bool   `protobuf:"varint,3,opt,name=auto_reinvest,json=autoReinvest,proto3" json:"auto_reinvest,omitempty"`
}

func (m *MsgSetAutoReinvest) Reset()         { *m = MsgSetAutoReinvest{} }
func (m *MsgSetAutoReinvest) String() string { return proto.CompactTextString(m) }
func (*MsgSetAutoReinvest) ProtoMessage()    {}
func (*MsgSetAutoReinvest) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultTx, []int{14}
}
func (m *MsgSetAutoReinvest) XXX_Unmarshal(b []byte) error {
	return xxxMsgSetAutoReinvest.Unmarshal(m, b)
}
func (m *MsgSetAutoReinvest) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgSetAutoReinvest.Marshal(b, m, d)
}
func (m *MsgSetAutoReinvest) XXX_Merge(s proto.Message) { xxxMsgSetAutoReinvest.Merge(m, s) }
func (m *MsgSetAutoReinvest) XXX_Size() int             { return xxxMsgSetAutoReinvest.Size(m) }
func (m *MsgSetAutoReinvest) XXX_DiscardUnknown()       { xxxMsgSetAutoReinvest.DiscardUnknown(m) }

var xxxMsgSetAutoReinvest proto.InternalMessageInfo

type MsgSetAutoReinvestResponse struct {
	AutoReinvest bool `protobuf:"varint,1,opt,name=auto_reinvest,json=autoReinvest,proto3" json:"auto_reinvest,omitempty"`
}

func (m *MsgSetAutoReinvestResponse) Reset()         { *m = MsgSetAutoReinvestResponse{} }
func (m *MsgSetAutoReinvestResponse) String() string { return proto.CompactTextString(m) }
func (*MsgSetAutoReinvestResponse) ProtoMessage()    {}
func (*MsgSetAutoReinvestResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultTx, []int{15}
}
func (m *MsgSetAutoReinvestResponse) XXX_Unmarshal(b []byte) error {
	return xxxMsgSetAutoReinvestResp.Unmarshal(m, b)
}
func (m *MsgSetAutoReinvestResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxMsgSetAutoReinvestResp.Marshal(b, m, d)
}
func (m *MsgSetAutoReinvestResponse) XXX_Merge(s proto.Message) {
	xxxMsgSetAutoReinvestResp.Merge(m, s)
}
func (m *MsgSetAutoReinvestResponse) XXX_Size() int { return xxxMsgSetAutoReinvestResp.Size(m) }
func (m *MsgSetAutoReinvestResponse) XXX_DiscardUnknown() {
	xxxMsgSetAutoReinvestResp.DiscardUnknown(m)
}

var xxxMsgSetAutoReinvestResp proto.InternalMessageInfo

// --- STATE & QUERY MESSAGES (exact order in plan/lockvault/v1/query.proto) ---

type LockParams struct {
	AdminAuthority               string `protobuf:"bytes,1,opt,name=admin_authority,json=adminAuthority,proto3" json:"admin_authority,omitempty"`
	DefaultValidator             string `protobuf:"bytes,2,opt,name=default_validator,json=defaultValidator,proto3" json:"default_validator,omitempty"`
	Apr_6MBps                    uint64 `protobuf:"varint,3,opt,name=apr_6m_bps,json=apr6mBps,proto3" json:"apr_6m_bps,omitempty"`
	Apr_12MBps                   uint64 `protobuf:"varint,4,opt,name=apr_12m_bps,json=apr12mBps,proto3" json:"apr_12m_bps,omitempty"`
	LocksEnabled                 bool   `protobuf:"varint,5,opt,name=locks_enabled,json=locksEnabled,proto3" json:"locks_enabled,omitempty"`
	MinLockUplan                 string `protobuf:"bytes,6,opt,name=min_lock_uplan,json=minLockUplan,proto3" json:"min_lock_uplan,omitempty"`
	RequireCertifiedOperator     bool   `protobuf:"varint,7,opt,name=require_certified_operator,json=requireCertifiedOperator,proto3" json:"require_certified_operator,omitempty"`
	Tier1ReinvestCooldownSeconds uint64 `protobuf:"varint,8,opt,name=tier1_reinvest_cooldown_seconds,json=tier1ReinvestCooldownSeconds,proto3" json:"tier1_reinvest_cooldown_seconds,omitempty"`
}

func (m *LockParams) Reset()                       { *m = LockParams{} }
func (m *LockParams) String() string               { return proto.CompactTextString(m) }
func (*LockParams) ProtoMessage()                  {}
func (*LockParams) Descriptor() ([]byte, []int)    { return fileDescriptorLockVaultQuery, []int{0} }
func (m *LockParams) XXX_Unmarshal(b []byte) error { return xxxLockParams.Unmarshal(m, b) }
func (m *LockParams) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxLockParams.Marshal(b, m, d)
}
func (m *LockParams) XXX_Merge(s proto.Message) { xxxLockParams.Merge(m, s) }
func (m *LockParams) XXX_Size() int             { return xxxLockParams.Size(m) }
func (m *LockParams) XXX_DiscardUnknown()       { xxxLockParams.DiscardUnknown(m) }

var xxxLockParams proto.InternalMessageInfo

type LockRecord struct {
	Id               uint64 `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Owner            string `protobuf:"bytes,2,opt,name=owner,proto3" json:"owner,omitempty"`
	Amount           string `protobuf:"bytes,3,opt,name=amount,proto3" json:"amount,omitempty"`
	DurationMonths   uint64 `protobuf:"varint,4,opt,name=duration_months,json=durationMonths,proto3" json:"duration_months,omitempty"`
	AprBps           uint64 `protobuf:"varint,5,opt,name=apr_bps,json=aprBps,proto3" json:"apr_bps,omitempty"`
	StartTime        int64  `protobuf:"varint,6,opt,name=start_time,json=startTime,proto3" json:"start_time,omitempty"`
	UnlockTime       int64  `protobuf:"varint,7,opt,name=unlock_time,json=unlockTime,proto3" json:"unlock_time,omitempty"`
	LastClaimTime    int64  `protobuf:"varint,8,opt,name=last_claim_time,json=lastClaimTime,proto3" json:"last_claim_time,omitempty"`
	ValidatorAddress string `protobuf:"bytes,9,opt,name=validator_address,json=validatorAddress,proto3" json:"validator_address,omitempty"`
	Status           string `protobuf:"bytes,10,opt,name=status,proto3" json:"status,omitempty"`
	UnbondingEndTime int64  `protobuf:"varint,11,opt,name=unbonding_end_time,json=unbondingEndTime,proto3" json:"unbonding_end_time,omitempty"`
	AutoReinvest     bool   `protobuf:"varint,12,opt,name=auto_reinvest,json=autoReinvest,proto3" json:"auto_reinvest,omitempty"`
}

func (m *LockRecord) Reset()                       { *m = LockRecord{} }
func (m *LockRecord) String() string               { return proto.CompactTextString(m) }
func (*LockRecord) ProtoMessage()                  {}
func (*LockRecord) Descriptor() ([]byte, []int)    { return fileDescriptorLockVaultQuery, []int{1} }
func (m *LockRecord) XXX_Unmarshal(b []byte) error { return xxxLockRec.Unmarshal(m, b) }
func (m *LockRecord) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxLockRec.Marshal(b, m, d)
}
func (m *LockRecord) XXX_Merge(s proto.Message) { xxxLockRec.Merge(m, s) }
func (m *LockRecord) XXX_Size() int             { return xxxLockRec.Size(m) }
func (m *LockRecord) XXX_DiscardUnknown()       { xxxLockRec.DiscardUnknown(m) }

var xxxLockRec proto.InternalMessageInfo

type LockGenesisState struct {
	Params             *LockParams   `protobuf:"bytes,1,opt,name=params,proto3" json:"params,omitempty"`
	NextLockId         uint64        `protobuf:"varint,2,opt,name=next_lock_id,json=nextLockId,proto3" json:"next_lock_id,omitempty"`
	Locks              []*LockRecord `protobuf:"bytes,3,rep,name=locks,proto3" json:"locks,omitempty"`
	CertifiedOperators []string      `protobuf:"bytes,4,rep,name=certified_operators,json=certifiedOperators,proto3" json:"certified_operators,omitempty"`
}

func (m *LockGenesisState) Reset()                    { *m = LockGenesisState{} }
func (m *LockGenesisState) String() string            { return proto.CompactTextString(m) }
func (*LockGenesisState) ProtoMessage()               {}
func (*LockGenesisState) Descriptor() ([]byte, []int) { return fileDescriptorLockVaultQuery, []int{2} }
func (m *LockGenesisState) XXX_Unmarshal(b []byte) error {
	return xxxLockGenesis.Unmarshal(m, b)
}
func (m *LockGenesisState) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxLockGenesis.Marshal(b, m, d)
}
func (m *LockGenesisState) XXX_Merge(s proto.Message) { xxxLockGenesis.Merge(m, s) }
func (m *LockGenesisState) XXX_Size() int             { return xxxLockGenesis.Size(m) }
func (m *LockGenesisState) XXX_DiscardUnknown()       { xxxLockGenesis.DiscardUnknown(m) }

var xxxLockGenesis proto.InternalMessageInfo

func DefaultGenesisState() *LockGenesisState {
	return &LockGenesisState{
		Params: &LockParams{
			AdminAuthority:               "",
			DefaultValidator:             "",
			Apr_6MBps:                    1800,                         // Clean default 18% APR in code (on-chain configurable via update-params / x/gov)
			Apr_12MBps:                   2400,                         // Clean default 24% APR in code (on-chain configurable via update-params / x/gov)
			LocksEnabled:                 true,
			MinLockUplan:                 "250000000000",               // 250,000 PLAN institutional threshold!
			RequireCertifiedOperator:     true,                         // Must hold Active Validator Node / Pool Hub License!
			Tier1ReinvestCooldownSeconds: DefaultTier1ReinvestCooldown, // 12h manual-only reinvest cooldown for Tier-1 regular wallets
		},
		NextLockId:         1,
		Locks:              []*LockRecord{},
		CertifiedOperators: []string{},
	}
}

func (gs LockGenesisState) Validate() error {
	if gs.Params == nil {
		return fmt.Errorf("lockvault params cannot be nil")
	}
	if gs.Params.AdminAuthority != "" {
		if _, err := sdk.AccAddressFromBech32(gs.Params.AdminAuthority); err != nil {
			return fmt.Errorf("invalid admin_authority %s: %w", gs.Params.AdminAuthority, err)
		}
	}
	if gs.Params.DefaultValidator != "" {
		if _, err := sdk.ValAddressFromBech32(gs.Params.DefaultValidator); err != nil {
			return fmt.Errorf("invalid default_validator %s: %w", gs.Params.DefaultValidator, err)
		}
	}
	if gs.Params.Apr_6MBps > 50000 || gs.Params.Apr_12MBps > 50000 {
		return fmt.Errorf("APR bps exceeds safety cap (50000)")
	}
	for _, op := range gs.CertifiedOperators {
		if _, err := sdk.AccAddressFromBech32(op); err != nil {
			return fmt.Errorf("invalid certified operator %s: %w", op, err)
		}
	}
	seenIDs := make(map[uint64]bool, len(gs.Locks))
	for i, l := range gs.Locks {
		if l == nil {
			return fmt.Errorf("lock at index %d is nil", i)
		}
		if l.Id == 0 || seenIDs[l.Id] {
			return fmt.Errorf("invalid or duplicate lock id %d", l.Id)
		}
		seenIDs[l.Id] = true
		if _, err := sdk.AccAddressFromBech32(l.Owner); err != nil {
			return fmt.Errorf("invalid lock owner %s: %w", l.Owner, err)
		}
	}
	return nil
}

type QueryPoolStatusRequest struct{}

func (m *QueryPoolStatusRequest) Reset()         { *m = QueryPoolStatusRequest{} }
func (m *QueryPoolStatusRequest) String() string { return proto.CompactTextString(m) }
func (*QueryPoolStatusRequest) ProtoMessage()    {}
func (*QueryPoolStatusRequest) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultQuery, []int{3}
}
func (m *QueryPoolStatusRequest) XXX_Unmarshal(b []byte) error {
	return xxxQPoolReq.Unmarshal(m, b)
}
func (m *QueryPoolStatusRequest) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxQPoolReq.Marshal(b, m, d)
}
func (m *QueryPoolStatusRequest) XXX_Merge(s proto.Message) { xxxQPoolReq.Merge(m, s) }
func (m *QueryPoolStatusRequest) XXX_Size() int             { return xxxQPoolReq.Size(m) }
func (m *QueryPoolStatusRequest) XXX_DiscardUnknown()       { xxxQPoolReq.DiscardUnknown(m) }

var xxxQPoolReq proto.InternalMessageInfo

type QueryPoolStatusResponse struct {
	Params             *LockParams `protobuf:"bytes,1,opt,name=params,proto3" json:"params,omitempty"`
	VaultAddress       string      `protobuf:"bytes,2,opt,name=vault_address,json=vaultAddress,proto3" json:"vault_address,omitempty"`
	VaultLiquidUplan   string      `protobuf:"bytes,3,opt,name=vault_liquid_uplan,json=vaultLiquidUplan,proto3" json:"vault_liquid_uplan,omitempty"`
	VaultStakedUplan   string      `protobuf:"bytes,4,opt,name=vault_staked_uplan,json=vaultStakedUplan,proto3" json:"vault_staked_uplan,omitempty"`
	TotalLockedUplan   string      `protobuf:"bytes,5,opt,name=total_locked_uplan,json=totalLockedUplan,proto3" json:"total_locked_uplan,omitempty"`
	ActiveLocksCount   uint64      `protobuf:"varint,6,opt,name=active_locks_count,json=activeLocksCount,proto3" json:"active_locks_count,omitempty"`
	CertifiedOperators []string    `protobuf:"bytes,7,rep,name=certified_operators,json=certifiedOperators,proto3" json:"certified_operators,omitempty"`
}

func (m *QueryPoolStatusResponse) Reset()         { *m = QueryPoolStatusResponse{} }
func (m *QueryPoolStatusResponse) String() string { return proto.CompactTextString(m) }
func (*QueryPoolStatusResponse) ProtoMessage()    {}
func (*QueryPoolStatusResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultQuery, []int{4}
}
func (m *QueryPoolStatusResponse) XXX_Unmarshal(b []byte) error {
	return xxxQPoolResp.Unmarshal(m, b)
}
func (m *QueryPoolStatusResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxQPoolResp.Marshal(b, m, d)
}
func (m *QueryPoolStatusResponse) XXX_Merge(s proto.Message) { xxxQPoolResp.Merge(m, s) }
func (m *QueryPoolStatusResponse) XXX_Size() int             { return xxxQPoolResp.Size(m) }
func (m *QueryPoolStatusResponse) XXX_DiscardUnknown()       { xxxQPoolResp.DiscardUnknown(m) }

var xxxQPoolResp proto.InternalMessageInfo

type QueryLocksByOwnerRequest struct {
	Owner string `protobuf:"bytes,1,opt,name=owner,proto3" json:"owner,omitempty"`
}

func (m *QueryLocksByOwnerRequest) Reset()         { *m = QueryLocksByOwnerRequest{} }
func (m *QueryLocksByOwnerRequest) String() string { return proto.CompactTextString(m) }
func (*QueryLocksByOwnerRequest) ProtoMessage()    {}
func (*QueryLocksByOwnerRequest) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultQuery, []int{5}
}
func (m *QueryLocksByOwnerRequest) XXX_Unmarshal(b []byte) error {
	return xxxQLocksReq.Unmarshal(m, b)
}
func (m *QueryLocksByOwnerRequest) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxQLocksReq.Marshal(b, m, d)
}
func (m *QueryLocksByOwnerRequest) XXX_Merge(s proto.Message) { xxxQLocksReq.Merge(m, s) }
func (m *QueryLocksByOwnerRequest) XXX_Size() int             { return xxxQLocksReq.Size(m) }
func (m *QueryLocksByOwnerRequest) XXX_DiscardUnknown()       { xxxQLocksReq.DiscardUnknown(m) }

var xxxQLocksReq proto.InternalMessageInfo

type QueryLocksByOwnerResponse struct {
	Locks []*LockRecord `protobuf:"bytes,1,rep,name=locks,proto3" json:"locks,omitempty"`
}

func (m *QueryLocksByOwnerResponse) Reset()         { *m = QueryLocksByOwnerResponse{} }
func (m *QueryLocksByOwnerResponse) String() string { return proto.CompactTextString(m) }
func (*QueryLocksByOwnerResponse) ProtoMessage()    {}
func (*QueryLocksByOwnerResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultQuery, []int{6}
}
func (m *QueryLocksByOwnerResponse) XXX_Unmarshal(b []byte) error {
	return xxxQLocksResp.Unmarshal(m, b)
}
func (m *QueryLocksByOwnerResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxQLocksResp.Marshal(b, m, d)
}
func (m *QueryLocksByOwnerResponse) XXX_Merge(s proto.Message) { xxxQLocksResp.Merge(m, s) }
func (m *QueryLocksByOwnerResponse) XXX_Size() int             { return xxxQLocksResp.Size(m) }
func (m *QueryLocksByOwnerResponse) XXX_DiscardUnknown()       { xxxQLocksResp.DiscardUnknown(m) }

var xxxQLocksResp proto.InternalMessageInfo

type QueryTier1ReinvestStatusRequest struct {
	Address string `protobuf:"bytes,1,opt,name=address,proto3" json:"address,omitempty"`
}

func (m *QueryTier1ReinvestStatusRequest) Reset()         { *m = QueryTier1ReinvestStatusRequest{} }
func (m *QueryTier1ReinvestStatusRequest) String() string { return proto.CompactTextString(m) }
func (*QueryTier1ReinvestStatusRequest) ProtoMessage()    {}
func (*QueryTier1ReinvestStatusRequest) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultQuery, []int{7}
}
func (m *QueryTier1ReinvestStatusRequest) XXX_Unmarshal(b []byte) error {
	return xxxQTier1Req.Unmarshal(m, b)
}
func (m *QueryTier1ReinvestStatusRequest) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxQTier1Req.Marshal(b, m, d)
}
func (m *QueryTier1ReinvestStatusRequest) XXX_Merge(s proto.Message) { xxxQTier1Req.Merge(m, s) }
func (m *QueryTier1ReinvestStatusRequest) XXX_Size() int             { return xxxQTier1Req.Size(m) }
func (m *QueryTier1ReinvestStatusRequest) XXX_DiscardUnknown()       { xxxQTier1Req.DiscardUnknown(m) }

var xxxQTier1Req proto.InternalMessageInfo

type QueryTier1ReinvestStatusResponse struct {
	LastReinvestTime  int64  `protobuf:"varint,1,opt,name=last_reinvest_time,json=lastReinvestTime,proto3" json:"last_reinvest_time,omitempty"`
	NextAvailableTime int64  `protobuf:"varint,2,opt,name=next_available_time,json=nextAvailableTime,proto3" json:"next_available_time,omitempty"`
	CooldownSeconds   uint64 `protobuf:"varint,3,opt,name=cooldown_seconds,json=cooldownSeconds,proto3" json:"cooldown_seconds,omitempty"`
	IsExemptOperator  bool   `protobuf:"varint,4,opt,name=is_exempt_operator,json=isExemptOperator,proto3" json:"is_exempt_operator,omitempty"`
}

func (m *QueryTier1ReinvestStatusResponse) Reset()         { *m = QueryTier1ReinvestStatusResponse{} }
func (m *QueryTier1ReinvestStatusResponse) String() string { return proto.CompactTextString(m) }
func (*QueryTier1ReinvestStatusResponse) ProtoMessage()    {}
func (*QueryTier1ReinvestStatusResponse) Descriptor() ([]byte, []int) {
	return fileDescriptorLockVaultQuery, []int{8}
}
func (m *QueryTier1ReinvestStatusResponse) XXX_Unmarshal(b []byte) error {
	return xxxQTier1Resp.Unmarshal(m, b)
}
func (m *QueryTier1ReinvestStatusResponse) XXX_Marshal(b []byte, d bool) ([]byte, error) {
	return xxxQTier1Resp.Marshal(b, m, d)
}
func (m *QueryTier1ReinvestStatusResponse) XXX_Merge(s proto.Message) { xxxQTier1Resp.Merge(m, s) }
func (m *QueryTier1ReinvestStatusResponse) XXX_Size() int             { return xxxQTier1Resp.Size(m) }
func (m *QueryTier1ReinvestStatusResponse) XXX_DiscardUnknown() {
	xxxQTier1Resp.DiscardUnknown(m)
}

var xxxQTier1Resp proto.InternalMessageInfo

func init() {
	proto.RegisterType((*MsgCreateLock)(nil), "plan.lockvault.v1.MsgCreateLock")
	proto.RegisterType((*MsgCreateLockResponse)(nil), "plan.lockvault.v1.MsgCreateLockResponse")
	proto.RegisterType((*MsgClaimLockRewards)(nil), "plan.lockvault.v1.MsgClaimLockRewards")
	proto.RegisterType((*MsgClaimLockRewardsResponse)(nil), "plan.lockvault.v1.MsgClaimLockRewardsResponse")
	proto.RegisterType((*MsgUnlock)(nil), "plan.lockvault.v1.MsgUnlock")
	proto.RegisterType((*MsgUnlockResponse)(nil), "plan.lockvault.v1.MsgUnlockResponse")
	proto.RegisterType((*MsgHarvestPoolStaking)(nil), "plan.lockvault.v1.MsgHarvestPoolStaking")
	proto.RegisterType((*MsgHarvestPoolStakingResponse)(nil), "plan.lockvault.v1.MsgHarvestPoolStakingResponse")
	proto.RegisterType((*MsgUpdateLockParams)(nil), "plan.lockvault.v1.MsgUpdateLockParams")
	proto.RegisterType((*MsgUpdateLockParamsResponse)(nil), "plan.lockvault.v1.MsgUpdateLockParamsResponse")
	proto.RegisterType((*MsgSetCertifiedOperator)(nil), "plan.lockvault.v1.MsgSetCertifiedOperator")
	proto.RegisterType((*MsgSetCertifiedOperatorResponse)(nil), "plan.lockvault.v1.MsgSetCertifiedOperatorResponse")
	proto.RegisterType((*MsgReinvestLockRewards)(nil), "plan.lockvault.v1.MsgReinvestLockRewards")
	proto.RegisterType((*MsgReinvestLockRewardsResponse)(nil), "plan.lockvault.v1.MsgReinvestLockRewardsResponse")
	proto.RegisterType((*MsgSetAutoReinvest)(nil), "plan.lockvault.v1.MsgSetAutoReinvest")
	proto.RegisterType((*MsgSetAutoReinvestResponse)(nil), "plan.lockvault.v1.MsgSetAutoReinvestResponse")

	proto.RegisterType((*LockParams)(nil), "plan.lockvault.v1.LockParams")
	proto.RegisterType((*LockRecord)(nil), "plan.lockvault.v1.LockRecord")
	proto.RegisterType((*LockGenesisState)(nil), "plan.lockvault.v1.LockGenesisState")
	proto.RegisterType((*QueryPoolStatusRequest)(nil), "plan.lockvault.v1.QueryPoolStatusRequest")
	proto.RegisterType((*QueryPoolStatusResponse)(nil), "plan.lockvault.v1.QueryPoolStatusResponse")
	proto.RegisterType((*QueryLocksByOwnerRequest)(nil), "plan.lockvault.v1.QueryLocksByOwnerRequest")
	proto.RegisterType((*QueryLocksByOwnerResponse)(nil), "plan.lockvault.v1.QueryLocksByOwnerResponse")
	proto.RegisterType((*QueryTier1ReinvestStatusRequest)(nil), "plan.lockvault.v1.QueryTier1ReinvestStatusRequest")
	proto.RegisterType((*QueryTier1ReinvestStatusResponse)(nil), "plan.lockvault.v1.QueryTier1ReinvestStatusResponse")
}

func RegisterLegacyAminoCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgCreateLock{}, "plan/lockvault/MsgCreateLock", nil)
	cdc.RegisterConcrete(&MsgClaimLockRewards{}, "plan/lockvault/MsgClaimLockRewards", nil)
	cdc.RegisterConcrete(&MsgUnlock{}, "plan/lockvault/MsgUnlock", nil)
	cdc.RegisterConcrete(&MsgHarvestPoolStaking{}, "plan/lockvault/MsgHarvestPoolStaking", nil)
	cdc.RegisterConcrete(&MsgUpdateLockParams{}, "plan/lockvault/MsgUpdateLockParams", nil)
	cdc.RegisterConcrete(&MsgSetCertifiedOperator{}, "plan/lockvault/MsgSetCertifiedOperator", nil)
	cdc.RegisterConcrete(&MsgReinvestLockRewards{}, "plan/lockvault/MsgReinvestLockRewards", nil)
	cdc.RegisterConcrete(&MsgSetAutoReinvest{}, "plan/lockvault/MsgSetAutoReinvest", nil)
}

func RegisterInterfaces(registry codectypes.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgCreateLock{},
		&MsgClaimLockRewards{},
		&MsgUnlock{},
		&MsgHarvestPoolStaking{},
		&MsgUpdateLockParams{},
		&MsgSetCertifiedOperator{},
		&MsgReinvestLockRewards{},
		&MsgSetAutoReinvest{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}
