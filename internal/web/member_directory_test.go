package web

import (
	"context"
	"encoding/csv"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	auth "github.com/datasektionen/GO-auth-yourself"
	"github.com/datasektionen/dalumn/internal/database"
	"github.com/datasektionen/dalumn/internal/integrations"
	"github.com/datasektionen/dalumn/internal/model"
)

type directoryRequestStore struct {
	database.RequestStore
	approved map[string][]model.Request
}

func (store *directoryRequestStore) ApprovedForList(_ context.Context, domain, id string) ([]model.Request, error) {
	return store.approved[domain+"/"+id], nil
}

type directoryMetadataStore struct {
	testMemberStore
}

func (store *directoryMetadataStore) MagicLinkEmails(context.Context) (map[string]struct{}, error) {
	return map[string]struct{}{"alumni@example.org": {}}, nil
}

var systemAdminUser = auth.User{Username: "systemadmin", Permissions: []auth.Permission{{ID: systemAdminPermission}}}

func TestMemberDirectoryRequiresSystemAdmin(t *testing.T) {
	server := &Server{}
	for _, path := range []string{"/members", "/members.csv"} {
		for _, identity := range []string{"anonymous", "turetek", "email"} {
			t.Run(path+"/"+identity, func(t *testing.T) {
				request := httptest.NewRequest(http.MethodGet, path, nil)
				switch identity {
				case "turetek":
					request = request.WithContext(auth.ContextWithUser(request.Context(), auth.User{Username: "turetek"}))
				case "email":
					request = request.WithContext(contextWithEmailIdentity(request.Context(), "alumni@example.org"))
				}
				response := httptest.NewRecorder()
				server.memberDirectory(response, request)
				if response.Code != http.StatusForbidden {
					t.Fatalf("status = %d, want forbidden", response.Code)
				}
			})
		}
	}
	scoped := auth.User{Username: "scoped", Permissions: []auth.Permission{{ID: systemAdminPermission, Scope: "el_private"}}}
	if server.isSystemAdmin(auth.ContextWithUser(t.Context(), scoped)) {
		t.Fatal("a scoped admin permission granted system-admin access")
	}
	if !server.isSystemAdmin(auth.ContextWithUser(t.Context(), systemAdminUser)) {
		t.Fatal("user with the Hive admin permission was denied")
	}
}

func TestDirectoryNavigationOnlyForSystemAdmins(t *testing.T) {
	templates, err := template.ParseFS(assets, "templates/*.gohtml")
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{tmpl: templates}
	for _, identity := range []string{"systemadmin", "turetek", "email", "anonymous"} {
		t.Run(identity, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			if identity == "email" {
				request = request.WithContext(contextWithEmailIdentity(request.Context(), "alumni@example.org"))
			} else if identity == "systemadmin" {
				request = request.WithContext(auth.ContextWithUser(request.Context(), systemAdminUser))
			} else if identity != "anonymous" {
				request = request.WithContext(auth.ContextWithUser(request.Context(), auth.User{Username: identity}))
			}
			response := httptest.NewRecorder()
			server.render(response, request, "index.gohtml", "Lists", map[string]any{})
			if visible := strings.Contains(response.Body.String(), `href: "/members"`); visible != (identity == "systemadmin") {
				t.Fatalf("directory navigation visible = %t for %s", visible, identity)
			}
		})
	}
}

func TestFilterDirectoryMembers(t *testing.T) {
	members := []directoryMember{
		{Name: "Martin Median", Email: "marmed@kth.se", Type: "sso", Lists: []model.List{{Domain: "dalumn.se", ID: "private"}}, Motivations: "Alumni: Organize a reunion"},
		{Name: "Alumna", Email: "alumna@example.org", Type: "magic-link", Lists: []model.List{{Domain: "dalumn.se", ID: "public"}}},
		{Name: "External", Email: "external@example.org", Type: "email"},
	}
	for _, test := range []struct {
		name, query, list, userType string
		count                       int
	}{
		{name: "all", count: 3},
		{name: "name", query: "MARTIN", count: 1},
		{name: "email", query: "EXAMPLE.ORG", count: 2},
		{name: "motivation", query: "REUNION", count: 1},
		{name: "list", list: "dalumn.se/private", count: 1},
		{name: "magic link", userType: "magic-link", count: 1},
		{name: "email only", userType: "email", count: 1},
		{name: "combined", query: "reunion", list: "dalumn.se/private", userType: "sso", count: 1},
		{name: "mismatching type", query: "reunion", userType: "email", count: 0},
		{name: "mismatching list", query: "reunion", list: "dalumn.se/public", count: 0},
		{name: "no results", query: "absent", count: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := filterDirectoryMembers(members, test.query, test.list, test.userType); len(got) != test.count {
				t.Fatalf("filtered count = %d, want %d", len(got), test.count)
			}
		})
	}
}

