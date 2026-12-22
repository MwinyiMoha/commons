package authctx

import (
	"context"
)

type contextKey struct{}

// AuthType identifies the authentication mechanism verified by the gateway.
type AuthType string

const (
	AuthTypeUser   AuthType = "user"
	AuthTypeAPIKey AuthType = "apikey"
)

// Context is trusted identity metadata injected into headers by Envoy.
type Context struct {
	AuthType AuthType
	APIKeyID string
	// AuthID is the external identity provider subject (for example, Auth0 sub).
	AuthID string
	// UserID is the platform-owned user ID and may be empty during onboarding.
	UserID        string
	Name          string
	Email         string
	PlatformRole  PlatformRole
	WorkspaceID   string
	WorkspaceRole WorkspaceRole
}

func (c *Context) IsSuperAdmin() bool {
	return c.PlatformRole == PlatformRoleSuperadmin
}

func (c *Context) IsWorkspaceOwner() bool {
	return c.WorkspaceRole == WorkspaceRoleOwner
}

func (c *Context) IsWorkspaceAdmin() bool {
	return c.WorkspaceRole == WorkspaceRoleAdmin
}

// WithContext stores trusted auth metadata in context.
func WithContext(ctx context.Context, authCtx *Context) context.Context {
	return context.WithValue(ctx, contextKey{}, authCtx)
}

// FromContext returns trusted auth metadata from context.
func FromContext(ctx context.Context) (*Context, bool) {
	v, ok := ctx.Value(contextKey{}).(*Context)
	return v, ok && v != nil
}

// Get returns trusted auth metadata or nil when missing.
func Get(ctx context.Context) *Context {
	authCtx, ok := FromContext(ctx)
	if !ok {
		return nil
	}
	return authCtx
}
