package types

import (
	"context"

	grpc1 "github.com/cosmos/gogoproto/grpc"
	"google.golang.org/grpc"
)

type MsgClient interface {
	StakeVault(ctx context.Context, in *MsgStakeVault, opts ...grpc.CallOption) (*MsgStakeVaultResponse, error)
	UnstakeVault(ctx context.Context, in *MsgUnstakeVault, opts ...grpc.CallOption) (*MsgUnstakeVaultResponse, error)
	HarvestVaultRewards(ctx context.Context, in *MsgHarvestVaultRewards, opts ...grpc.CallOption) (*MsgHarvestVaultRewardsResponse, error)
	TransferVaultFunds(ctx context.Context, in *MsgTransferVaultFunds, opts ...grpc.CallOption) (*MsgTransferVaultFundsResponse, error)
	SetAllocation(ctx context.Context, in *MsgSetAllocation, opts ...grpc.CallOption) (*MsgSetAllocationResponse, error)
	ClaimUnlocked(ctx context.Context, in *MsgClaimUnlocked, opts ...grpc.CallOption) (*MsgClaimUnlockedResponse, error)
	UpdateClaimParams(ctx context.Context, in *MsgUpdateClaimParams, opts ...grpc.CallOption) (*MsgUpdateClaimParamsResponse, error)
}

type msgClient struct{ cc grpc1.ClientConn }

func NewMsgClient(cc grpc1.ClientConn) MsgClient { return &msgClient{cc} }

