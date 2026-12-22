package grpcerrors

import (
	apperrors "github.com/mwinyimoha/commons/pkg/errors"
	"google.golang.org/grpc/codes"
)

// Code maps custom application error codes to canonical gRPC codes.
func Code(code apperrors.ErrorCode) codes.Code {
	switch code {
	case apperrors.NotFound, apperrors.Gone:
		return codes.NotFound
	case apperrors.InvalidArgument, apperrors.BadRequest, apperrors.UnprocessableEntity:
		return codes.InvalidArgument
	case apperrors.Internal, apperrors.FailedDependency:
		return codes.Internal
	case apperrors.Unauthenticated:
		return codes.Unauthenticated
	case apperrors.Unauthorized:
		return codes.PermissionDenied
	case apperrors.Conflict, apperrors.PreconditionFailed:
		return codes.Aborted
	case apperrors.QuotaExceeded:
		return codes.ResourceExhausted
	case apperrors.NotImplemented, apperrors.UnsupportedMediaType:
		return codes.Unimplemented
	case apperrors.ServiceUnavailable:
		return codes.Unavailable
	case apperrors.DeadlineExceeded, apperrors.TooEarly:
		return codes.DeadlineExceeded
	case apperrors.PayloadTooLarge:
		return codes.OutOfRange
	default:
		return codes.Unknown
	}
}

// Reason maps custom application error codes to stable, machine-readable
// ErrorInfo.reason values.
func Reason(code apperrors.ErrorCode) string {
	switch code {
	case apperrors.NotFound:
		return "NOT_FOUND"
	case apperrors.InvalidArgument:
		return "INVALID_ARGUMENT"
	case apperrors.Internal:
		return "INTERNAL"
	case apperrors.Unauthenticated:
		return "UNAUTHENTICATED"
	case apperrors.Unauthorized:
		return "UNAUTHORIZED"
	case apperrors.Conflict:
		return "CONFLICT"
	case apperrors.QuotaExceeded:
		return "QUOTA_EXCEEDED"
	case apperrors.BadRequest:
		return "BAD_REQUEST"
	case apperrors.NotImplemented:
		return "NOT_IMPLEMENTED"
	case apperrors.ServiceUnavailable:
		return "SERVICE_UNAVAILABLE"
	case apperrors.DeadlineExceeded:
		return "DEADLINE_EXCEEDED"
	case apperrors.PreconditionFailed:
		return "PRECONDITION_FAILED"
	case apperrors.TooEarly:
		return "TOO_EARLY"
	case apperrors.FailedDependency:
		return "FAILED_DEPENDENCY"
	case apperrors.Gone:
		return "GONE"
	case apperrors.UnprocessableEntity:
		return "UNPROCESSABLE_ENTITY"
	case apperrors.PayloadTooLarge:
		return "PAYLOAD_TOO_LARGE"
	case apperrors.UnsupportedMediaType:
		return "UNSUPPORTED_MEDIA_TYPE"
	default:
		return "UNKNOWN"
	}
}
