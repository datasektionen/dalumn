package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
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
