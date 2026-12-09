package request

import (
	"context"

	"boilerplate/internal/platform/token"
)

type sessionKey struct{}

func WithAuthSession(ctx context.Context, session token.Session) context.Context {
	return context.WithValue(ctx, sessionKey{}, session)
}

func AuthSession(ctx context.Context) (token.Session, bool) {
	session, ok := ctx.Value(sessionKey{}).(token.Session)

	return session, ok
}

func AuthUserID(ctx context.Context) (int64, bool) {
	session, ok := AuthSession(ctx)

	return session.UserID, ok
}
