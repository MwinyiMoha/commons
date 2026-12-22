package authctx

import (
	"context"
	"testing"

	apperrors "github.com/mwinyimoha/commons/pkg/errors"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestUnaryServerInterceptorExtractsGatewayMetadata(t *testing.T) {
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(
		"x-auth-type", " user ",
		"x-auth-id", " auth0|abc ",
		"x-user-id", " user-123 ",
		"x-platform-role", " superadmin ",
		"x-user-name", "Moha",
		"x-user-email", "moha@example.com",
		"x-workspace-id", " workspace-123 ",
		"x-workspace-role", " owner ",
	))

	interceptor := UnaryServerInterceptor()
	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/svc/Method"}, func(ctx context.Context, req any) (any, error) {
		auth, ok := FromContext(ctx)
		require.True(t, ok)
		require.Equal(t, AuthTypeUser, auth.AuthType)
		require.Empty(t, auth.APIKeyID)
		require.Equal(t, "auth0|abc", auth.AuthID)
		require.Equal(t, "user-123", auth.UserID)
		require.Equal(t, PlatformRoleSuperadmin, auth.PlatformRole)
		require.Equal(t, "Moha", auth.Name)
		require.Equal(t, "moha@example.com", auth.Email)
		require.Equal(t, "workspace-123", auth.WorkspaceID)
		require.Equal(t, WorkspaceRoleOwner, auth.WorkspaceRole)

		return "ok", nil
	})

	require.NoError(t, err)
}

func TestUnaryServerInterceptorExtractsAPIKeyIdentity(t *testing.T) {
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(
		"x-auth-type", " apikey ",
		"x-apikey-id", " apikey-123 ",
		"x-workspace-id", " workspace-123 ",
	))

	_, err := UnaryServerInterceptor()(ctx, nil, &grpc.UnaryServerInfo{}, func(ctx context.Context, req any) (any, error) {
		auth, ok := FromContext(ctx)
		require.True(t, ok)
		require.Equal(t, AuthTypeAPIKey, auth.AuthType)
		require.Equal(t, "apikey-123", auth.APIKeyID)
		require.Equal(t, "workspace-123", auth.WorkspaceID)
		require.Empty(t, auth.AuthID)
		return nil, nil
	})
	require.NoError(t, err)
}

func TestRequireAuthenticated(t *testing.T) {
	t.Run("missing auth context", func(t *testing.T) {
		_, err := RequireAuthenticated(context.Background())
		requireAuthError(t, err, apperrors.Unauthenticated, "authentication required")
	})

	t.Run("workspace user", func(t *testing.T) {
		ctx := WithContext(context.Background(), &Context{
			AuthType:      AuthTypeUser,
			AuthID:        "auth0|founder",
			UserID:        "user-123",
			Email:         "founder@example.com",
			Name:          "Founder Name",
			PlatformRole:  PlatformRoleUser,
			WorkspaceID:   "workspace-123",
			WorkspaceRole: WorkspaceRoleOwner,
		})

		got, err := RequireAuthenticated(ctx)
		require.NoError(t, err)
		require.Equal(t, ctx, got)
	})

	t.Run("superadmin without workspace", func(t *testing.T) {
		ctx := WithContext(context.Background(), &Context{
			AuthType:     AuthTypeUser,
			AuthID:       "auth0|staff",
			UserID:       "staff-123",
			Email:        "staff@example.com",
			Name:         "Staff Name",
			PlatformRole: PlatformRoleSuperadmin,
		})

		got, err := RequireAuthenticated(ctx)
		require.NoError(t, err)
		require.Equal(t, ctx, got)
	})
}

