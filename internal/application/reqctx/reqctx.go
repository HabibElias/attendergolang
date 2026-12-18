// Package reqctx reads request metadata that HTTP middleware stores on the
// request context (Fiber locals are exposed through context.Value).
package reqctx

import (
	"context"

	"github.com/google/uuid"
)

// Keys are plain strings so Fiber's c.Locals values resolve via ctx.Value.
const (
	KeyUserID     = "user_id"
	KeySessionID  = "session_id"
	KeyClientIP   = "client_ip"
	KeyUserAgent  = "user_agent"
	KeyActorEmail = "actor_email"
	KeyRole       = "role"
)

// Meta is the client and actor information attached to one request.
type Meta struct {
	UserID     uuid.UUID
	SessionID  uuid.UUID
	IP         string
	UserAgent  string
	ActorEmail string
	Role       string
}

func str(ctx context.Context, key string) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(key).(string)
	return v
}

func id(ctx context.Context, key string) uuid.UUID {
	if ctx == nil {
		return uuid.Nil
	}
	v, _ := ctx.Value(key).(uuid.UUID)
	return v
}

// From extracts all known request metadata.
func From(ctx context.Context) Meta {
	return Meta{
		UserID:     id(ctx, KeyUserID),
		SessionID:  id(ctx, KeySessionID),
		IP:         str(ctx, KeyClientIP),
		UserAgent:  str(ctx, KeyUserAgent),
		ActorEmail: str(ctx, KeyActorEmail),
		Role:       str(ctx, KeyRole),
	}
}

type overrideKey struct{}

// WithMeta returns a context carrying explicit metadata (used by tests/tools).
func WithMeta(ctx context.Context, m Meta) context.Context {
	return context.WithValue(ctx, overrideKey{}, m)
}

// Resolve prefers explicit metadata from WithMeta, then request locals.
func Resolve(ctx context.Context) Meta {
	if ctx != nil {
		if m, ok := ctx.Value(overrideKey{}).(Meta); ok {
			return m
		}
	}
	return From(ctx)
}
