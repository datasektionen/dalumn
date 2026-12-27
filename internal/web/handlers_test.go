package web

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	auth "github.com/datasektionen/GO-auth-yourself"
	"github.com/datasektionen/dalumn/internal/config"
	"github.com/datasektionen/dalumn/internal/database"
	"github.com/datasektionen/dalumn/internal/integrations"
	"github.com/datasektionen/dalumn/internal/model"
)

func TestNewHandlerRegistersRoutes(t *testing.T) {
	var discovery *httptest.Server
	discovery = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                discovery.URL,
			"authorization_endpoint":                discovery.URL + "/authorize",
			"token_endpoint":                        discovery.URL + "/token",
			"jwks_uri":                              discovery.URL + "/keys",
			"response_types_supported":              []string{"code"},
			"subject_types_supported":               []string{"public"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	}))
	defer discovery.Close()

	_, _, err := NewHandler(config.Config{
		OIDCProvider: discovery.URL,
		OIDCClientID: "client-id",
		OIDCSecret:   "client-secret",
		OIDCRedirect: discovery.URL + "/auth/callback",
		AppSecretKey: strings.Repeat("x", 32),
	}, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}
}

func TestIndexSeparatesAndAlphabetizesMailingLists(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	templates, err := template.ParseFS(assets, "templates/*.gohtml")
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{hive: mocks.Hive, sso: mocks.SSO, tmpl: templates}
	response := httptest.NewRecorder()
	server.index(response, httptest.NewRequest(http.MethodGet, "/", nil))
	body := response.Body.String()
	publicStart := strings.Index(body, `id="public-lists-title"`)
	privateStart := strings.Index(body, `id="private-lists-title"`)
	if response.Code != http.StatusOK || publicStart < 0 || privateStart <= publicStart {
		t.Fatalf("catalogue sections missing: %d, %s", response.Code, body)
	}
	publicSection := body[publicStart:privateStart]
	privateSection := body[privateStart:]
	if !strings.Contains(publicSection, "Alumni public") || strings.Contains(publicSection, "Alumni private") || strings.Contains(privateSection, "Alumni public") {
		t.Fatal("public and private lists were mixed")
	}
	previous := -1
	for _, name := range []string{"Alumni D-12", "Alumni private", "D-Festeriet alumni", "Mentorprogrammet"} {
		position := strings.Index(privateSection, name)
		if position <= previous {
			t.Fatalf("private lists are not alphabetized: %s", name)
		}
		previous = position
	}
	if strings.Count(body, `<a class="list-row"`) != 5 || !strings.Contains(body, `id="private-list-search"`) || !strings.Contains(body, `class="list-card-footer"`) {
		t.Fatal("catalogue cards, footer, or search control missing")
	}
}

func TestEmailIdentityIsDistinctFromSSOIdentity(t *testing.T) {
	ctx := contextWithEmailIdentity(t.Context(), "  Alumna@Example.org ")
	user, ok := auth.FromContext(ctx)
	if !ok || user.Username != "email:alumna@example.org" || user.Email != "alumna@example.org" {
		t.Fatalf("email identity = %#v, authenticated = %t", user, ok)
	}
	if !isEmailIdentity(ctx) {
		t.Fatal("email identity marker was not set")
	}

	ssoContext := auth.ContextWithUser(t.Context(), auth.User{Username: "email:alumna@example.org"})
	if isEmailIdentity(ssoContext) {
		t.Fatal("SSO username prefix was treated as an email identity")
	}
}

func TestEmailSessionsAreSignedAndTamperEvident(t *testing.T) {
	server := &Server{secretKey: strings.Repeat("s", 40)}
	response := httptest.NewRecorder()
	server.setEmailSession(response, "alumni@example.org")
	cookie := response.Result().Cookies()[0]
	if email, valid := server.verifyEmailSession(cookie.Value); !valid || email != "alumni@example.org" {
		t.Fatalf("verifyEmailSession() = (%q, %t)", email, valid)
	}
	if _, valid := server.verifyEmailSession(cookie.Value + "x"); valid {
		t.Fatal("tampered session cookie was accepted")
	}
}

