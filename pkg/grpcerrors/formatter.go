package grpcerrors

import (
	stderrors "errors"
	"fmt"

	apperrors "github.com/mwinyimoha/commons/pkg/errors"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/protoadapt"
)

const defaultDomain = "app"

// Config controls conversion of custom application errors into AIP-193 rich
// gRPC status errors.
type Config struct {
	// Domain is used in google.rpc.ErrorInfo. Defaults to "app".
	Domain string
	// Service is emitted as ErrorInfo metadata when set.
	Service string
}

// Formatter converts application errors into gRPC status errors with rich
// google.rpc details.
type Formatter struct {
	domain  string
	service string
}

func NewFormatter(cfg Config) *Formatter {
	domain := cfg.Domain
	if domain == "" {
		domain = defaultDomain
	}

	return &Formatter{domain: domain, service: cfg.Service}
}

// ToError returns err as a gRPC status error. Existing status errors are
// preserved. Unknown raw errors are intentionally sanitized.
func (f *Formatter) ToError(err error) error {
	if err == nil {
		return nil
	}
	return f.ToStatus(err).Err()
}

// ToStatus returns the gRPC status representation for err.
func (f *Formatter) ToStatus(err error) *status.Status {
	if err == nil {
		return status.New(codes.OK, "")
	}

	if st, ok := status.FromError(err); ok {
		return st
	}

	var appErr *apperrors.Error
	if !stderrors.As(err, &appErr) {
		return status.New(codes.Internal, "internal error")
	}

	message := appErr.Message
	if message == "" {
		message = "error"
	}

	st := status.New(Code(appErr.Code()), message)
	details := f.detailsFor(appErr)
	if len(details) == 0 {
		return st
	}

	detailed, detailErr := st.WithDetails(details...)
	if detailErr != nil {
		return st
	}
	return detailed
}

func (f *Formatter) detailsFor(appErr *apperrors.Error) []protoadapt.MessageV1 {
	details := []protoadapt.MessageV1{f.errorInfo(appErr)}

	if len(appErr.FieldViolations) > 0 {
		details = append(details, badRequest(appErr.FieldViolations))
	}

	return details
}

func (f *Formatter) errorInfo(appErr *apperrors.Error) *errdetails.ErrorInfo {
	metadata := map[string]string{
		"custom_code": fmt.Sprintf("%d", appErr.Code()),
	}
	if f.service != "" {
		metadata["service"] = f.service
	}

	return &errdetails.ErrorInfo{
		Reason:   Reason(appErr.Code()),
		Domain:   f.domain,
		Metadata: metadata,
	}
}

func badRequest(violations []*apperrors.FieldViolation) *errdetails.BadRequest {
	fieldViolations := make([]*errdetails.BadRequest_FieldViolation, 0, len(violations))
	for _, violation := range violations {
		if violation == nil {
			continue
		}
		fieldViolations = append(fieldViolations, &errdetails.BadRequest_FieldViolation{
			Field:       violation.Field,
			Description: violation.Description,
		})
	}
	return &errdetails.BadRequest{FieldViolations: fieldViolations}
}
