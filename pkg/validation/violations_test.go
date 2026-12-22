package validation

import (
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestBuildViolations(t *testing.T) {
	type payload struct {
		Name  string `validate:"required"`
		Email string `validate:"required,email"`
		Age   int    `validate:"min=18"`
	}

	err := validator.New().Struct(payload{Name: "", Email: "invalid", Age: 15})
	require.Error(t, err)

	verr, ok := err.(validator.ValidationErrors)
	require.True(t, ok)

	violations := BuildViolations(verr)

	require.Len(t, violations, 3)
	fields := map[string]bool{}
	for _, violation := range violations {
		fields[violation.Field] = true
		require.NotEmpty(t, violation.Description)
	}
	require.True(t, fields["Name"])
	require.True(t, fields["Email"])
	require.True(t, fields["Age"])
}

func TestBuildViolationsEmpty(t *testing.T) {
	require.Empty(t, BuildViolations(nil))
}