func TestEmailIdentityUsesExternalHiveMembership(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	server := &Server{hive: mocks.Hive}
	list := model.List{Domain: "dalumn.se", ID: "el_public"}
	user := emailIdentityUser("ALUMNI@example.org")
	ctx := contextWithEmailIdentity(context.Background(), user.Email)
	member, err := server.isMember(ctx, list, user)
	if err != nil || !member {
		t.Fatalf("email membership = (%t, %v), want (true, nil)", member, err)
	}

	ssoUser := auth.User{Username: "turetek"}
	member, err = server.isMember(auth.ContextWithUser(context.Background(), ssoUser), list, ssoUser)
	if err != nil || !member {
		t.Fatalf("SSO membership = (%t, %v), want (true, nil)", member, err)
	}
}

func TestEmailIdentityCannotManageHiveList(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	server := &Server{hive: mocks.Hive, sso: mocks.SSO}
	list := model.List{Domain: "dalumn.se", ID: "el_private", Private: true}
	ctx := contextWithEmailIdentity(context.Background(), "turetek@kth.se")
	request := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	manager, _, err := server.managerFor(ctx, list, request)
	if err != nil {
		t.Fatalf("managerFor() error = %v", err)
	}
	if manager {
		t.Fatal("email identity was treated as a Hive manager")
	}
}

func TestManagerListDataCombinesMembersAndRecipients(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	server := &Server{hive: mocks.Hive, sso: mocks.SSO}
	members, recipients, err := server.managerListData(context.Background(), model.List{
		Domain: "dalumn.se", ID: "el_public",
	})
	if err != nil {
		t.Fatalf("managerListData() error = %v", err)
	}
	if len(members) != 3 {
		t.Fatalf("members = %d, want 3", len(members))
	}
	wantRecipients := []string{"alumni@example.org", "diadat@kth.se", "turetek@kth.se"}
	if !reflect.DeepEqual(recipients, wantRecipients) {
		t.Fatalf("recipients = %#v, want %#v", recipients, wantRecipients)
	}
}

func TestManagerPagesRedirectToInlineListSections(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	server := &Server{hive: mocks.Hive, sso: mocks.SSO}
	userContext := auth.ContextWithUser(context.Background(), auth.User{Username: "turetek"})
	checks := []struct {
		name     string
		section  string
		location string
		handler  func(http.ResponseWriter, *http.Request)
	}{
		{name: "members", section: "members", handler: server.members},
		{name: "requests", location: "/requests", handler: server.listRequests},
		{name: "recipients", section: "recipients", handler: server.recipients},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.SetPathValue("domain", "dalumn.se")
			request.SetPathValue("id", "el_private")
			request = request.WithContext(userContext)
			response := httptest.NewRecorder()
			check.handler(response, request)
			if response.Code != http.StatusSeeOther {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusSeeOther)
			}
			want := check.location
			if want == "" {
				want = "/lists/dalumn.se/el_private#" + check.section
			}
			if got := response.Header().Get("Location"); got != want {
				t.Fatalf("Location = %q, want %q", got, want)
			}
		})
	}
}

func TestApprovedRequestReasonsKeepLatestHistoryFirst(t *testing.T) {
	requests := []model.Request{
		{Username: "email:alumni@example.org", Motivation: "Latest approved reason"},
		{Username: "email:alumni@example.org", Motivation: "Older approved reason"},
		{Username: "turetek", Motivation: "SSO approval reason"},
	}
	reasons := approvedRequestReasons(requests)
	if reasons["email:alumni@example.org"] != "Latest approved reason" {
		t.Fatalf("email reason = %q", reasons["email:alumni@example.org"])
	}
	if reasons["turetek"] != "SSO approval reason" {
		t.Fatalf("SSO reason = %q", reasons["turetek"])
	}
}

