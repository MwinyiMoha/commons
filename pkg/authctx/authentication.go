package authctx

import (
	"context"
	"strings"

	"github.com/mwinyimoha/commons/pkg/errors"
)

// RequireAuthenticated accepts a trusted user or API key identity according to
// its declared authentication type. Missing and unknown types are rejected.
// Endpoints restricted to one type must use the corresponding specific helper.
func RequireAuthenticated(ctx context.Context) (context.Context, error) {
	authCtx := Get(ctx)
	if authCtx == nil {
		return nil, errors.NewErrorf(errors.Unauthenticated, "authentication required")
	}
	switch authCtx.AuthType {
	case AuthTypeUser:
		return RequireUserAuthenticated(ctx)
	case AuthTypeAPIKey:
		return RequireAPIKeyAuthenticated(ctx)
	default:
		return nil, errors.NewErrorf(errors.Unauthenticated, "supported authentication type is required")
	}
}

// RequireUserAuthenticated requires a trusted user identity. UserID, WorkspaceID,
// and roles may be absent during onboarding. Services enforce authorization and
// workspace membership separately.
func RequireUserAuthenticated(ctx context.Context) (context.Context, error) {
	authCtx := Get(ctx)
	if authCtx == nil {
		return nil, errors.NewErrorf(errors.Unauthenticated, "authentication required")
	}
	if authCtx.AuthType != AuthTypeUser {
		return nil, errors.NewErrorf(errors.Unauthenticated, "user authentication required")
	}
	if strings.TrimSpace(authCtx.AuthID) == "" {
		return nil, errors.NewErrorf(errors.Unauthenticated, "authenticated identity is required")
	}
	if strings.TrimSpace(authCtx.Email) == "" {
		return nil, errors.NewErrorf(errors.Unauthenticated, "user email is required")
	}
	if strings.TrimSpace(authCtx.Name) == "" {
		return nil, errors.NewErrorf(errors.Unauthenticated, "user name is required")
	}
	return ctx, nil
}

// RequireAPIKeyAuthenticated requires a trusted API key identity and its workspace.
// Services enforce permissions and resource access separately.
func RequireAPIKeyAuthenticated(ctx context.Context) (context.Context, error) {
	authCtx := Get(ctx)
	if authCtx == nil {
		return nil, errors.NewErrorf(errors.Unauthenticated, "authentication required")
	}
	if authCtx.AuthType != AuthTypeAPIKey {
		return nil, errors.NewErrorf(errors.Unauthenticated, "API key authentication required")
	}
	if strings.TrimSpace(authCtx.APIKeyID) == "" {
		return nil, errors.NewErrorf(errors.Unauthenticated, "API key ID is required")
	}
	if strings.TrimSpace(authCtx.WorkspaceID) == "" {
		return nil, errors.NewErrorf(errors.Unauthenticated, "workspace ID is required")
	}
	return ctx, nil
}
