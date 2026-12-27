package web

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/datasektionen/dalumn/internal/database"
	"github.com/datasektionen/dalumn/internal/model"
)

type testMagicLinkStore struct {
	email       string
	tokenHash   string
	consumed    bool
	expiresAt   time.Time
	invalidated bool
}

func (s *testMagicLinkStore) CreateToken(_ context.Context, email, tokenHash string, expiresAt time.Time) error {
	s.email, s.tokenHash, s.expiresAt = email, tokenHash, expiresAt
	return nil
}

func (s *testMagicLinkStore) ConsumeToken(_ context.Context, tokenHash string) (string, error) {
	if s.consumed || s.invalidated || tokenHash != s.tokenHash || time.Now().After(s.expiresAt) {
		return "", database.ErrNotFound
	}
	s.consumed = true
	return s.email, nil
}

func (s *testMagicLinkStore) InvalidateToken(_ context.Context, tokenHash string) error {
	if tokenHash == s.tokenHash {
		s.invalidated = true
	}
	return nil
}

type testSpam struct {
	notifications []model.Notification
}

func (s *testSpam) Send(_ context.Context, notification model.Notification) error {
	s.notifications = append(s.notifications, notification)
	return nil
}

func TestMagicLinkIsConfirmedAndConsumedOnce(t *testing.T) {
	templates, err := template.ParseFS(assets, "templates/*.gohtml")
	if err != nil {
		t.Fatal(err)
	}
	store := &testMagicLinkStore{}
	mailer := &testSpam{}
	server := &Server{
		magicLinks: store, spam: mailer, tmpl: templates,
		serverURL: "https://dalumn.example.org", secretKey: strings.Repeat("s", 40), secureCookie: true,
	}

	form := url.Values{"email": {"Alumni@Example.org"}, "return_to": {"/lists/dalumn.se/el_private"}}
	request := httptest.NewRequest(http.MethodPost, "/email/login", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	server.sendMagicLink(response, request)
	if response.Code != http.StatusOK || len(mailer.notifications) != 1 {
		t.Fatalf("link request response = %d, notifications = %d", response.Code, len(mailer.notifications))
	}
	if !strings.Contains(response.Body.String(), "If you can access that inbox") {
		t.Fatal("link request response did not use the neutral confirmation message")
	}
	if mailer.notifications[0].To != "alumni@example.org" || mailer.notifications[0].RequestID != 0 {
		t.Fatalf("magic-link notification = %#v", mailer.notifications[0])
	}

	link := strings.TrimSpace(strings.Split(mailer.notifications[0].Body, "\n\n")[1])
	parsedLink, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	token := parsedLink.Query().Get("token")
	if token == "" || hashMagicToken(token) != store.tokenHash {
		t.Fatal("notification did not include the stored one-time token")
	}

	getRequest := httptest.NewRequest(http.MethodGet, "/email/verify?token="+url.QueryEscape(token)+"&return_to=%2Flists%2Fdalumn.se%2Fel_private", nil)
	getResponse := httptest.NewRecorder()
	server.verifyMagicLink(getResponse, getRequest)
	if getResponse.Code != http.StatusOK || store.consumed || len(getResponse.Result().Cookies()) != 0 {
		t.Fatalf("link preview response = %d; consumed = %t", getResponse.Code, store.consumed)
	}

	postForm := url.Values{"token": {token}, "return_to": {"/lists/dalumn.se/el_private"}}
	postRequest := httptest.NewRequest(http.MethodPost, "/email/verify", strings.NewReader(postForm.Encode()))
	postRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postResponse := httptest.NewRecorder()
	server.completeMagicLink(postResponse, postRequest)
	if postResponse.Code != http.StatusSeeOther || postResponse.Header().Get("Location") != "/lists/dalumn.se/el_private" {
		t.Fatalf("verification response = %d, location = %q", postResponse.Code, postResponse.Header().Get("Location"))
	}
	cookies := postResponse.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly {
		t.Fatalf("email session cookie attributes = %#v", cookies)
	}
	if email, valid := server.verifyEmailSession(cookies[0].Value); !valid || email != "alumni@example.org" {
		t.Fatalf("email session = (%q, %t)", email, valid)
	}

	replayRequest := httptest.NewRequest(http.MethodPost, "/email/verify", strings.NewReader(postForm.Encode()))
	replayRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	replay := httptest.NewRecorder()
	server.completeMagicLink(replay, replayRequest)
	if replay.Code != http.StatusBadRequest {
		t.Fatalf("replayed link response = %d, want %d", replay.Code, http.StatusBadRequest)
	}
}
