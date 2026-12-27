package web

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	auth "github.com/datasektionen/GO-auth-yourself"
	"github.com/datasektionen/dalumn/internal/config"
	"github.com/datasektionen/dalumn/internal/database"
	"github.com/datasektionen/dalumn/internal/integrations"
)

//go:embed templates/*.gohtml static/*
var assets embed.FS

type Server struct {
	db           *sql.DB
	requests     database.RequestStore
	magicLinks   database.MagicLinkStore
	memberStore  database.MemberStore
	hive         integrations.Hive
	sso          integrations.SSO
	spam         integrations.Spam
	tmpl         *template.Template
	serverURL    string
	appEnv       string
	secretKey    string
	secureCookie bool
	systemAdmins []string
	notifyMu     sync.Mutex
}

func NewHandler(cfg config.Config, db *sql.DB, requests database.RequestStore, hive integrations.Hive, sso integrations.SSO, spam integrations.Spam) (http.Handler, *Server, error) {
	tmpl, err := template.ParseFS(assets, "templates/*.gohtml")
	if err != nil {
		return nil, nil, fmt.Errorf("parse templates: %w", err)
	}
	authenticator, err := auth.New(context.Background(), auth.Config{
		ProviderURL: cfg.OIDCProvider, ClientID: cfg.OIDCClientID,
		ClientSecret: cfg.OIDCSecret, RedirectURL: cfg.OIDCRedirect,
		SecretKey: cfg.AppSecretKey,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("initialize authentication: %w", err)
	}
	s := &Server{
		db: db, requests: requests, hive: hive, sso: sso, spam: spam, tmpl: tmpl,
		serverURL: strings.TrimRight(cfg.ServerURL, "/"), appEnv: cfg.AppEnv,
		secretKey: cfg.AppSecretKey, secureCookie: strings.HasPrefix(cfg.ServerURL, "https://"),
		systemAdmins: strings.Split(cfg.SystemAdmins, ","),
	}
	if db != nil {
		s.magicLinks = database.NewMagicLinkStore(db)
		s.memberStore = database.NewMemberStore(db)
	}
	mux := http.NewServeMux()
	mux.Handle("/static/", http.FileServerFS(assets))
	authenticator.MountAuthRoutes(mux)
	mux.HandleFunc("GET /email/login", s.emailLoginPage)
	mux.HandleFunc("POST /email/login", s.sendMagicLink)
	mux.HandleFunc("GET /email/verify", s.verifyMagicLink)
	mux.HandleFunc("POST /email/verify", s.completeMagicLink)
	mux.HandleFunc("GET /sign-in", s.signInPage)
	mux.Handle("GET /requests", requireLogin(http.HandlerFunc(s.joinRequests)))
	mux.Handle("GET /members", requireLogin(http.HandlerFunc(s.memberDirectory)))
	mux.Handle("GET /members.csv", requireLogin(http.HandlerFunc(s.memberDirectory)))
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /{$}", s.index)
	mux.HandleFunc("GET /lists/{domain}/{id}", s.listDetail)
	mux.Handle("POST /lists/{domain}/{id}/join", requireLogin(http.HandlerFunc(s.join)))
	mux.Handle("POST /lists/{domain}/{id}/leave", requireLogin(http.HandlerFunc(s.leave)))
	mux.Handle("GET /lists/{domain}/{id}/members", requireLogin(http.HandlerFunc(s.members)))
	mux.Handle("POST /lists/{domain}/{id}/members/email", requireLogin(http.HandlerFunc(s.addEmail)))
	mux.Handle("POST /lists/{domain}/{id}/members/{member}/reason", requireLogin(http.HandlerFunc(s.updateMemberReason)))
	mux.Handle("DELETE /lists/{domain}/{id}/members/{member}", requireLogin(http.HandlerFunc(s.removeMember)))
	mux.Handle("POST /lists/{domain}/{id}/members/{member}/remove", requireLogin(http.HandlerFunc(s.removeMember)))
	mux.Handle("GET /lists/{domain}/{id}/requests", requireLogin(http.HandlerFunc(s.listRequests)))
	mux.Handle("POST /lists/{domain}/{id}/requests", requireLogin(http.HandlerFunc(s.createRequest)))
	mux.Handle("PATCH /requests/{requestID}", requireLogin(http.HandlerFunc(s.updateRequest)))
	mux.Handle("POST /requests/{requestID}/edit", requireLogin(http.HandlerFunc(s.updateRequest)))
	mux.Handle("DELETE /requests/{requestID}", requireLogin(http.HandlerFunc(s.cancelRequest)))
	mux.Handle("POST /requests/{requestID}/cancel", requireLogin(http.HandlerFunc(s.cancelRequest)))
	mux.Handle("POST /requests/{requestID}/approve", requireLogin(http.HandlerFunc(s.approveRequest)))
	mux.Handle("POST /requests/{requestID}/deny", requireLogin(http.HandlerFunc(s.denyRequest)))
	mux.Handle("GET /lists/{domain}/{id}/recipients", requireLogin(http.HandlerFunc(s.recipients)))
	mux.Handle("GET /lists/{domain}/{id}/recipients.csv", requireLogin(http.HandlerFunc(s.recipientsCSV)))
	openidHandler := authenticator.SessionMiddleware(mux)
	handler := s.emailSessionMiddleware(openidHandler, mux)
	return http.NewCrossOriginProtection().Handler(handler), s, nil
}

func (s *Server) ProcessNotifications(ctx context.Context) {
	s.notifyMu.Lock()
	defer s.notifyMu.Unlock()
	notifications, err := s.requests.PendingNotifications(ctx, 25)
	if err != nil {
		slog.Error("load notification outbox", "error", err)
		return
	}
	for _, notification := range notifications {
		if err := s.spam.Send(ctx, notification); err != nil {
			attempts := notification.Attempts + 1
			if attempts >= database.MaxNotificationAttempts {
				slog.Error("giving up on decision notification", "request_id", notification.RequestID, "attempts", attempts, "error", err)
			}
			next := time.Now().Add(notificationRetryDelay(attempts))
			if updateErr := s.requests.RetryNotification(ctx, notification.RequestID, next, err.Error()); updateErr != nil {
				slog.Error("record notification retry", "request_id", notification.RequestID, "error", updateErr)
			}
			continue
		}
		if err := s.requests.MarkNotificationSent(ctx, notification.RequestID); err != nil {
			slog.Error("mark notification sent", "request_id", notification.RequestID, "error", err)
		}
	}
}

// notificationRetryDelay doubles from one minute per failed attempt, capped at six hours.
func notificationRetryDelay(attempts int) time.Duration {
	delay := time.Minute
	for range attempts - 1 {
		delay *= 2
		if delay >= 6*time.Hour {
			return 6 * time.Hour
		}
	}
	return delay
}
