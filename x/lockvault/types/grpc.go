package types

import (
	"context"

	grpc1 "github.com/cosmos/gogoproto/grpc"
	"google.golang.org/grpc"
)

type MsgClient interface {
	CreateLock(ctx context.Context, in *MsgCreateLock, opts ...grpc.CallOption) (*MsgCreateLockResponse, error)
	ClaimLockRewards(ctx context.Context, in *MsgClaimLockRewards, opts ...grpc.CallOption) (*MsgClaimLockRewardsResponse, error)
	Unlock(ctx context.Context, in *MsgUnlock, opts ...grpc.CallOption) (*MsgUnlockResponse, error)
	HarvestPoolStaking(ctx context.Context, in *MsgHarvestPoolStaking, opts ...grpc.CallOption) (*MsgHarvestPoolStakingResponse, error)
	UpdateLockParams(ctx context.Context, in *MsgUpdateLockParams, opts ...grpc.CallOption) (*MsgUpdateLockParamsResponse, error)
	SetCertifiedOperator(ctx context.Context, in *MsgSetCertifiedOperator, opts ...grpc.CallOption) (*MsgSetCertifiedOperatorResponse, error)
	ReinvestLockRewards(ctx context.Context, in *MsgReinvestLockRewards, opts ...grpc.CallOption) (*MsgReinvestLockRewardsResponse, error)
	SetAutoReinvest(ctx context.Context, in *MsgSetAutoReinvest, opts ...grpc.CallOption) (*MsgSetAutoReinvestResponse, error)
}

type msgClient struct{ cc grpc1.ClientConn }

func NewMsgClient(cc grpc1.ClientConn) MsgClient { return &msgClient{cc} }