func (c *msgClient) StakeVault(ctx context.Context, in *MsgStakeVault, opts ...grpc.CallOption) (*MsgStakeVaultResponse, error) {
	out := new(MsgStakeVaultResponse)
	if err := c.cc.Invoke(ctx, "/plan.claim.v1.Msg/StakeVault", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) UnstakeVault(ctx context.Context, in *MsgUnstakeVault, opts ...grpc.CallOption) (*MsgUnstakeVaultResponse, error) {
	out := new(MsgUnstakeVaultResponse)
	if err := c.cc.Invoke(ctx, "/plan.claim.v1.Msg/UnstakeVault", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) HarvestVaultRewards(ctx context.Context, in *MsgHarvestVaultRewards, opts ...grpc.CallOption) (*MsgHarvestVaultRewardsResponse, error) {
	out := new(MsgHarvestVaultRewardsResponse)
	if err := c.cc.Invoke(ctx, "/plan.claim.v1.Msg/HarvestVaultRewards", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) TransferVaultFunds(ctx context.Context, in *MsgTransferVaultFunds, opts ...grpc.CallOption) (*MsgTransferVaultFundsResponse, error) {
	out := new(MsgTransferVaultFundsResponse)
	if err := c.cc.Invoke(ctx, "/plan.claim.v1.Msg/TransferVaultFunds", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) SetAllocation(ctx context.Context, in *MsgSetAllocation, opts ...grpc.CallOption) (*MsgSetAllocationResponse, error) {
	out := new(MsgSetAllocationResponse)
	if err := c.cc.Invoke(ctx, "/plan.claim.v1.Msg/SetAllocation", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) ClaimUnlocked(ctx context.Context, in *MsgClaimUnlocked, opts ...grpc.CallOption) (*MsgClaimUnlockedResponse, error) {
	out := new(MsgClaimUnlockedResponse)
	if err := c.cc.Invoke(ctx, "/plan.claim.v1.Msg/ClaimUnlocked", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) UpdateClaimParams(ctx context.Context, in *MsgUpdateClaimParams, opts ...grpc.CallOption) (*MsgUpdateClaimParamsResponse, error) {
	out := new(MsgUpdateClaimParamsResponse)
	if err := c.cc.Invoke(ctx, "/plan.claim.v1.Msg/UpdateClaimParams", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

type MsgServer interface {
	StakeVault(context.Context, *MsgStakeVault) (*MsgStakeVaultResponse, error)
	UnstakeVault(context.Context, *MsgUnstakeVault) (*MsgUnstakeVaultResponse, error)
	HarvestVaultRewards(context.Context, *MsgHarvestVaultRewards) (*MsgHarvestVaultRewardsResponse, error)
	TransferVaultFunds(context.Context, *MsgTransferVaultFunds) (*MsgTransferVaultFundsResponse, error)
	SetAllocation(context.Context, *MsgSetAllocation) (*MsgSetAllocationResponse, error)
	ClaimUnlocked(context.Context, *MsgClaimUnlocked) (*MsgClaimUnlockedResponse, error)
	UpdateClaimParams(context.Context, *MsgUpdateClaimParams) (*MsgUpdateClaimParamsResponse, error)
}

func RegisterMsgServer(s grpc1.Server, srv MsgServer) {
	s.RegisterService(&_Msg_serviceDesc, srv)
}

func makeUnaryHandler[Req any, Resp any](fn func(MsgServer, context.Context, *Req) (*Resp, error), method string) grpc.MethodDesc {
	return grpc.MethodDesc{
		MethodName: method,
		Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
			in := new(Req)
			if err := dec(in); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return fn(srv.(MsgServer), ctx, in)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plan.claim.v1.Msg/" + method}
			return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
				return fn(srv.(MsgServer), ctx, req.(*Req))
			})
		},
	}
}

var _Msg_serviceDesc = grpc.ServiceDesc{
	ServiceName: "plan.claim.v1.Msg",
	HandlerType: (*MsgServer)(nil),
	Methods: []grpc.MethodDesc{
		makeUnaryHandler(MsgServer.StakeVault, "StakeVault"),
		makeUnaryHandler(MsgServer.UnstakeVault, "UnstakeVault"),
		makeUnaryHandler(MsgServer.HarvestVaultRewards, "HarvestVaultRewards"),
		makeUnaryHandler(MsgServer.TransferVaultFunds, "TransferVaultFunds"),
		makeUnaryHandler(MsgServer.SetAllocation, "SetAllocation"),
		makeUnaryHandler(MsgServer.ClaimUnlocked, "ClaimUnlocked"),
		makeUnaryHandler(MsgServer.UpdateClaimParams, "UpdateClaimParams"),
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "plan/claim/v1/tx.proto",
}

// --- QUERY SERVICE ---

type QueryClient interface {
	VaultStatus(ctx context.Context, in *QueryVaultStatusRequest, opts ...grpc.CallOption) (*QueryVaultStatusResponse, error)
	Allocation(ctx context.Context, in *QueryAllocationRequest, opts ...grpc.CallOption) (*QueryAllocationResponse, error)
}

type queryClient struct{ cc grpc1.ClientConn }

func NewQueryClient(cc grpc1.ClientConn) QueryClient { return &queryClient{cc} }

func (c *queryClient) VaultStatus(ctx context.Context, in *QueryVaultStatusRequest, opts ...grpc.CallOption) (*QueryVaultStatusResponse, error) {
	out := new(QueryVaultStatusResponse)
	if err := c.cc.Invoke(ctx, "/plan.claim.v1.Query/VaultStatus", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *queryClient) Allocation(ctx context.Context, in *QueryAllocationRequest, opts ...grpc.CallOption) (*QueryAllocationResponse, error) {
	out := new(QueryAllocationResponse)
	if err := c.cc.Invoke(ctx, "/plan.claim.v1.Query/Allocation", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

type QueryServer interface {
	VaultStatus(context.Context, *QueryVaultStatusRequest) (*QueryVaultStatusResponse, error)
	Allocation(context.Context, *QueryAllocationRequest) (*QueryAllocationResponse, error)
}

func RegisterQueryServer(s grpc1.Server, srv QueryServer) {
	s.RegisterService(&_Query_serviceDesc, srv)
}

var _Query_serviceDesc = grpc.ServiceDesc{
	ServiceName: "plan.claim.v1.Query",
	HandlerType: (*QueryServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "VaultStatus",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(QueryVaultStatusRequest)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(QueryServer).VaultStatus(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plan.claim.v1.Query/VaultStatus"}
				return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(QueryServer).VaultStatus(ctx, req.(*QueryVaultStatusRequest))
				})
			},
		},
		{
			MethodName: "Allocation",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(QueryAllocationRequest)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(QueryServer).Allocation(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plan.claim.v1.Query/Allocation"}
				return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(QueryServer).Allocation(ctx, req.(*QueryAllocationRequest))
				})
			},
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "plan/claim/v1/query.proto",
}
