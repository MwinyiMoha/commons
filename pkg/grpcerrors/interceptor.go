package grpcerrors

import (
	"context"

	"google.golang.org/grpc"
)

// UnaryServerInterceptor converts returned custom application errors into
// gRPC rich status errors. It preserves existing gRPC status errors and
// sanitizes raw non-application errors to Internal.
func UnaryServerInterceptor(formatter *Formatter) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		resp, err := handler(ctx, req)
		if err != nil {
			return nil, formatter.ToError(err)
		}
		return resp, nil
	}
}
