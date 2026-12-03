package tenancy

import "context"

type Principal struct {
	TenantID string
	Role     string
	Subject  string
	Kind     string
	Name     string
	// Retired is set for a retired tenant: readable, refusing changes.
	Retired bool
}
type principalKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}