func TestIncludeManagersAddsNonMemberWithoutRemoval(t *testing.T) {
	profiles := []model.Profile{{Username: "turetek", Email: "turetek@kth.se", Name: "Ture Teknolog"}}
	members := includeManagers(nil, []string{"turetek"}, profiles)
	if len(members) != 1 {
		t.Fatalf("member rows = %d, want 1", len(members))
	}
	if !members[0].Admin || members[0].Removable || members[0].Reason != "Hive list administrator" {
		t.Fatalf("admin row = %#v", members[0])
	}
}

func TestSortMembersAdminSSOMagicLinkEmail(t *testing.T) {
	members := []model.Member{
		{Name: "Email Member", Type: "email"},
		{Name: "Magic Member", Type: "magic-link"},
		{Name: "SSO Member", Type: "sso"},
		{Name: "Admin", Type: "sso", Admin: true},
	}
	sortMembers(members)
	want := []string{"Admin", "SSO Member", "Magic Member", "Email Member"}
	for index := range want {
		if members[index].Name != want[index] {
			t.Fatalf("member[%d] = %q, want %q", index, members[index].Name, want[index])
		}
	}
}

func TestExternalMemberUsesMagicLinkTypeAndApprovedReason(t *testing.T) {
	member := externalMember(" Alumni@Example.org ",
		map[string]struct{}{"alumni@example.org": {}},
		map[string]database.EmailMemberMetadata{"alumni@example.org": {Name: "Alumni Name", Reason: "Admin-added reason"}},
		map[string]string{"email:alumni@example.org": "Approved request reason"},
	)
	if member.Type != "magic-link" || member.Name != "Alumni Name" || member.Reason != "Approved request reason" || !member.Removable {
		t.Fatalf("external member = %#v", member)
	}
}

type testMemberStore struct {
	metadata map[string]database.EmailMemberMetadata
	eligible map[string]bool
}

func (s *testMemberStore) MagicLinkEmails(context.Context) (map[string]struct{}, error) {
	return map[string]struct{}{}, nil
}

func (s *testMemberStore) EmailMetadata(context.Context, string, string) (map[string]database.EmailMemberMetadata, error) {
	return s.metadata, nil
}

func (s *testMemberStore) CanEditReason(_ context.Context, _, _, memberKey string) (bool, error) {
	if s.eligible != nil {
		return s.eligible[memberKey], nil
	}
	_, exists := s.metadata[strings.TrimPrefix(memberKey, "email:")]
	return exists, nil
}

func (s *testMemberStore) SetEmailMetadata(_ context.Context, _, _, email, name, reason string) error {
	if s.metadata == nil {
		s.metadata = make(map[string]database.EmailMemberMetadata)
	}
	s.metadata[email] = database.EmailMemberMetadata{Name: name, Reason: reason}
	return nil
}

func (s *testMemberStore) SetEmailReason(_ context.Context, _, _, email, reason string) error {
	metadata := s.metadata[email]
	metadata.Reason = reason
	s.metadata[email] = metadata
	return nil
}

type testRequestStore struct {
	database.RequestStore
	updated        bool
	member         string
	reason         string
	pending        map[string][]model.Request
	pendingForUser *model.Request
	decidedStatus  string
	request        *model.Request
	notifications  []model.Notification
	retryAt        []time.Time
}

func (s *testRequestStore) Get(_ context.Context, id int64) (model.Request, error) {
	if s.request != nil && s.request.ID == id {
		return *s.request, nil
	}
	return model.Request{}, database.ErrNotFound
}

func (s *testRequestStore) UpdateApprovedMotivation(_ context.Context, _, _, member, reason string) (bool, error) {
	s.member, s.reason = member, reason
	return s.updated, nil
}

func (s *testRequestStore) PendingForList(_ context.Context, domain, groupID string) ([]model.Request, error) {
	return s.pending[domain+"/"+groupID], nil
}

func (s *testRequestStore) PendingForUser(_ context.Context, username, domain, groupID string) (model.Request, error) {
	if s.pendingForUser != nil && s.pendingForUser.Username == username && s.pendingForUser.GroupDomain == domain && s.pendingForUser.GroupID == groupID {
		return *s.pendingForUser, nil
	}
	return model.Request{}, database.ErrNotFound
}