func (c *msgClient) CreateLock(ctx context.Context, in *MsgCreateLock, opts ...grpc.CallOption) (*MsgCreateLockResponse, error) {
	out := new(MsgCreateLockResponse)
	if err := c.cc.Invoke(ctx, "/plan.lockvault.v1.Msg/CreateLock", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) ClaimLockRewards(ctx context.Context, in *MsgClaimLockRewards, opts ...grpc.CallOption) (*MsgClaimLockRewardsResponse, error) {
	out := new(MsgClaimLockRewardsResponse)
	if err := c.cc.Invoke(ctx, "/plan.lockvault.v1.Msg/ClaimLockRewards", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) Unlock(ctx context.Context, in *MsgUnlock, opts ...grpc.CallOption) (*MsgUnlockResponse, error) {
	out := new(MsgUnlockResponse)
	if err := c.cc.Invoke(ctx, "/plan.lockvault.v1.Msg/Unlock", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) HarvestPoolStaking(ctx context.Context, in *MsgHarvestPoolStaking, opts ...grpc.CallOption) (*MsgHarvestPoolStakingResponse, error) {
	out := new(MsgHarvestPoolStakingResponse)
	if err := c.cc.Invoke(ctx, "/plan.lockvault.v1.Msg/HarvestPoolStaking", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) UpdateLockParams(ctx context.Context, in *MsgUpdateLockParams, opts ...grpc.CallOption) (*MsgUpdateLockParamsResponse, error) {
	out := new(MsgUpdateLockParamsResponse)
	if err := c.cc.Invoke(ctx, "/plan.lockvault.v1.Msg/UpdateLockParams", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) SetCertifiedOperator(ctx context.Context, in *MsgSetCertifiedOperator, opts ...grpc.CallOption) (*MsgSetCertifiedOperatorResponse, error) {
	out := new(MsgSetCertifiedOperatorResponse)
	if err := c.cc.Invoke(ctx, "/plan.lockvault.v1.Msg/SetCertifiedOperator", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) ReinvestLockRewards(ctx context.Context, in *MsgReinvestLockRewards, opts ...grpc.CallOption) (*MsgReinvestLockRewardsResponse, error) {
	out := new(MsgReinvestLockRewardsResponse)
	if err := c.cc.Invoke(ctx, "/plan.lockvault.v1.Msg/ReinvestLockRewards", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *msgClient) SetAutoReinvest(ctx context.Context, in *MsgSetAutoReinvest, opts ...grpc.CallOption) (*MsgSetAutoReinvestResponse, error) {
	out := new(MsgSetAutoReinvestResponse)
	if err := c.cc.Invoke(ctx, "/plan.lockvault.v1.Msg/SetAutoReinvest", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

type MsgServer interface {
	CreateLock(context.Context, *MsgCreateLock) (*MsgCreateLockResponse, error)
	ClaimLockRewards(context.Context, *MsgClaimLockRewards) (*MsgClaimLockRewardsResponse, error)
	Unlock(context.Context, *MsgUnlock) (*MsgUnlockResponse, error)
	HarvestPoolStaking(context.Context, *MsgHarvestPoolStaking) (*MsgHarvestPoolStakingResponse, error)
	UpdateLockParams(context.Context, *MsgUpdateLockParams) (*MsgUpdateLockParamsResponse, error)
	SetCertifiedOperator(context.Context, *MsgSetCertifiedOperator) (*MsgSetCertifiedOperatorResponse, error)
	ReinvestLockRewards(context.Context, *MsgReinvestLockRewards) (*MsgReinvestLockRewardsResponse, error)
	SetAutoReinvest(context.Context, *MsgSetAutoReinvest) (*MsgSetAutoReinvestResponse, error)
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
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plan.lockvault.v1.Msg/" + method}
			return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
				return fn(srv.(MsgServer), ctx, req.(*Req))
			})
		},
	}
}

var _Msg_serviceDesc = grpc.ServiceDesc{
	ServiceName: "plan.lockvault.v1.Msg",
	HandlerType: (*MsgServer)(nil),
	Methods: []grpc.MethodDesc{
		makeUnaryHandler(MsgServer.CreateLock, "CreateLock"),
		makeUnaryHandler(MsgServer.ClaimLockRewards, "ClaimLockRewards"),
		makeUnaryHandler(MsgServer.Unlock, "Unlock"),
		makeUnaryHandler(MsgServer.HarvestPoolStaking, "HarvestPoolStaking"),
		makeUnaryHandler(MsgServer.UpdateLockParams, "UpdateLockParams"),
		makeUnaryHandler(MsgServer.SetCertifiedOperator, "SetCertifiedOperator"),
		makeUnaryHandler(MsgServer.ReinvestLockRewards, "ReinvestLockRewards"),
		makeUnaryHandler(MsgServer.SetAutoReinvest, "SetAutoReinvest"),
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "plan/lockvault/v1/tx.proto",
}

// --- QUERY SERVICE ---

type QueryClient interface {
	PoolStatus(ctx context.Context, in *QueryPoolStatusRequest, opts ...grpc.CallOption) (*QueryPoolStatusResponse, error)
	LocksByOwner(ctx context.Context, in *QueryLocksByOwnerRequest, opts ...grpc.CallOption) (*QueryLocksByOwnerResponse, error)
	Tier1ReinvestStatus(ctx context.Context, in *QueryTier1ReinvestStatusRequest, opts ...grpc.CallOption) (*QueryTier1ReinvestStatusResponse, error)
}

type queryClient struct{ cc grpc1.ClientConn }

func NewQueryClient(cc grpc1.ClientConn) QueryClient { return &queryClient{cc} }

func (c *queryClient) PoolStatus(ctx context.Context, in *QueryPoolStatusRequest, opts ...grpc.CallOption) (*QueryPoolStatusResponse, error) {
	out := new(QueryPoolStatusResponse)
	if err := c.cc.Invoke(ctx, "/plan.lockvault.v1.Query/PoolStatus", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *queryClient) LocksByOwner(ctx context.Context, in *QueryLocksByOwnerRequest, opts ...grpc.CallOption) (*QueryLocksByOwnerResponse, error) {
	out := new(QueryLocksByOwnerResponse)
	if err := c.cc.Invoke(ctx, "/plan.lockvault.v1.Query/LocksByOwner", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *queryClient) Tier1ReinvestStatus(ctx context.Context, in *QueryTier1ReinvestStatusRequest, opts ...grpc.CallOption) (*QueryTier1ReinvestStatusResponse, error) {
	out := new(QueryTier1ReinvestStatusResponse)
	if err := c.cc.Invoke(ctx, "/plan.lockvault.v1.Query/Tier1ReinvestStatus", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

type QueryServer interface {
	PoolStatus(context.Context, *QueryPoolStatusRequest) (*QueryPoolStatusResponse, error)
	LocksByOwner(context.Context, *QueryLocksByOwnerRequest) (*QueryLocksByOwnerResponse, error)
	Tier1ReinvestStatus(context.Context, *QueryTier1ReinvestStatusRequest) (*QueryTier1ReinvestStatusResponse, error)
}

func RegisterQueryServer(s grpc1.Server, srv QueryServer) {
	s.RegisterService(&_Query_serviceDesc, srv)
}

var _Query_serviceDesc = grpc.ServiceDesc{
	ServiceName: "plan.lockvault.v1.Query",
	HandlerType: (*QueryServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "PoolStatus",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(QueryPoolStatusRequest)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(QueryServer).PoolStatus(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plan.lockvault.v1.Query/PoolStatus"}
				return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(QueryServer).PoolStatus(ctx, req.(*QueryPoolStatusRequest))
				})
			},
		},
		{
			MethodName: "LocksByOwner",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(QueryLocksByOwnerRequest)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(QueryServer).LocksByOwner(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plan.lockvault.v1.Query/LocksByOwner"}
				return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(QueryServer).LocksByOwner(ctx, req.(*QueryLocksByOwnerRequest))
				})
			},
		},
		{
			MethodName: "Tier1ReinvestStatus",
			Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
				in := new(QueryTier1ReinvestStatusRequest)
				if err := dec(in); err != nil {
					return nil, err
				}
				if interceptor == nil {
					return srv.(QueryServer).Tier1ReinvestStatus(ctx, in)
				}
				info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plan.lockvault.v1.Query/Tier1ReinvestStatus"}
				return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.(QueryServer).Tier1ReinvestStatus(ctx, req.(*QueryTier1ReinvestStatusRequest))
				})
			},
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "plan/lockvault/v1/query.proto",
}