func TestRequireAuthenticatedRequiresIdentityFields(t *testing.T) {
	tests := []struct {
		name    string
		authCtx *Context
		want    string
	}{
		{
			name:    "missing auth id",
			authCtx: &Context{AuthType: AuthTypeUser, Email: "founder@example.com", Name: "Founder Name"},
			want:    "authenticated identity is required",
		},
		{
			name:    "missing email",
			authCtx: &Context{AuthType: AuthTypeUser, AuthID: "auth0|founder", Name: "Founder Name"},
			want:    "user email is required",
		},
		{
			name:    "missing name",
			authCtx: &Context{AuthType: AuthTypeUser, AuthID: "auth0|founder", Email: "founder@example.com"},
			want:    "user name is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := RequireAuthenticated(WithContext(context.Background(), tt.authCtx))
			require.Error(t, err)
			require.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestRequireAuthenticatedAllowsOnboardingWithoutPlatformOrWorkspaceContext(t *testing.T) {
	ctx := WithContext(context.Background(), &Context{
		AuthType: AuthTypeUser,
		AuthID:   "auth0|new-user",
		Email:    "new-user@example.com",
		Name:     "New User",
	})

	got, err := RequireAuthenticated(ctx)

	require.NoError(t, err)
	require.Equal(t, ctx, got)
}

func TestContextRoleHelpers(t *testing.T) {
	tests := []struct {
		name         string
		authCtx      *Context
		isSuperadmin bool
		isOwner      bool
		isAdmin      bool
	}{
		{
			name:         "superadmin",
			authCtx:      &Context{PlatformRole: PlatformRoleSuperadmin},
			isSuperadmin: true,
		},
		{
			name:    "workspace owner",
			authCtx: &Context{WorkspaceRole: WorkspaceRoleOwner},
			isOwner: true,
		},
		{
			name:    "workspace admin",
			authCtx: &Context{WorkspaceRole: WorkspaceRoleAdmin},
			isAdmin: true,
		},
		{
			name:    "workspace member",
			authCtx: &Context{WorkspaceRole: WorkspaceRoleMember},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.isSuperadmin, tt.authCtx.IsSuperAdmin())
			require.Equal(t, tt.isOwner, tt.authCtx.IsWorkspaceOwner())
			require.Equal(t, tt.isAdmin, tt.authCtx.IsWorkspaceAdmin())
		})
	}
}

func TestRequirePlatformRole(t *testing.T) {
	ctx := WithContext(context.Background(), &Context{
		UserID:       "user-123",
		Email:        "founder@example.com",
		Name:         "Founder Name",
		PlatformRole: PlatformRoleUser,
	})

	got, err := RequirePlatformRole(ctx, PlatformRoleSuperadmin, PlatformRoleUser)
	require.NoError(t, err)
	require.Equal(t, ctx, got)
}

func TestRequirePlatformRoleRejectsMissingOrUnauthorizedRole(t *testing.T) {
	_, err := RequirePlatformRole(WithContext(context.Background(), &Context{
		UserID: "user-123",
		Email:  "founder@example.com",
		Name:   "Founder Name",
	}), PlatformRoleUser)
	require.Error(t, err)
	require.Contains(t, err.Error(), "platform role is required")

	_, err = RequirePlatformRole(WithContext(context.Background(), &Context{
		UserID:       "user-123",
		Email:        "founder@example.com",
		Name:         "Founder Name",
		PlatformRole: PlatformRole("owner"),
	}), PlatformRole("owner"))
	require.Error(t, err)
	require.Contains(t, err.Error(), "platform role is not authorized")
}

func TestRequireWorkspaceRole(t *testing.T) {
	ctx := WithContext(context.Background(), &Context{
		UserID:        "user-123",
		WorkspaceID:   "workspace-123",
		WorkspaceRole: WorkspaceRoleAdmin,
	})

	got, err := RequireWorkspaceRole(ctx, WorkspaceRoleOwner, WorkspaceRoleAdmin)
	require.NoError(t, err)
	require.Equal(t, ctx, got)
}

func TestRequireWorkspaceRoleRejectsMissingInvalidOrUnauthorizedRole(t *testing.T) {
	tests := []struct {
		name         string
		ctx          context.Context
		allowedRoles []WorkspaceRole
		code         apperrors.ErrorCode
		want         string
	}{
		{
			name:         "missing auth context",
			ctx:          context.Background(),
			allowedRoles: []WorkspaceRole{WorkspaceRoleMember},
			code:         apperrors.Unauthenticated,
			want:         "authentication required",
		},
		{
			name:         "missing workspace role",
			ctx:          WithContext(context.Background(), &Context{WorkspaceID: "workspace-123"}),
			allowedRoles: []WorkspaceRole{WorkspaceRoleMember},
			code:         apperrors.Unauthorized,
			want:         "workspace role is required",
		},
		{
			name: "invalid workspace role",
			ctx: WithContext(context.Background(), &Context{
				WorkspaceID:   "workspace-123",
				WorkspaceRole: WorkspaceRole("viewer"),
			}),
			allowedRoles: []WorkspaceRole{WorkspaceRole("viewer")},
			code:         apperrors.Unauthorized,
			want:         "workspace role is not authorized",
		},
		{
			name: "disallowed workspace role",
			ctx: WithContext(context.Background(), &Context{
				WorkspaceID:   "workspace-123",
				WorkspaceRole: WorkspaceRoleMember,
			}),
			allowedRoles: []WorkspaceRole{WorkspaceRoleOwner, WorkspaceRoleAdmin},
			code:         apperrors.Unauthorized,
			want:         "workspace role is not authorized",
		},
		{
			name: "no allowed workspace roles",
			ctx: WithContext(context.Background(), &Context{
				WorkspaceID:   "workspace-123",
				WorkspaceRole: WorkspaceRoleMember,
			}),
			code: apperrors.Unauthorized,
			want: "workspace role is not authorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := RequireWorkspaceRole(tt.ctx, tt.allowedRoles...)
			requireAuthError(t, err, tt.code, tt.want)
		})
	}
}

func requireAuthError(t *testing.T, err error, code apperrors.ErrorCode, message string) {
	t.Helper()

	require.Error(t, err)
	appErr, ok := err.(*apperrors.Error)
	require.True(t, ok)
	require.Equal(t, code, appErr.Code())
	require.Equal(t, message, appErr.Message)
}