func (s *testRequestStore) Decide(_ context.Context, id int64, _, status, _ string, _ model.Notification) (model.Request, error) {
	s.decidedStatus = status
	request := model.Request{ID: id, Status: status}
	return request, nil
}

func (s *testRequestStore) PendingNotifications(context.Context, int) ([]model.Notification, error) {
	return s.notifications, nil
}

func (s *testRequestStore) RetryNotification(_ context.Context, _ int64, next time.Time, _ string) error {
	s.retryAt = append(s.retryAt, next)
	return nil
}

type failingSpam struct{}

func (failingSpam) Send(context.Context, model.Notification) error { return errors.New("spam down") }

func TestProcessNotificationsBacksOffFailedSends(t *testing.T) {
	requests := &testRequestStore{notifications: []model.Notification{
		{RequestID: 1, Attempts: 0}, {RequestID: 2, Attempts: 3}, {RequestID: 3, Attempts: 20},
	}}
	server := &Server{requests: requests, spam: failingSpam{}}
	start := time.Now()
	server.ProcessNotifications(t.Context())
	want := []time.Duration{time.Minute, 8 * time.Minute, 6 * time.Hour}
	if len(requests.retryAt) != len(want) {
		t.Fatalf("retries = %v", requests.retryAt)
	}
	for index, delay := range want {
		if got := requests.retryAt[index].Sub(start); got < delay || got > delay+5*time.Second {
			t.Fatalf("retry %d delay = %v, want %v", index, got, delay)
		}
	}
}

func TestJoinRequestsOnlyShowsListsManagedBySignedInUser(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	templates, err := template.ParseFS(assets, "templates/*.gohtml")
	if err != nil {
		t.Fatal(err)
	}
	requestStore := &testRequestStore{pending: map[string][]model.Request{
		"dalumn.se/el_private": {
			{ID: 7, Username: "marmed", Motivation: "I am an alumnus"},
			{ID: 8, Username: "turetek", Motivation: "My own admin request"},
		},
		"dalumn.se/el_dfest_alumni": {
			{ID: 9, Username: "marmed", Motivation: "Second list request"},
		},
	}}
	server := &Server{hive: mocks.Hive, sso: mocks.SSO, requests: requestStore, tmpl: templates}

	t.Run("manager sees request", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/requests", nil)
		request = request.WithContext(auth.ContextWithUser(request.Context(), auth.User{Username: "turetek"}))
		response := httptest.NewRecorder()
		server.joinRequests(response, request)
		body := response.Body.String()
		privateIndex := strings.Index(body, "Alumni private")
		dfesterietIndex := strings.Index(body, "D-Festeriet alumni")
		if response.Code != http.StatusOK || !strings.Contains(body, "I am an alumnus") || !strings.Contains(body, "Second list request") || strings.Contains(body, "My own admin request") || !strings.Contains(body, "marmed@kth.se") || !strings.Contains(body, "User type") || privateIndex < 0 || dfesterietIndex < 0 || privateIndex >= dfesterietIndex {
			t.Fatalf("manager response = %d, body = %s", response.Code, response.Body.String())
		}
		tableEnd := strings.Index(body, "</table>")
		reasonIndex := strings.Index(body, `name="reason"`)
		if tableEnd < 0 || reasonIndex < tableEnd || strings.Count(body, `name="reason"`) != 1 || !strings.Contains(body, `<dialog id="deny-request-dialog"`) || !strings.Contains(body, `data-deny-action="/requests/7/deny"`) || strings.Contains(body, "return confirm(") {
			t.Fatalf("expected one denial reason inside a shared modal, body = %s", body)
		}
	})

	t.Run("non-manager sees no requests", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/requests", nil)
		request = request.WithContext(auth.ContextWithUser(request.Context(), auth.User{Username: "marmed"}))
		response := httptest.NewRecorder()
		server.joinRequests(response, request)
		if response.Code != http.StatusOK || strings.Contains(response.Body.String(), "I am an alumnus") {
			t.Fatalf("non-manager response = %d, body = %s", response.Code, response.Body.String())
		}
	})
}

