package authctx

import (
	"context"
	"testing"

	apperrors "github.com/mwinyimoha/commons/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestAuthenticationGuards(t *testing.T) {
	tests := []struct {
		name             string
		identity         *Context
		userOK, apiKeyOK bool
	}{
		{name: "missing context"},
		{name: "empty context", identity: &Context{}},
		{name: "missing type with complete identities", identity: &Context{AuthID: "auth0|user", Name: "Ada", Email: "ada@example.com", APIKeyID: "key-123", WorkspaceID: "workspace-123"}},
		{name: "unknown type", identity: &Context{AuthType: "unknown", AuthID: "auth0|user", Name: "Ada", Email: "ada@example.com", APIKeyID: "key-123", WorkspaceID: "workspace-123"}},
		{name: "user onboarding", identity: &Context{AuthType: AuthTypeUser, AuthID: "auth0|user", Name: "Ada", Email: "ada@example.com"}, userOK: true},
		{name: "user missing auth ID", identity: &Context{AuthType: AuthTypeUser, Name: "Ada", Email: "ada@example.com"}},
		{name: "user blank auth ID", identity: &Context{AuthType: AuthTypeUser, AuthID: " \t", Name: "Ada", Email: "ada@example.com"}},
		{name: "user missing name", identity: &Context{AuthType: AuthTypeUser, AuthID: "auth0|user", Email: "ada@example.com"}},
		{name: "user blank name", identity: &Context{AuthType: AuthTypeUser, AuthID: "auth0|user", Name: " \t", Email: "ada@example.com"}},
		{name: "user missing email", identity: &Context{AuthType: AuthTypeUser, AuthID: "auth0|user", Name: "Ada"}},
		{name: "user blank email", identity: &Context{AuthType: AuthTypeUser, AuthID: "auth0|user", Name: "Ada", Email: " \t"}},
		{name: "API key without user claims", identity: &Context{AuthType: AuthTypeAPIKey, APIKeyID: "key-123", WorkspaceID: "workspace-123"}, apiKeyOK: true},
		{name: "API key missing ID", identity: &Context{AuthType: AuthTypeAPIKey, WorkspaceID: "workspace-123"}},
		{name: "API key blank ID", identity: &Context{AuthType: AuthTypeAPIKey, APIKeyID: " \t", WorkspaceID: "workspace-123"}},
		{name: "API key missing workspace", identity: &Context{AuthType: AuthTypeAPIKey, APIKeyID: "key-123"}},
		{name: "API key blank workspace", identity: &Context{AuthType: AuthTypeAPIKey, APIKeyID: "key-123", WorkspaceID: " \t"}},
		{name: "invalid user cannot fall back to API key", identity: &Context{AuthType: AuthTypeUser, APIKeyID: "key-123", WorkspaceID: "workspace-123"}},
		{name: "invalid API key cannot fall back to user", identity: &Context{AuthType: AuthTypeAPIKey, AuthID: "auth0|user", Name: "Ada", Email: "ada@example.com"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.identity != nil {
				ctx = WithContext(ctx, tt.identity)
			}
			for _, guard := range []struct {
				name    string
				check   func(context.Context) (context.Context, error)
				allowed bool
			}{
				{"either", RequireAuthenticated, tt.userOK || tt.apiKeyOK},
				{"user", RequireUserAuthenticated, tt.userOK},
				{"API key", RequireAPIKeyAuthenticated, tt.apiKeyOK},
			} {
				t.Run(guard.name, func(t *testing.T) {
					got, err := guard.check(ctx)
					if guard.allowed {
						require.NoError(t, err)
						require.Equal(t, ctx, got)
					} else {
						require.Nil(t, got)
						var appErr *apperrors.Error
						require.ErrorAs(t, err, &appErr)
						require.Equal(t, apperrors.Unauthenticated, appErr.Code())
					}
				})
			}
		})
	}
}
