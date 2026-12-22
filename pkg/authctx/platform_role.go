package authctx

import (
	"context"
	"strings"

	"github.com/mwinyimoha/commons/pkg/errors"
)

// PlatformRole is a user's global role in the platform.
type PlatformRole string

const (
	PlatformRoleUser       PlatformRole = "user"
	PlatformRoleSuperadmin PlatformRole = "superadmin"
)

func (role PlatformRole) isValid() bool {
	switch role {
	case PlatformRoleUser, PlatformRoleSuperadmin:
		return true
	default:
		return false
	}
}

// RequirePlatformRole enforces global platform-role authorization. It assumes
// authentication has already populated trusted auth metadata. It must not be
// used to authorize access within a workspace.
func RequirePlatformRole(ctx context.Context, allowedRoles ...PlatformRole) (context.Context, error) {
	authCtx := Get(ctx)
	if authCtx == nil {
		return nil, errors.NewErrorf(errors.Unauthenticated, "authentication required")
	}

	role := PlatformRole(strings.TrimSpace(string(authCtx.PlatformRole)))
	if role == "" {
		return nil, errors.NewErrorf(errors.Unauthorized, "platform role is required")
	}
	if !role.isValid() {
		return nil, errors.NewErrorf(errors.Unauthorized, "platform role is not authorized")
	}

	for _, allowed := range allowedRoles {
		if role == PlatformRole(strings.TrimSpace(string(allowed))) {
			return ctx, nil
		}
	}
	return nil, errors.NewErrorf(errors.Unauthorized, "platform role is not authorized")
}
