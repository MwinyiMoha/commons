package grpcserver

import (
	"github.com/mwinyimoha/commons/pkg/grpcerrors"
	"google.golang.org/grpc"
)

// Config controls construction of a gRPC server.
type Config struct {
	// ServiceName is emitted in rich error metadata.
	ServiceName string
	// ErrorDomain is emitted as google.rpc.ErrorInfo.domain. Defaults to
	// "app" inside grpcerrors.
	ErrorDomain string
	// UnaryInterceptors are appended after the rich error interceptor.
	UnaryInterceptors []grpc.UnaryServerInterceptor
	// Options are appended after the generated ChainUnaryInterceptor option.
	Options []grpc.ServerOption
}

// New constructs a gRPC server with safe defaults, including AIP-193 rich
// error formatting for commons/pkg/errors application errors.
func New(cfg Config) *grpc.Server {
	interceptors := make([]grpc.UnaryServerInterceptor, 0, 1+len(cfg.UnaryInterceptors))
	interceptors = append(interceptors, RichErrorUnaryInterceptor(cfg))
	interceptors = append(interceptors, cfg.UnaryInterceptors...)

	opts := make([]grpc.ServerOption, 0, 1+len(cfg.Options))
	opts = append(opts, grpc.ChainUnaryInterceptor(interceptors...))
	opts = append(opts, cfg.Options...)

	return grpc.NewServer(opts...)
}

// RichErrorUnaryInterceptor converts custom application errors returned by RPC
// handlers into AIP-193 rich gRPC status errors.
func RichErrorUnaryInterceptor(cfg Config) grpc.UnaryServerInterceptor {
	formatter := grpcerrors.NewFormatter(grpcerrors.Config{
		Domain:  cfg.ErrorDomain,
		Service: cfg.ServiceName,
	})
	return grpcerrors.UnaryServerInterceptor(formatter)
}
