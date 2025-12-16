package server

import (
	"github.com/julibits/kratos-layout/internal/conf"
	userv1 "github.com/julibits/kratos-layout/internal/gen/api/user/v1"
	"github.com/julibits/kratos-layout/internal/service"
	"github.com/julibits/kratos-layout/internal/utils"

	"github.com/go-kratos/kratos/contrib/middleware/validate/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(c *conf.Server, userService *service.UserService, logger log.Logger) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			validate.ProtoValidate(),
			recovery.Recovery(),
			utils.TraceServer(),
			utils.MetaServer(),
			utils.LogServer(logger),
		),
	}
	if c.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Grpc.Network))
	}
	if c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	userv1.RegisterUserServer(srv, userService)
	return srv
}
