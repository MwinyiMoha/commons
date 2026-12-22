package validation

import (
	"github.com/go-playground/validator/v10"
	"github.com/mwinyimoha/commons/pkg/errors"
)

// BuildViolations converts validator.ValidationErrors into commons field
// violations suitable for errors.NewValidationError and grpcerrors BadRequest
// detail formatting.
func BuildViolations(verr validator.ValidationErrors) []*errors.FieldViolation {
	violations := make([]*errors.FieldViolation, len(verr))
	for i, fe := range verr {
		violations[i] = &errors.FieldViolation{
			Field:       fe.StructField(),
			Description: fe.Error(),
		}
	}
	return violations
}
