package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	auth "github.com/datasektionen/GO-auth-yourself"
	"github.com/datasektionen/dalumn/internal/database"
	"github.com/datasektionen/dalumn/internal/model"
)

const emailSessionCookie = "dalumn_email_session"

func (s *Server) emailSessionMiddleware(openID, mux http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == auth.LoginPath || r.URL.Path == auth.LogoutPath {
			s.clearEmailSession(w)
			openID.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie(emailSessionCookie)
		if err == nil {
			if email, valid := s.verifyEmailSession(cookie.Value); valid {
				ctx := contextWithEmailIdentity(r.Context(), email)
				mux.ServeHTTP(w, r.WithContext(ctx))
				return
			}
			s.clearEmailSession(w)
		}
		openID.ServeHTTP(w, r)
	})
}

func (s *Server) emailLoginPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "email_login.gohtml", "Email sign in", map[string]any{
		"ReturnTo": safeReturnPath(r.URL.Query().Get("return_to")),
	})
}

func (s *Server) signInPage(w http.ResponseWriter, r *http.Request) {
	if _, loggedIn := auth.FromContext(r.Context()); loggedIn {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	s.render(w, r, "sign_in.gohtml", "Sign in", map[string]any{
		"ReturnTo": safeReturnPath(r.URL.Query().Get("return_to")),
	})
}

func (s *Server) sendMagicLink(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	returnTo := safeReturnPath(r.FormValue("return_to"))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	if validEmail(email) && s.magicLinks != nil && s.spam != nil {
		rawToken := make([]byte, 32)
		if _, err := rand.Read(rawToken); err != nil {
			slog.Error("generate magic link token", "error", err)
		} else {
			token := base64.RawURLEncoding.EncodeToString(rawToken)
			tokenHash := hashMagicToken(token)
			if err := s.magicLinks.CreateToken(r.Context(), email, tokenHash, time.Now().Add(15*time.Minute)); err != nil {
				if err != database.ErrRateLimited {
					slog.Error("store magic link token", "error", err)
				}
			} else {
				link := s.serverURL + "/email/verify?token=" + url.QueryEscape(token)
				if returnTo != "/" {
					link += "&return_to=" + url.QueryEscape(returnTo)
				}
				notification := model.Notification{
					To: email, Subject: "Your dAlumn sign-in link",
					Body: "Use this one-time link to sign in to dAlumn. It expires in 15 minutes:\n\n" + link,
				}
				if err := s.spam.Send(r.Context(), notification); err != nil {
					_ = s.magicLinks.InvalidateToken(r.Context(), tokenHash)
					slog.Error("send magic link", "error", err)
				} else if s.appEnv == "development" {
					slog.Info("development magic link", "url", link)
				}
			}
		}
	} else if email != "" && !validEmail(email) {
		slog.Debug("invalid magic link email address")
	}
	s.render(w, r, "email_login.gohtml", "Email sign in", map[string]any{
		"ReturnTo": returnTo,
		"Sent":     true,
	})
}

func (s *Server) verifyMagicLink(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	token := r.URL.Query().Get("token")
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(decoded) != 32 || s.magicLinks == nil {
		http.Error(w, "This sign-in link is invalid or expired. Request a new one.", http.StatusBadRequest)
		return
	}
	s.render(w, r, "magic_verify.gohtml", "Confirm email sign-in", map[string]any{
		"Token": token, "ReturnTo": safeReturnPath(r.URL.Query().Get("return_to")),
	})
}

func (s *Server) completeMagicLink(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "This sign-in link is invalid or expired. Request a new one.", http.StatusBadRequest)
		return
	}
	token := r.FormValue("token")
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(decoded) != 32 || s.magicLinks == nil {
		http.Error(w, "This sign-in link is invalid or expired. Request a new one.", http.StatusBadRequest)
		return
	}
	email, err := s.magicLinks.ConsumeToken(r.Context(), hashMagicToken(token))
	if err != nil {
		http.Error(w, "This sign-in link is invalid or expired. Request a new one.", http.StatusBadRequest)
		return
	}
	s.setEmailSession(w, email)
	http.Redirect(w, r, safeReturnPath(r.FormValue("return_to")), http.StatusSeeOther)
}

func (s *Server) setEmailSession(w http.ResponseWriter, email string) {
	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	payload := base64.RawURLEncoding.EncodeToString([]byte(email + "\n" + strconv.FormatInt(expiresAt.Unix(), 10)))
	mac := hmac.New(sha256.New, []byte(s.secretKey))
	_, _ = mac.Write([]byte(payload))
	value := payload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	http.SetCookie(w, &http.Cookie{
		Name: emailSessionCookie, Value: value, Path: "/", Expires: expiresAt,
		MaxAge: int((30 * 24 * time.Hour).Seconds()), HttpOnly: true,
		Secure: s.secureCookie, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) verifyEmailSession(value string) (string, bool) {
	parts := strings.Split(value, ".")
	if len(parts) != 2 {
		return "", false
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(s.secretKey))
	_, _ = mac.Write([]byte(parts[0]))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return "", false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", false
	}
	fields := strings.Split(string(payload), "\n")
	if len(fields) != 2 || !validEmail(fields[0]) {
		return "", false
	}
	expiresAt, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil || time.Now().Unix() >= expiresAt {
		return "", false
	}
	return fields[0], true
}

func (s *Server) clearEmailSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: emailSessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: s.secureCookie, SameSite: http.SameSiteLaxMode,
	})
}

func hashMagicToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func safeReturnPath(value string) string {
	parsed, err := url.ParseRequestURI(value)
	if err != nil || !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") || strings.Contains(value, "\\") || parsed.IsAbs() || parsed.Host != "" {
		return "/"
	}
	return value
}
