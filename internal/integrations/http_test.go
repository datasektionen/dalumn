package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/datasektionen/dalumn/internal/model"
)

type hiveCall struct {
	Method, Path string
	Body         map[string]any
}

func newFakeHive(t *testing.T, handle func(w http.ResponseWriter, call hiveCall)) (*HiveHTTP, *[]hiveCall) {
	t.Helper()
	var calls []hiveCall
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		call := hiveCall{Method: r.Method, Path: r.URL.RequestURI()}
		_ = json.NewDecoder(r.Body).Decode(&call.Body)
		calls = append(calls, call)
		handle(w, call)
	}))
	t.Cleanup(server.Close)
	client := NewHiveHTTP(server.URL+"/api/v1/", "secret")
	client.now = func() time.Time { return time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC) }
	return client, &calls
}

const detailsJSON = `[
	{"id":"11111111-1111-1111-1111-111111111111","username":"turetek","manager":true,"from":"2026-01-01","until":"2027-01-01"},
	{"id":"33333333-3333-3333-3333-333333333333","username":"diadat","manager":true,"from":"2026-01-01","until":"2027-01-01"},
	{"id":null,"username":"turetek","manager":false,"from":"2026-01-01","until":"2027-01-01"},
	{"id":"22222222-2222-2222-2222-222222222222","username":"diadat","manager":false,"from":"2026-01-01","until":"2027-01-01"}
]`

func TestHiveHTTPManagersAndRemoveUseMemberDetails(t *testing.T) {
	client, calls := newFakeHive(t, func(w http.ResponseWriter, call hiveCall) {
		if call.Method == http.MethodGet {
			_, _ = w.Write([]byte(detailsJSON))
		}
	})
	ctx := context.Background()

	managers, err := client.Managers(ctx, "dalumn.se", "el-test")
	if err != nil || !slices.Equal(managers, []string{"turetek", "diadat"}) {
		t.Fatalf("Managers() = %v, %v", managers, err)
	}
	callsBefore := len(*calls)
	if err := client.RemoveMember(ctx, "dalumn.se", "el-test", "turetek"); !errors.Is(err, ErrManagerMembership) {
		t.Fatalf("RemoveMember() of manager-only member error = %v, want ErrManagerMembership", err)
	}
	for _, call := range (*calls)[callsBefore:] {
		if call.Method == http.MethodDelete {
			t.Fatalf("RemoveMember() deleted a manager membership: %+v", call)
		}
	}
	callsBefore = len(*calls)
	if err := client.RemoveMember(ctx, "dalumn.se", "el-test", "diadat"); err != nil {
		t.Fatalf("RemoveMember() error = %v", err)
	}
	var deleted []string
	for _, call := range (*calls)[callsBefore:] {
		if call.Method == http.MethodDelete {
			deleted = append(deleted, call.Path)
		}
	}
	if !slices.Equal(deleted, []string{"/api/v1/group/dalumn.se/el-test/members/22222222-2222-2222-2222-222222222222"}) {
		t.Fatalf("RemoveMember() deleted %v, want only the plain membership", deleted)
	}
	if err := client.RemoveMember(ctx, "dalumn.se", "el-test", "marmed"); err == nil {
		t.Fatal("RemoveMember() of non-member should fail")
	}
}

func TestHiveHTTPAddMemberDoesNotRetryWhenRefused(t *testing.T) {
	client, calls := newFakeHive(t, func(w http.ResponseWriter, call hiveCall) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":true,"info":{"key":"forbidden"}}`))
	})
	err := client.AddMember(context.Background(), "dalumn.se", "el-test", "diadat")
	var hiveErr *HiveError
	if !errors.As(err, &hiveErr) || hiveErr.Status != http.StatusForbidden {
		t.Fatalf("AddMember() error = %v, want Hive 403", err)
	}
	if len(*calls) != 1 || (*calls)[0].Body["from"] != "2026-12-10" || (*calls)[0].Body["until"] != "2126-12-10" {
		t.Fatalf("AddMember() calls = %+v", *calls)
	}
}

func TestHiveHTTPExternalEmailsAndErrors(t *testing.T) {
	client, calls := newFakeHive(t, func(w http.ResponseWriter, call hiveCall) {
		if call.Method == http.MethodGet {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":true,"info":{"key":"tag.unknown"}}`))
		}
	})
	ctx := context.Background()

	if err := client.AddExternalEmail(ctx, "dalumn.se", "el-test", "a@b.se"); err != nil {
		t.Fatalf("AddExternalEmail() error = %v", err)
	}
	add := (*calls)[0]
	if add.Path != "/api/v1/group/dalumn.se/el-test/tag" || add.Body["tag"] != "external-email-user" || add.Body["content"] != "a@b.se" {
		t.Fatalf("AddExternalEmail() call = %+v", add)
	}
	_, err := client.ExternalEmails(ctx, "dalumn.se", "el-test")
	var hiveErr *HiveError
	if !errors.As(err, &hiveErr) || hiveErr.Status != http.StatusNotFound || hiveErr.Key != "tag.unknown" {
		t.Fatalf("ExternalEmails() error = %v", err)
	}
}

func TestSpamHTTPUsesLegacySendmail(t *testing.T) {
	var path string
	var body map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
	}))
	t.Cleanup(server.Close)
	spam := NewHTTPClients("", "", "", server.URL+"/", "spam-key").Spam
	err := spam.Send(context.Background(), model.Notification{To: "a@example.org", Subject: "Hi", Body: "Hello"})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	want := map[string]string{"from": spamSender, "to": "a@example.org", "subject": "Hi", "content": "Hello", "key": "spam-key"}
	if path != "/api/legacy/sendmail" || !maps.Equal(body, want) {
		t.Fatalf("Send() posted %s %v", path, body)
	}
}

func TestSSOHTTPLookupUsesInternalUsersAPI(t *testing.T) {
	var queries []url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/users" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		queries = append(queries, r.URL.Query())
		users := map[string]any{}
		for _, username := range r.URL.Query()["u"] {
			if username != "unknown" {
				users[username] = map[string]string{"kthid": username, "email": username + "@kth.se", "firstName": "Ture", "familyName": "Teknolog", "yearTag": "D-83"}
			}
		}
		_ = json.NewEncoder(w).Encode(users)
	}))
	t.Cleanup(server.Close)
	sso := NewHTTPClients("", "", server.URL, "", "").SSO

	usernames := []string{"turetek", "unknown", "turetek", ""}
	for i := range ssoLookupBatch {
		usernames = append(usernames, fmt.Sprintf("user%d", i))
	}
	profiles, err := sso.Lookup(context.Background(), usernames)
	if err != nil {
		t.Fatalf("Lookup() error = %v", err)
	}
	if len(queries) != 2 || queries[0].Get("format") != "map" || len(queries[0]["u"]) != ssoLookupBatch {
		t.Fatalf("Lookup() queries = %v", queries)
	}
	want := model.Profile{Username: "turetek", Email: "turetek@kth.se", Name: "Ture Teknolog", StartYear: "D-83"}
	if len(profiles) != ssoLookupBatch+1 || profiles[0] != want {
		t.Fatalf("Lookup() = %d profiles, first %+v", len(profiles), profiles[0])
	}

	queries = nil
	if profiles, err := sso.Lookup(context.Background(), nil); err != nil || len(profiles) != 0 || len(queries) != 0 {
		t.Fatalf("empty Lookup() = %v, %v after %d requests", profiles, err, len(queries))
	}
}