func TestMemberDirectoryMergesMembershipsAndExportsFilteredRows(t *testing.T) {
	mocks := integrations.NewLocalMocks()
	if err := mocks.Hive.AddMember(t.Context(), "dalumn.se", "el_public", "marmed"); err != nil {
		t.Fatal(err)
	}
	if err := mocks.Hive.AddMember(t.Context(), "dalumn.se", "el_dfest_alumni", "marmed"); err != nil {
		t.Fatal(err)
	}
	templates, err := template.ParseFS(assets, "templates/*.gohtml")
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{
		hive: mocks.Hive, sso: mocks.SSO, tmpl: templates,
		requests: &directoryRequestStore{approved: map[string][]model.Request{
			"dalumn.se/el_private":      {{Username: "marmed", Motivation: "Organize a reunion"}},
			"dalumn.se/el_dfest_alumni": {{Username: "marmed", Motivation: "Stay in touch"}},
		}},
		memberStore: &directoryMetadataStore{testMemberStore{metadata: map[string]database.EmailMemberMetadata{
			"alumni@example.org": {Name: "Alumna", Reason: "Public announcements"},
		}}},
	}
	lists := []model.List{{Name: "Alumni private", Domain: "dalumn.se", ID: "el_private", Private: true}, {Name: "Alumni public", Domain: "dalumn.se", ID: "el_public"}, {Name: "D-Festeriet alumni", Domain: "dalumn.se", ID: "el_dfest_alumni", Private: true}}
	rows, err := server.directoryMembers(t.Context(), lists)
	if err != nil {
		t.Fatal(err)
	}
	var martinRows int
	var magicFound bool
	for _, row := range rows {
		if row.Email == "marmed@kth.se" {
			martinRows++
			if len(row.Lists) != 3 || !strings.Contains(row.Motivations, "Alumni private: Organize a reunion") || !strings.Contains(row.Motivations, "D-Festeriet alumni: Stay in touch") {
				t.Fatalf("merged member = %#v", row)
			}
		}
		if row.Email == "alumni@example.org" {
			magicFound = row.Type == "magic-link" && row.Name == "Alumna"
		}
	}
	if martinRows != 1 || !magicFound {
		t.Fatalf("Martin rows = %d, Magic link classified = %t", martinRows, magicFound)
	}
	filters := url.Values{"q": {"REUNION"}, "list": {"dalumn.se/el_private"}, "type": {"sso"}}.Encode()
	for _, path := range []string{"/members", "/members.csv"} {
		request := httptest.NewRequest(http.MethodGet, path+"?"+filters, nil)
		request = request.WithContext(auth.ContextWithUser(request.Context(), systemAdminUser))
		response := httptest.NewRecorder()
		server.memberDirectory(response, request)
		if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("directory response = %d, %s", response.Code, response.Body.String())
		}
		if path == "/members.csv" {
			records, err := csv.NewReader(response.Body).ReadAll()
			if err != nil {
				t.Fatal(err)
			}
			if len(records) != 2 || records[1][0] != "Martin Median" || records[1][2] != "SSO" || !strings.Contains(records[1][3], "Alumni public") || !strings.Contains(records[1][4], "Stay in touch") || response.Header().Get("Content-Disposition") == "" {
				t.Fatalf("filtered CSV = %#v", records)
			}
		} else if !strings.Contains(response.Body.String(), "Martin Median") || strings.Contains(response.Body.String(), "Diana Datalog") || !strings.Contains(response.Body.String(), "/members.csv?") {
			t.Fatalf("filtered page = %s", response.Body.String())
		}
	}
	for _, direction := range []string{"asc", "desc"} {
		request := httptest.NewRequest(http.MethodGet, "/members.csv?sort=email&direction="+direction, nil)
		request = request.WithContext(auth.ContextWithUser(request.Context(), systemAdminUser))
		response := httptest.NewRecorder()
		server.memberDirectory(response, request)
		records, err := csv.NewReader(response.Body).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		if response.Code != http.StatusOK || len(records) < 3 {
			t.Fatalf("sorted CSV response = %d, rows = %d", response.Code, len(records))
		}
		for index := 2; index < len(records); index++ {
			comparison := strings.Compare(strings.ToLower(records[index-1][1]), strings.ToLower(records[index][1]))
			if direction == "asc" && comparison > 0 || direction == "desc" && comparison < 0 {
				t.Fatalf("CSV emails not sorted %s: %#v", direction, records)
			}
		}
	}
}

func TestSortDirectoryMembers(t *testing.T) {
	members := []directoryMember{
		{Name: "Bob", Email: "alpha@example.org", Type: "sso", Lists: []model.List{{Name: "Zebra"}}, Motivations: "Apple"},
		{Name: "Alice", Email: "zulu@example.org", Type: "email", Lists: []model.List{{Name: "Alpha"}}, Motivations: "Zebra"},
		{Name: "Cara", Email: "mid@example.org", Type: "magic-link", Lists: []model.List{{Name: "Middle"}}, Motivations: "Middle"},
	}
	for _, test := range []struct{ key, ascending, descending string }{
		{"name", "Alice,Bob,Cara", "Cara,Bob,Alice"},
		{"email", "Bob,Cara,Alice", "Alice,Cara,Bob"},
		{"type", "Alice,Cara,Bob", "Bob,Cara,Alice"},
		{"lists", "Alice,Cara,Bob", "Bob,Cara,Alice"},
		{"motivations", "Bob,Cara,Alice", "Alice,Cara,Bob"},
	} {
		for _, direction := range []string{"asc", "desc"} {
			t.Run(test.key+"/"+direction, func(t *testing.T) {
				rows := append([]directoryMember(nil), members...)
				sortDirectoryMembers(rows, test.key, direction)
				names := make([]string, 0, len(rows))
				for _, row := range rows {
					names = append(names, row.Name)
				}
				want := test.ascending
				if direction == "desc" {
					want = test.descending
				}
				if got := strings.Join(names, ","); got != want {
					t.Fatalf("order = %s, want %s", got, want)
				}
			})
		}
	}
}

func TestDirectoryCSVEscapesSpreadsheetFormulas(t *testing.T) {
	for _, value := range []string{"=HYPERLINK(\"https://example.org\")", "+formula", "-formula", "@formula", "  =formula", "\tformula", "\rformula", "\nformula"} {
		if csvSafe(value) != "'"+value {
			t.Errorf("unsafe export cell %q", value)
		}
	}
	for _, value := range []string{"", "Martin Median", "Alumni: reunion", "member@example.org"} {
		if csvSafe(value) != value {
			t.Errorf("safe export cell changed: %q", value)
		}
	}
}
