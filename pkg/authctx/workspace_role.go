package authctx

import (
	"context"
	"strings"

	"github.com/mwinyimoha/commons/pkg/errors"
)

// Workspace role is the role associated with a workspace membership
type WorkspaceRole string

const (
	WorkspaceRoleOwner  WorkspaceRole = "owner"
	WorkspaceRoleAdmin  WorkspaceRole = "admin"
	WorkspaceRoleMember WorkspaceRole = "member"
)

func (role WorkspaceRole) isValid() bool {
	switch role {
	case WorkspaceRoleOwner, WorkspaceRoleAdmin, WorkspaceRoleMember:
		return true
	default:
		return false
	}
}

// RequireWorkspaceRole enforces workspace-scoped role authorization. It assumes
// authentication has already populated trusted auth metadata. It must not be
// used to authorize platform-level access.
func RequireWorkspaceRole(ctx context.Context, allowedRoles ...WorkspaceRole) (context.Context, error) {
	authCtx := Get(ctx)
	if authCtx == nil {
		return nil, errors.NewErrorf(errors.Unauthenticated, "authentication required")
	}

	role := WorkspaceRole(strings.TrimSpace(string(authCtx.WorkspaceRole)))
	if role == "" {
		return nil, errors.NewErrorf(errors.Unauthorized, "workspace role is required")
	}
	if !role.isValid() {
		return nil, errors.NewErrorf(errors.Unauthorized, "workspace role is not authorized")
	}

	for _, allowed := range allowedRoles {
		if role == WorkspaceRole(strings.TrimSpace(string(allowed))) {
			return ctx, nil
		}
	}
	return nil, errors.NewErrorf(errors.Unauthorized, "workspace role is not authorized")
}
