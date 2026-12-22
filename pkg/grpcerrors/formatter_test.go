package grpcerrors

import (
	"context"
	"errors"
	"testing"

	apperrors "github.com/mwinyimoha/commons/pkg/errors"
	"github.com/stretchr/testify/require"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestFormatterToStatusValidationErrorIncludesAIP193Details(t *testing.T) {
	formatter := NewFormatter(Config{Domain: "app", Service: "survey-service"})
	err := apperrors.NewValidationError([]*apperrors.FieldViolation{
		{Field: "name", Description: "name is required"},
	}, "invalid survey")

	st := formatter.ToStatus(err)

	require.Equal(t, codes.InvalidArgument, st.Code())
	require.Equal(t, "invalid survey", st.Message())

	var info *errdetails.ErrorInfo
	var badRequest *errdetails.BadRequest
	for _, detail := range st.Details() {
		switch typed := detail.(type) {
		case *errdetails.ErrorInfo:
			info = typed
		case *errdetails.BadRequest:
			badRequest = typed
		}
	}

	require.NotNil(t, info)
	require.Equal(t, "INVALID_ARGUMENT", info.GetReason())
	require.Equal(t, "app", info.GetDomain())
	require.Equal(t, "survey-service", info.GetMetadata()["service"])
	require.Equal(t, "3", info.GetMetadata()["custom_code"])

	require.NotNil(t, badRequest)
	require.Len(t, badRequest.GetFieldViolations(), 1)
	require.Equal(t, "name", badRequest.GetFieldViolations()[0].GetField())
	require.Equal(t, "name is required", badRequest.GetFieldViolations()[0].GetDescription())
}

func TestFormatterToStatusUsesStableReasonAndDoesNotLeakOriginalError(t *testing.T) {
	formatter := NewFormatter(Config{Domain: "app", Service: "auth-service"})
	err := apperrors.WrapError(errors.New("sql: connection refused with secret DSN"), apperrors.Internal, "could not create user")

	st := formatter.ToStatus(err)

	require.Equal(t, codes.Internal, st.Code())
	require.Equal(t, "could not create user", st.Message())
	require.NotContains(t, st.Message(), "secret DSN")

	var info *errdetails.ErrorInfo
	for _, detail := range st.Details() {
		if typed, ok := detail.(*errdetails.ErrorInfo); ok {
			info = typed
		}
	}

	require.NotNil(t, info)
	require.Equal(t, "INTERNAL", info.GetReason())
	require.NotContains(t, info.String(), "secret DSN")
}

func TestFormatterToStatusPreservesExistingGRPCStatus(t *testing.T) {
	formatter := NewFormatter(Config{})
	err := status.Error(codes.PermissionDenied, "already formatted")

	st := formatter.ToStatus(err)

	require.Equal(t, codes.PermissionDenied, st.Code())
	require.Equal(t, "already formatted", st.Message())
}

func TestFormatterToStatusMapsUnknownNonAppErrorsToInternal(t *testing.T) {
	formatter := NewFormatter(Config{})

	st := formatter.ToStatus(errors.New("raw db failure"))

	require.Equal(t, codes.Internal, st.Code())
	require.Equal(t, "internal error", st.Message())
	require.Empty(t, st.Details())
}

func TestUnaryServerInterceptorFormatsApplicationErrors(t *testing.T) {
	formatter := NewFormatter(Config{Domain: "app", Service: "reviews-service"})
	interceptor := UnaryServerInterceptor(formatter)

	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/reviews.v1.Service/Get"}, func(ctx context.Context, req any) (any, error) {
		return nil, apperrors.NewErrorf(apperrors.NotFound, "review not found")
	})

	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.NotFound, st.Code())
	require.Equal(t, "review not found", st.Message())

	var info *errdetails.ErrorInfo
	for _, detail := range st.Details() {
		if typed, ok := detail.(*errdetails.ErrorInfo); ok {
			info = typed
		}
	}
	require.NotNil(t, info)
	require.Equal(t, "NOT_FOUND", info.GetReason())
}