func TestManagerDirectJoinAutoApprovesOwnPendingRequest(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	requests := &testRequestStore{pendingForUser: &model.Request{
		ID: 42, Username: "turetek", GroupDomain: "dalumn.se", GroupID: "el_private", Motivation: "Admin request",
	}}
	server := &Server{hive: mocks.Hive, sso: mocks.SSO, requests: requests, spam: mocks.Spam}
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	request.SetPathValue("domain", "dalumn.se")
	request.SetPathValue("id", "el_private")
	request = request.WithContext(auth.ContextWithUser(request.Context(), auth.User{Username: "turetek"}))
	response := httptest.NewRecorder()
	server.join(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("join status = %d, want %d; body = %s", response.Code, http.StatusSeeOther, response.Body.String())
	}
	if requests.decidedStatus != "approved" {
		t.Fatalf("own pending request status = %q, want approved", requests.decidedStatus)
	}
	members, err := mocks.Hive.Members(context.Background(), "dalumn.se", "el_private")
	if err != nil || !slices.Contains(members, "turetek") {
		t.Fatalf("Hive members = %#v, error = %v", members, err)
	}
}

func TestManagerCannotDecideOwnJoinRequest(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	requests := &testRequestStore{request: &model.Request{
		ID: 42, Username: "turetek", GroupDomain: "dalumn.se", GroupID: "el_private",
	}}
	server := &Server{hive: mocks.Hive, sso: mocks.SSO, requests: requests}
	request := httptest.NewRequest(http.MethodPost, "/requests/42/approve", nil)
	request.SetPathValue("requestID", "42")
	request = request.WithContext(auth.ContextWithUser(request.Context(), auth.User{Username: "turetek"}))
	response := httptest.NewRecorder()
	server.approveRequest(response, request)
	if response.Code != http.StatusConflict {
		t.Fatalf("self-decision status = %d, want %d", response.Code, http.StatusConflict)
	}
}

func TestAddEmailRequiresAndPersistsNameAndReason(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	metadata := &testMemberStore{}
	server := &Server{hive: mocks.Hive, sso: mocks.SSO, memberStore: metadata}
	form := url.Values{
		"email":  {"OldAlum@example.org"},
		"name":   {"Old Alum"},
		"reason": {"Worked with the club"},
	}
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("domain", "dalumn.se")
	request.SetPathValue("id", "el_public")
	request = request.WithContext(auth.ContextWithUser(request.Context(), auth.User{Username: "turetek"}))
	response := httptest.NewRecorder()
	server.addEmail(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("add email status = %d, want %d; body = %s", response.Code, http.StatusSeeOther, response.Body.String())
	}
	if got := metadata.metadata["oldalum@example.org"]; got.Name != "Old Alum" || got.Reason != "Worked with the club" {
		t.Fatalf("stored metadata = %#v", got)
	}
}

func TestAdminCanEditAcceptedMemberReason(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	store := &testMemberStore{eligible: map[string]bool{"marmed": true}}
	requests := &testRequestStore{updated: true}
	server := &Server{hive: mocks.Hive, sso: mocks.SSO, memberStore: store, requests: requests}
	form := url.Values{"reason": {"Updated accepted reason"}}
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("domain", "dalumn.se")
	request.SetPathValue("id", "el_private")
	request.SetPathValue("member", "marmed")
	request = request.WithContext(auth.ContextWithUser(request.Context(), auth.User{Username: "turetek"}))
	response := httptest.NewRecorder()
	server.updateMemberReason(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("edit reason status = %d, want %d; body = %s", response.Code, http.StatusSeeOther, response.Body.String())
	}
	if requests.member != "marmed" || requests.reason != "Updated accepted reason" {
		t.Fatalf("saved approved motivation = (%q, %q)", requests.member, requests.reason)
	}
}

