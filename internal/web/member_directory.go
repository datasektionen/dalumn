package web

import (
	"context"
	"encoding/csv"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"

	auth "github.com/datasektionen/GO-auth-yourself"
	"github.com/datasektionen/dalumn/internal/model"
)

type directoryMember struct {
	Name        string
	Email       string
	Type        string
	Lists       []model.List
	Motivations string
}

type directoryHeader struct {
	Key, Label, URL, Sort, NextDirection string
}

func (member directoryMember) TypeLabel() string {
	switch member.Type {
	case "sso":
		return "SSO"
	case "magic-link":
		return "Magic link"
	default:
		return "Email"
	}
}

func (s *Server) isSystemAdmin(ctx context.Context) bool {
	user, loggedIn := auth.FromContext(ctx)
	if !loggedIn || isEmailIdentity(ctx) || user.Username == "" {
		return false
	}
	for _, username := range s.systemAdmins {
		if strings.TrimSpace(username) == user.Username {
			return true
		}
	}
	return false
}

func (s *Server) memberDirectory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !s.isSystemAdmin(r.Context()) {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Only dAlumn system admins can access the member directory")
		return
	}
	lists, err := s.hive.Lists(r.Context(), false)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load mailing lists")
		return
	}
	privateLists, err := s.hive.Lists(r.Context(), true)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load mailing lists")
		return
	}
	lists = append(lists, privateLists...)
	sort.Slice(lists, func(left, right int) bool {
		return strings.ToLower(lists[left].Name) < strings.ToLower(lists[right].Name)
	})
	members, err := s.directoryMembers(r.Context(), lists)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Unable to load member directory")
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	listFilter := r.URL.Query().Get("list")
	typeFilter := r.URL.Query().Get("type")
	sortKey := r.URL.Query().Get("sort")
	switch sortKey {
	case "name", "email", "type", "lists", "motivations":
	default:
		sortKey = "name"
	}
	direction := "asc"
	if r.URL.Query().Get("direction") == "desc" {
		direction = "desc"
	}
	filtered := filterDirectoryMembers(members, query, listFilter, typeFilter)
	sortDirectoryMembers(filtered, sortKey, direction)
	if r.URL.Path == "/members.csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="dalumn-members.csv"`)
		writer := csv.NewWriter(w)
		_ = writer.Write([]string{"Name", "Email", "User type", "Mailing lists", "Motivations"})
		for _, member := range filtered {
			listNames := make([]string, 0, len(member.Lists))
			for _, list := range member.Lists {
				listNames = append(listNames, list.Name)
			}
			_ = writer.Write([]string{csvSafe(member.Name), csvSafe(member.Email), member.TypeLabel(), csvSafe(strings.Join(listNames, "; ")), csvSafe(member.Motivations)})
		}
		writer.Flush()
		return
	}
	filters := url.Values{"q": {query}, "list": {listFilter}, "type": {typeFilter}, "sort": {sortKey}, "direction": {direction}}
	exportURL := "/members.csv?" + filters.Encode()
	headers := []directoryHeader{
		{Key: "name", Label: "Name"}, {Key: "email", Label: "Email"},
		{Key: "type", Label: "User type"}, {Key: "lists", Label: "Mailing lists"},
		{Key: "motivations", Label: "Motivations"},
	}
	for index := range headers {
		header := &headers[index]
		header.Sort, header.NextDirection = "none", "asc"
		if header.Key == sortKey {
			header.Sort = "ascending"
			header.NextDirection = "desc"
			if direction == "desc" {
				header.Sort, header.NextDirection = "descending", "asc"
			}
		}
		filters.Set("sort", header.Key)
		filters.Set("direction", header.NextDirection)
		header.URL = "/members?" + filters.Encode()
	}
	s.render(w, r, "member_directory.gohtml", "Members", map[string]any{
		"Members": filtered, "Lists": lists, "Query": query,
		"ListFilter": listFilter, "TypeFilter": typeFilter,
		"ExportURL": exportURL, "Headers": headers, "SortKey": sortKey, "SortDirection": direction,
	})
}

func (s *Server) directoryMembers(ctx context.Context, lists []model.List) ([]directoryMember, error) {
	byIdentity := make(map[string]*directoryMember)
	for _, list := range lists {
		members, _, err := s.managerListData(ctx, list)
		if err != nil {
			return nil, fmt.Errorf("load directory memberships: %w", err)
		}
		seen := make(map[string]bool)
		for _, member := range members {
			identity := "email:" + strings.ToLower(strings.TrimSpace(member.Email))
			if member.Email == "" {
				identity = "sso:" + member.Username
			}
			row, exists := byIdentity[identity]
			if !exists {
				row = &directoryMember{Name: member.Name, Email: member.Email, Type: member.Type}
				byIdentity[identity] = row
			}
			if row.Name == "" || member.Type == "sso" && member.Name != "" {
				row.Name = member.Name
			}
			if member.Type == "sso" || member.Type == "magic-link" && row.Type == "email" {
				row.Type = member.Type
			}
			if !seen[identity] {
				row.Lists = append(row.Lists, list)
				seen[identity] = true
			}
			if member.Reason != "" {
				if row.Motivations != "" {
					row.Motivations += "\n"
				}
				row.Motivations += list.Name + ": " + member.Reason
			}
		}
	}
	rows := make([]directoryMember, 0, len(byIdentity))
	for _, row := range byIdentity {
		if row.Name == "" {
			row.Name = row.Email
		}
		rows = append(rows, *row)
	}
	sort.Slice(rows, func(left, right int) bool {
		leftName, rightName := strings.ToLower(rows[left].Name), strings.ToLower(rows[right].Name)
		if leftName != rightName {
			return leftName < rightName
		}
		return strings.ToLower(rows[left].Email) < strings.ToLower(rows[right].Email)
	})
	return rows, nil
}

func filterDirectoryMembers(members []directoryMember, query, listFilter, typeFilter string) []directoryMember {
	query = strings.ToLower(query)
	filtered := make([]directoryMember, 0, len(members))
	for _, member := range members {
		if typeFilter != "" && member.Type != typeFilter {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(member.Name), query) && !strings.Contains(strings.ToLower(member.Email), query) && !strings.Contains(strings.ToLower(member.Motivations), query) {
			continue
		}
		matchesList := listFilter == ""
		for _, list := range member.Lists {
			if list.Domain+"/"+list.ID == listFilter {
				matchesList = true
			}
		}
		if matchesList {
			filtered = append(filtered, member)
		}
	}
	return filtered
}

func sortDirectoryMembers(members []directoryMember, key, direction string) {
	value := func(member directoryMember) string {
		switch key {
		case "email":
			return strings.ToLower(member.Email)
		case "type":
			return strings.ToLower(member.TypeLabel())
		case "lists":
			names := make([]string, 0, len(member.Lists))
			for _, list := range member.Lists {
				names = append(names, strings.ToLower(list.Name))
			}
			return strings.Join(names, "; ")
		case "motivations":
			return strings.ToLower(member.Motivations)
		default:
			return strings.ToLower(member.Name)
		}
	}
	sort.SliceStable(members, func(left, right int) bool {
		comparison := strings.Compare(value(members[left]), value(members[right]))
		if direction == "desc" {
			return comparison > 0
		}
		return comparison < 0
	})
}

func csvSafe(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed != "" && strings.ContainsAny(trimmed[:1], "=+-@") || strings.HasPrefix(value, "\t") || strings.HasPrefix(value, "\r") || strings.HasPrefix(value, "\n") {
		return "'" + value
	}
	return value
}
