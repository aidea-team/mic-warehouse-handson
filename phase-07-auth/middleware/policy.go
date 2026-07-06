package middleware

// The authorization policy of the Warehouse BC.
//
// Authentication (auth.go) answered "who are you?". This file answers the
// next question: "may YOU do THIS?". In Phase 08 this decision moves to a
// policy engine (OPA/Rego); here it is a plain function on purpose, so the
// concept stays visible: identity in, verdict out.
//
// Note the family resemblance with the auth allowlist: the bouncer checked
// which APPLICATION asked for the token; the policy checks what THIS
// identity may do. Same shape (a list and a default), one level up.

// Actions the Warehouse BC knows about.
const (
	ActionArticleRead   = "article:read"
	ActionArticleCreate = "article:create"
)

// articleCreators lists the principals allowed to create articles:
// users are identified by their email, M2M services by their service id.
var articleCreators = map[string]bool{
	"alice@example.com": true, // Alice Demo, the warehouse manager
	"svc-orders":        true, // the orders service (M2M)
}

// Can is the authorization decision: may this caller perform this action?
//
// TODO Phase 07 Part 2 — the rules:
//   - no identity, no decision: a nil AuthContext is always denied;
//   - ActionArticleRead: every authenticated caller may read;
//   - ActionArticleCreate: only principals on articleCreators may create.
//     The principal is ac.Email for users, ac.ServiceID for M2M callers
//     (ac.Kind tells you which one you have);
//   - any other action: denied. Deny by default is the only safe default
//     for an authorization policy.
func Can(ac *AuthContext, action string) bool {
	return false // deny everything until you build it
}