func TestAdminCanEditManualEmailMemberReason(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	store := &testMemberStore{metadata: map[string]database.EmailMemberMetadata{
		"alumni@example.org": {Name: "Alumni Member", Reason: "Original admin reason"},
	}}
	server := &Server{
		hive: mocks.Hive, sso: mocks.SSO, memberStore: store,
		requests: &testRequestStore{},
	}
	form := url.Values{"reason": {"Updated admin reason"}}
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("domain", "dalumn.se")
	request.SetPathValue("id", "el_public")
	request.SetPathValue("member", "email:alumni@example.org")
	request = request.WithContext(auth.ContextWithUser(request.Context(), auth.User{Username: "turetek"}))
	response := httptest.NewRecorder()
	server.updateMemberReason(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("edit reason status = %d, want %d; body = %s", response.Code, http.StatusSeeOther, response.Body.String())
	}
	if got := store.metadata["alumni@example.org"].Reason; got != "Updated admin reason" {
		t.Fatalf("saved email-member reason = %q", got)
	}
}

func TestAdminCannotEditUnacceptedMemberReason(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	server := &Server{hive: mocks.Hive, sso: mocks.SSO, memberStore: &testMemberStore{eligible: map[string]bool{}}, requests: &testRequestStore{}}
	form := url.Values{"reason": {"Unapproved reason edit"}}
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("domain", "dalumn.se")
	request.SetPathValue("id", "el_private")
	request.SetPathValue("member", "marmed")
	request = request.WithContext(auth.ContextWithUser(request.Context(), auth.User{Username: "turetek"}))
	response := httptest.NewRecorder()
	server.updateMemberReason(response, request)
	if response.Code != http.StatusConflict {
		t.Fatalf("edit reason status = %d, want %d; body = %s", response.Code, http.StatusConflict, response.Body.String())
	}
}

func TestSafeReturnPathRejectsExternalLocations(t *testing.T) {
	for _, test := range []struct {
		value string
		want  string
	}{
		{value: "/lists/dalumn.se/el_private", want: "/lists/dalumn.se/el_private"},
		{value: "https://example.org", want: "/"},
		{value: "//example.org", want: "/"},
		{value: "\\\\example.org", want: "/"},
	} {
		if got := safeReturnPath(test.value); got != test.want {
			t.Errorf("safeReturnPath(%q) = %q, want %q", test.value, got, test.want)
		}
	}
}

func TestRequireLoginAcceptsEmailIdentityAndRejectsAnonymousWrites(t *testing.T) {
	called := false
	handler := requireLogin(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request = request.WithContext(contextWithEmailIdentity(request.Context(), "alumni@example.org"))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || !called {
		t.Fatalf("email session response = %d, handler called = %t", response.Code, called)
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/join", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous write status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestLeaveConfirmedAcceptsFormAndJSON(t *testing.T) {
	for _, test := range []struct {
		name        string
		contentType string
		body        string
		want        bool
	}{
		{name: "form true", contentType: "application/x-www-form-urlencoded", body: "confirmed=true", want: true},
		{name: "form checkbox", contentType: "application/x-www-form-urlencoded", body: "confirmed=on", want: true},
		{name: "form false", contentType: "application/x-www-form-urlencoded", body: "confirmed=false"},
		{name: "json true", contentType: "application/json", body: `{"confirmed":true}`, want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body))
			request.Header.Set("Content-Type", test.contentType)
			got := leaveConfirmed(httptest.NewRecorder(), request)
			if got != test.want {
				t.Fatalf("leaveConfirmed() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestAppendUniqueEmailDeduplicatesWithoutChangingAddress(t *testing.T) {
	var emails []string
	seen := make(map[string]struct{})
	appendUniqueEmail(&emails, seen, " Alumni@Example.org ")
	appendUniqueEmail(&emails, seen, "alumni@example.org")
	appendUniqueEmail(&emails, seen, "other@example.org")

	want := []string{"Alumni@Example.org", "other@example.org"}
	if !reflect.DeepEqual(emails, want) {
		t.Fatalf("emails = %#v, want %#v", emails, want)
	}
}

func TestValidEmailRequiresBareAddress(t *testing.T) {
	if !validEmail("alumni@example.org") {
		t.Fatal("valid email was rejected")
	}
	if validEmail("Alumni <alumni@example.org>") {
		t.Fatal("display-name address was accepted")
	}
}
