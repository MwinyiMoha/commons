package grpcserver

import (
	"context"
	"testing"

	apperrors "github.com/mwinyimoha/commons/pkg/errors"
	"github.com/stretchr/testify/require"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestRichErrorUnaryInterceptorFormatsApplicationErrors(t *testing.T) {
	interceptor := RichErrorUnaryInterceptor(Config{ErrorDomain: "app", ServiceName: "reviews-service"})

	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/reviews.v1.Service/Get"}, func(ctx context.Context, req any) (any, error) {
		return nil, apperrors.NewErrorf(apperrors.NotFound, "review not found")
	})

	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.NotFound, st.Code())

	var info *errdetails.ErrorInfo
	for _, detail := range st.Details() {
		if typed, ok := detail.(*errdetails.ErrorInfo); ok {
			info = typed
		}
	}
	require.NotNil(t, info)
	require.Equal(t, "NOT_FOUND", info.GetReason())
	require.Equal(t, "app", info.GetDomain())
	require.Equal(t, "reviews-service", info.GetMetadata()["service"])
}

func TestNewBuildsServer(t *testing.T) {
	server := New(Config{ServiceName: "reviews-service"})
	require.NotNil(t, server)
	server.Stop()
}
