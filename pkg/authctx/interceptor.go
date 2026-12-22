package authctx

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// UnaryServerInterceptor extracts identity headers mapped to incoming gRPC metadata
// by Envoy and stores them in context. Token validation belongs at gateway scope;
// services consume these trusted headers.
func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return handler(ctx, req)
		}

		authCtx := &Context{
			AuthType:      AuthType(getFirst(md, "x-auth-type")),
			APIKeyID:      getFirst(md, "x-apikey-id"),
			AuthID:        getFirst(md, "x-auth-id"),
			UserID:        getFirst(md, "x-user-id"),
			Name:          getFirst(md, "x-user-name"),
			Email:         getFirst(md, "x-user-email"),
			PlatformRole:  PlatformRole(getFirst(md, "x-platform-role")),
			WorkspaceID:   getFirst(md, "x-workspace-id"),
			WorkspaceRole: WorkspaceRole(getFirst(md, "x-workspace-role")),
		}

		return handler(WithContext(ctx, authCtx), req)
	}
}

func getFirst(md metadata.MD, key string) string {
	vals := md[strings.ToLower(key)]
	if len(vals) == 0 {
		return ""
	}
	return strings.TrimSpace(vals[0])
}
