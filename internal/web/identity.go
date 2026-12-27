package web

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	auth "github.com/datasektionen/GO-auth-yourself"
)

type emailIdentityContextKey struct{}

func emailIdentityUser(email string) auth.User {
	email = strings.ToLower(strings.TrimSpace(email))
	return auth.User{Username: "email:" + email, Name: email, Email: email}
}

func contextWithEmailIdentity(ctx context.Context, email string) context.Context {
	ctx = auth.ContextWithUser(ctx, emailIdentityUser(email))
	return context.WithValue(ctx, emailIdentityContextKey{}, true)
}

func isEmailIdentity(ctx context.Context) bool {
	isEmail, _ := ctx.Value(emailIdentityContextKey{}).(bool)
	return isEmail
}

func identityKey(ctx context.Context) string {
	user, ok := auth.FromContext(ctx)
	if !ok {
		return ""
	}
	return user.Username
}

func requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.FromContext(r.Context()); ok {
			next.ServeHTTP(w, r)
			return
		}
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			returnTo := url.QueryEscape(r.URL.RequestURI())
			http.Redirect(w, r, "/sign-in?return_to="+returnTo, http.StatusFound)
			return
		}
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	})
}
