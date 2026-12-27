package web

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/mail"
	"net/url"
	"slices"
	"sort"
	"strings"

	auth "github.com/datasektionen/GO-auth-yourself"
	"github.com/datasektionen/dalumn/internal/database"
	"github.com/datasektionen/dalumn/internal/integrations"
	"github.com/datasektionen/dalumn/internal/model"
)

type listView struct {
	List        model.List
	MemberCount int
	Managers    []model.Profile
	Member      bool
	IsManager   bool
	Pending     *model.Request
	Members     []model.Member
	Recipients  []string
}

type joinRequestRow struct {
	List           model.List
	Request        model.Request
	RequesterName  string
	RequesterEmail string
	UserType       string
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if s.db == nil || s.db.PingContext(r.Context()) != nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "The database is unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "services": map[string]string{"database": "ok"}})
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	publicLists, err := s.hive.Lists(r.Context(), false)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load public lists")
		return
	}
	privateLists, err := s.hive.Lists(r.Context(), true)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load private lists")
		return
	}
	lists := append(publicLists, privateLists...)
	views := make([]listView, 0, len(lists))
	user, loggedIn := auth.FromContext(r.Context())
	for _, list := range lists {
		members, err := s.hive.Members(r.Context(), list.Domain, list.ID)
		if err != nil {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load list members")
			return
		}
		emails, err := s.hive.ExternalEmails(r.Context(), list.Domain, list.ID)
		if err != nil {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load list members")
			return
		}
		managers, err := s.hive.Managers(r.Context(), list.Domain, list.ID)
		if err != nil {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load list admins")
			return
		}
		profiles, err := s.sso.Lookup(r.Context(), managers)
		if err != nil {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to resolve list admins")
			return
		}
		view := listView{List: list, MemberCount: len(members) + len(emails), Managers: profiles}
		if loggedIn {
			view.IsManager = !isEmailIdentity(r.Context()) && slices.Contains(managers, user.Username)
			view.Member, err = s.isMember(r.Context(), list, user)
			if err != nil {
				writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load membership state")
				return
			}
		}
		views = append(views, view)
	}
	sort.SliceStable(views, func(left, right int) bool {
		return strings.ToLower(views[left].List.Name) < strings.ToLower(views[right].List.Name)
	})
	var publicViews, privateViews []listView
	for _, view := range views {
		if view.List.Private {
			privateViews = append(privateViews, view)
		} else {
			publicViews = append(publicViews, view)
		}
	}
	s.render(w, r, "index.gohtml", "dAlumn", map[string]any{"PublicLists": publicViews, "PrivateLists": privateViews})
}

func (s *Server) listDetail(w http.ResponseWriter, r *http.Request) {
	list, err := s.findList(r.Context(), r.PathValue("domain"), r.PathValue("id"))
	if err != nil {
		s.writeLookupError(w, err)
		return
	}
	managers, err := s.hive.Managers(r.Context(), list.Domain, list.ID)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load list admins")
		return
	}
	profiles, err := s.sso.Lookup(r.Context(), managers)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to resolve list admins")
		return
	}
	view := listView{List: list, Managers: profiles}
	if user, loggedIn := auth.FromContext(r.Context()); loggedIn {
		view.IsManager = !isEmailIdentity(r.Context()) && slices.Contains(managers, user.Username)
		view.Member, err = s.isMember(r.Context(), list, user)
		if err != nil {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load membership state")
			return
		}
		if list.Private {
			request, err := s.requests.PendingForUser(r.Context(), identityKey(r.Context()), list.Domain, list.ID)
			if err == nil {
				view.Pending = &request
			} else if !errors.Is(err, database.ErrNotFound) {
				writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Unable to load request state")
				return
			}
		}
	}
	if view.IsManager {
		view.Members, view.Recipients, err = s.managerListData(r.Context(), list)
		if err != nil {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load list administration data")
			return
		}
		view.Members = includeManagers(view.Members, managers, profiles)
		sortMembers(view.Members)
	}
	s.render(w, r, "list.gohtml", list.Name, view)
}

func (s *Server) join(w http.ResponseWriter, r *http.Request) {
	list, err := s.findList(r.Context(), r.PathValue("domain"), r.PathValue("id"))
	if err != nil {
		s.writeLookupError(w, err)
		return
	}
	if list.Private {
		manager, _, err := s.managerFor(r.Context(), list, r)
		if err != nil {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to verify list-admin access")
			return
		}
		if manager {
			s.joinPrivateAsManager(w, r, list)
			return
		}
		s.createRequestForList(w, r, list)
		return
	}
	user, _ := auth.FromContext(r.Context())
	member, err := s.isMember(r.Context(), list, user)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to verify current list membership")
		return
	}
	if member {
		writeError(w, http.StatusConflict, "CONFLICT", "You are already a member of this list")
		return
	}
	if isEmailIdentity(r.Context()) {
		err = s.hive.AddExternalEmail(r.Context(), list.Domain, list.ID, user.Email)
	} else {
		err = s.hive.AddMember(r.Context(), list.Domain, list.ID, user.Username)
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to join the list")
		return
	}
	s.respond(w, r, http.StatusOK, map[string]string{"status": "member", "message": "You joined the public list"}, listPath(list))
}

func (s *Server) joinPrivateAsManager(w http.ResponseWriter, r *http.Request, list model.List) {
	user, _ := auth.FromContext(r.Context())
	if s.requests == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Join request storage is unavailable")
		return
	}
	pending, err := s.requests.PendingForUser(r.Context(), user.Username, list.Domain, list.ID)
	if err != nil && !errors.Is(err, database.ErrNotFound) {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Unable to load your join request")
		return
	}
	member, err := s.isMember(r.Context(), list, user)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to verify current list membership")
		return
	}
	if !member {
		if err := s.hive.AddMember(r.Context(), list.Domain, list.ID, user.Username); err != nil {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to join the private list")
			return
		}
	}
	if pending.ID != 0 {
		profiles, err := s.sso.Lookup(r.Context(), []string{user.Username})
		if err != nil || len(profiles) == 0 || !validEmail(profiles[0].Email) {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to resolve your email address")
			return
		}
		_, err = s.requests.Decide(r.Context(), pending.ID, user.Username, "approved", "", model.Notification{
			RequestID: pending.ID, To: profiles[0].Email,
			Subject: "Your dAlumn list request was approved",
			Body:    fmt.Sprintf("Your request to join %s was approved.", list.Name),
		})
		if err != nil {
			s.handleStoreError(w, err)
			return
		}
		s.ProcessNotifications(r.Context())
	}
	s.respond(w, r, http.StatusOK, map[string]string{
		"status": "member", "message": "You joined this private list as a list admin",
	}, listPath(list))
}

func (s *Server) leave(w http.ResponseWriter, r *http.Request) {
	if !leaveConfirmed(w, r) {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Confirm that you want to leave the list")
		return
	}
	list, err := s.findList(r.Context(), r.PathValue("domain"), r.PathValue("id"))
	if err != nil {
		s.writeLookupError(w, err)
		return
	}
	user, _ := auth.FromContext(r.Context())
	var removeErr error
	if isEmailIdentity(r.Context()) {
		removeErr = s.hive.RemoveExternalEmail(r.Context(), list.Domain, list.ID, user.Email)
	} else {
		removeErr = s.hive.RemoveMember(r.Context(), list.Domain, list.ID, user.Username)
	}
	if errors.Is(removeErr, integrations.ErrManagerMembership) {
		writeError(w, http.StatusConflict, "CONFLICT", "List admins must have their admin role removed in Hive to leave the list")
		return
	}
	if removeErr != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to leave the list")
		return
	}
	message := "You left the list and can join it again at any time"
	if list.Private {
		message = "You left the private list; submit a new request to rejoin"
	}
	s.respond(w, r, http.StatusOK, map[string]string{"status": "left", "message": message}, listPath(list))
}

func leaveConfirmed(w http.ResponseWriter, r *http.Request) bool {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		var payload struct {
			Confirmed bool `json:"confirmed"`
		}
		return decodeBody(w, r, &payload) == nil && payload.Confirmed
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		return false
	}
	value := r.FormValue("confirmed")
	return strings.EqualFold(value, "true") || value == "1" || strings.EqualFold(value, "on")
}

func (s *Server) members(w http.ResponseWriter, r *http.Request) {
	list, err := s.findList(r.Context(), r.PathValue("domain"), r.PathValue("id"))
	if err != nil {
		s.writeLookupError(w, err)
		return
	}
	if !s.requireManager(w, r, list) {
		return
	}
	http.Redirect(w, r, listPath(list)+"#members", http.StatusSeeOther)
}

func (s *Server) addEmail(w http.ResponseWriter, r *http.Request) {
	list, err := s.findList(r.Context(), r.PathValue("domain"), r.PathValue("id"))
	if err != nil {
		s.writeLookupError(w, err)
		return
	}
	if !s.requireManager(w, r, list) {
		return
	}
	var payload struct {
		Email  string `json:"email"`
		Name   string `json:"name"`
		Reason string `json:"reason"`
	}
	if err := decodeBody(w, r, &payload); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Provide an email address, name, and reason")
		return
	}
	name := strings.TrimSpace(payload.Name)
	reason := strings.TrimSpace(payload.Reason)
	if !validEmail(payload.Email) || len([]rune(name)) == 0 || len([]rune(name)) > 150 || len([]rune(reason)) < 3 || len([]rune(reason)) > 2000 {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Provide a valid email, name, and reason")
		return
	}
	if s.memberStore == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Member metadata storage is unavailable")
		return
	}
	email := strings.ToLower(strings.TrimSpace(payload.Email))
	if err := s.hive.AddExternalEmail(r.Context(), list.Domain, list.ID, email); err != nil {
		slog.Error("add Hive email member", "domain", list.Domain, "list", list.ID, "error", err)
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to add the email member")
		return
	}
	if err := s.memberStore.SetEmailMetadata(r.Context(), list.Domain, list.ID, email, name, reason); err != nil {
		if rollbackErr := s.hive.RemoveExternalEmail(r.Context(), list.Domain, list.ID, email); rollbackErr != nil {
			slog.Error("rollback Hive email member after metadata failure", "error", rollbackErr)
		}
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Unable to save email member details")
		return
	}
	s.respond(w, r, http.StatusCreated, map[string]string{"status": "added"}, listPath(list)+"#members")
}

func (s *Server) updateMemberReason(w http.ResponseWriter, r *http.Request) {
	list, err := s.findList(r.Context(), r.PathValue("domain"), r.PathValue("id"))
	if err != nil {
		s.writeLookupError(w, err)
		return
	}
	if !s.requireManager(w, r, list) {
		return
	}
	var payload struct {
		Reason string `json:"reason"`
	}
	if err := decodeBody(w, r, &payload); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Provide a reason between 3 and 2000 characters")
		return
	}
	reason := strings.TrimSpace(payload.Reason)
	if len([]rune(reason)) < 3 || len([]rune(reason)) > 2000 {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Provide a reason between 3 and 2000 characters")
		return
	}
	if s.memberStore == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Member reason storage is unavailable")
		return
	}
	memberKey := r.PathValue("member")
	if strings.HasPrefix(memberKey, "email:") {
		email := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(memberKey, "email:")))
		if !validEmail(email) {
			writeError(w, http.StatusBadRequest, "INVALID_MEMBER", "Invalid email member")
			return
		}
		memberKey = emailIdentityKey(email)
		members, err := s.hive.ExternalEmails(r.Context(), list.Domain, list.ID)
		if err != nil {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to verify current list membership")
			return
		}
		if !slices.ContainsFunc(members, func(existing string) bool { return strings.EqualFold(existing, email) }) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Member not found")
			return
		}
	} else {
		members, err := s.hive.Members(r.Context(), list.Domain, list.ID)
		if err != nil {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to verify current list membership")
			return
		}
		if !slices.Contains(members, memberKey) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Member not found")
			return
		}
	}
	allowed, err := s.memberStore.CanEditReason(r.Context(), list.Domain, list.ID, memberKey)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Unable to verify member reason eligibility")
		return
	}
	if !allowed {
		writeError(w, http.StatusConflict, "CONFLICT", "Only accepted members or email members with saved details can have their reason edited")
		return
	}
	updated, err := s.requests.UpdateApprovedMotivation(r.Context(), list.Domain, list.ID, memberKey, reason)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Unable to save member reason")
		return
	}
	if !updated {
		if !strings.HasPrefix(memberKey, "email:") {
			writeError(w, http.StatusConflict, "CONFLICT", "Only accepted members can have their reason edited")
			return
		}
		if err := s.memberStore.SetEmailReason(r.Context(), list.Domain, list.ID, strings.TrimPrefix(memberKey, "email:"), reason); err != nil {
			writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Unable to save member reason")
			return
		}
	}
	s.respond(w, r, http.StatusOK, map[string]string{"status": "updated"}, listPath(list)+"#members")
}

func (s *Server) removeMember(w http.ResponseWriter, r *http.Request) {
	list, err := s.findList(r.Context(), r.PathValue("domain"), r.PathValue("id"))
	if err != nil {
		s.writeLookupError(w, err)
		return
	}
	if !s.requireManager(w, r, list) {
		return
	}
	member := r.PathValue("member")
	if strings.HasPrefix(member, "email:") {
		err = s.hive.RemoveExternalEmail(r.Context(), list.Domain, list.ID, strings.TrimPrefix(member, "email:"))
	} else {
		err = s.hive.RemoveMember(r.Context(), list.Domain, list.ID, member)
	}
	if errors.Is(err, integrations.ErrManagerMembership) {
		writeError(w, http.StatusConflict, "CONFLICT", "List admins must have their admin role removed in Hive")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to remove the member")
		return
	}
	s.respond(w, r, http.StatusOK, map[string]string{"status": "removed"}, listPath(list)+"#members")
}

func (s *Server) listRequests(w http.ResponseWriter, r *http.Request) {
	list, err := s.findList(r.Context(), r.PathValue("domain"), r.PathValue("id"))
	if err != nil {
		s.writeLookupError(w, err)
		return
	}
	if !list.Private {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Private-list requests do not exist for public lists")
		return
	}
	if !s.requireManager(w, r, list) {
		return
	}
	http.Redirect(w, r, "/requests", http.StatusSeeOther)
}

func (s *Server) joinRequests(w http.ResponseWriter, r *http.Request) {
	user, loggedIn := auth.FromContext(r.Context())
	if !loggedIn || isEmailIdentity(r.Context()) {
		http.Error(w, "Only SSO list admins can review join requests", http.StatusForbidden)
		return
	}
	if s.requests == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Join request storage is unavailable")
		return
	}
	lists, err := s.hive.Lists(r.Context(), true)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load private lists")
		return
	}
	var rows []joinRequestRow
	var usernames []string
	seenUsernames := make(map[string]struct{})
	for _, list := range lists {
		managers, err := s.hive.Managers(r.Context(), list.Domain, list.ID)
		if err != nil {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to verify list-admin access")
			return
		}
		if !slices.Contains(managers, user.Username) {
			continue
		}
		requests, err := s.requests.PendingForList(r.Context(), list.Domain, list.ID)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Unable to load join requests")
			return
		}
		var othersPending []model.Request
		for _, request := range requests {
			if request.Username != user.Username {
				othersPending = append(othersPending, request)
			}
		}
		for _, request := range othersPending {
			rows = append(rows, joinRequestRow{List: list, Request: request})
			if request.Email == "" {
				if _, exists := seenUsernames[request.Username]; !exists {
					seenUsernames[request.Username] = struct{}{}
					usernames = append(usernames, request.Username)
				}
			}
		}
	}
	profiles, err := s.sso.Lookup(r.Context(), usernames)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to resolve requester profiles")
		return
	}
	profilesByUsername := make(map[string]model.Profile, len(profiles))
	for _, profile := range profiles {
		profilesByUsername[profile.Username] = profile
	}
	for index := range rows {
		row := &rows[index]
		if row.Request.Email != "" {
			row.RequesterName = row.Request.Email
			row.RequesterEmail = row.Request.Email
			row.UserType = "Magic link"
			continue
		}
		row.RequesterName = row.Request.Username
		row.UserType = "SSO"
		if profile, exists := profilesByUsername[row.Request.Username]; exists {
			row.RequesterName = profile.Name
			row.RequesterEmail = profile.Email
		}
	}
	sort.SliceStable(rows, func(left, right int) bool {
		leftList := strings.ToLower(rows[left].List.Name)
		rightList := strings.ToLower(rows[right].List.Name)
		if leftList != rightList {
			return leftList < rightList
		}
		return strings.ToLower(rows[left].RequesterName) < strings.ToLower(rows[right].RequesterName)
	})
	s.render(w, r, "join_requests.gohtml", "Join requests", map[string]any{"Requests": rows})
}

func (s *Server) createRequest(w http.ResponseWriter, r *http.Request) {
	list, err := s.findList(r.Context(), r.PathValue("domain"), r.PathValue("id"))
	if err != nil {
		s.writeLookupError(w, err)
		return
	}
	if !list.Private {
		writeError(w, http.StatusConflict, "CONFLICT", "Public lists do not use join requests")
		return
	}
	s.createRequestForList(w, r, list)
}

func (s *Server) createRequestForList(w http.ResponseWriter, r *http.Request, list model.List) {
	var payload struct {
		Motivation string `json:"motivation"`
	}
	if err := decodeBody(w, r, &payload); err != nil || !validMotivation(payload.Motivation) {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Motivation must be between 3 and 2000 characters")
		return
	}
	user, _ := auth.FromContext(r.Context())
	member, err := s.isMember(r.Context(), list, user)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to verify current list membership")
		return
	}
	if member {
		writeError(w, http.StatusConflict, "CONFLICT", "You are already a member of this list")
		return
	}
	request, err := s.requests.Create(r.Context(), model.Request{
		Username: identityKey(r.Context()), GroupDomain: list.Domain, GroupID: list.ID, Motivation: strings.TrimSpace(payload.Motivation),
	})
	if err != nil {
		s.handleStoreError(w, err)
		return
	}
	s.respond(w, r, http.StatusCreated, request, listPath(list)+"#membership")
}

func (s *Server) updateRequest(w http.ResponseWriter, r *http.Request) {
	id, ok := parseRequestID(w, r)
	if !ok {
		return
	}
	var payload struct {
		Motivation string `json:"motivation"`
	}
	if err := decodeBody(w, r, &payload); err != nil || !validMotivation(payload.Motivation) {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Motivation must be between 3 and 2000 characters")
		return
	}
	request, err := s.requests.UpdateMotivation(r.Context(), id, identityKey(r.Context()), strings.TrimSpace(payload.Motivation))
	if err != nil {
		s.handleStoreError(w, err)
		return
	}
	s.respond(w, r, http.StatusOK, request, "/lists/"+url.PathEscape(request.GroupDomain)+"/"+url.PathEscape(request.GroupID)+"#membership")
}

func (s *Server) cancelRequest(w http.ResponseWriter, r *http.Request) {
	id, ok := parseRequestID(w, r)
	if !ok {
		return
	}
	request, err := s.requests.Cancel(r.Context(), id, identityKey(r.Context()))
	if err != nil {
		s.handleStoreError(w, err)
		return
	}
	s.respond(w, r, http.StatusOK, request, "/lists/"+url.PathEscape(request.GroupDomain)+"/"+url.PathEscape(request.GroupID)+"#membership")
}

func (s *Server) approveRequest(w http.ResponseWriter, r *http.Request) {
	s.decideRequest(w, r, "approved", "")
}

func (s *Server) denyRequest(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Reason string `json:"reason"`
	}
	if err := decodeBody(w, r, &payload); err != nil || len([]rune(strings.TrimSpace(payload.Reason))) < 3 || len([]rune(payload.Reason)) > 2000 {
		writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "A denial reason between 3 and 2000 characters is required")
		return
	}
	s.decideRequest(w, r, "denied", strings.TrimSpace(payload.Reason))
}

func (s *Server) decideRequest(w http.ResponseWriter, r *http.Request, decision, reason string) {
	id, ok := parseRequestID(w, r)
	if !ok {
		return
	}
	request, err := s.requests.Get(r.Context(), id)
	if err != nil {
		s.handleStoreError(w, err)
		return
	}
	list, err := s.findList(r.Context(), request.GroupDomain, request.GroupID)
	if err != nil {
		s.writeLookupError(w, err)
		return
	}
	user, _ := auth.FromContext(r.Context())
	manager, _, err := s.managerFor(r.Context(), list, r)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to verify list-admin access")
		return
	}
	if !manager {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Only a Hive list manager can decide requests")
		return
	}
	if request.Username == user.Username {
		writeError(w, http.StatusConflict, "CONFLICT", "List admins join directly instead of approving their own request")
		return
	}
	requesterEmail := request.Email
	if requesterEmail == "" {
		profiles, err := s.sso.Lookup(r.Context(), []string{request.Username})
		if err != nil || len(profiles) == 0 || !validEmail(profiles[0].Email) {
			writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to resolve the requester's email address")
			return
		}
		requesterEmail = profiles[0].Email
	}
	if decision == "approved" {
		if request.Email != "" {
			emails, err := s.hive.ExternalEmails(r.Context(), list.Domain, list.ID)
			if err != nil {
				writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to verify current list membership")
				return
			}
			if !slices.ContainsFunc(emails, func(email string) bool { return strings.EqualFold(email, request.Email) }) {
				if err := s.hive.AddExternalEmail(r.Context(), list.Domain, list.ID, request.Email); err != nil {
					writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to add the requester to Hive")
					return
				}
			}
		} else {
			members, err := s.hive.Members(r.Context(), list.Domain, list.ID)
			if err != nil {
				writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to verify current list membership")
				return
			}
			if !slices.Contains(members, request.Username) {
				if err := s.hive.AddMember(r.Context(), list.Domain, list.ID, request.Username); err != nil {
					writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to add the requester to Hive")
					return
				}
			}
		}
	}
	subject := "Your dAlumn list request was approved"
	body := fmt.Sprintf("Your request to join %s was approved.", list.Name)
	if decision == "denied" {
		subject = "Your dAlumn list request was denied"
		body = fmt.Sprintf("Your request to join %s was denied. Reason: %s", list.Name, reason)
	}
	updated, err := s.requests.Decide(r.Context(), id, user.Username, decision, reason, model.Notification{
		RequestID: id, To: requesterEmail, Subject: subject, Body: body,
	})
	if err != nil {
		s.handleStoreError(w, err)
		return
	}
	s.ProcessNotifications(r.Context())
	s.respond(w, r, http.StatusOK, updated, "/requests")
}

func (s *Server) recipients(w http.ResponseWriter, r *http.Request) {
	list, err := s.findList(r.Context(), r.PathValue("domain"), r.PathValue("id"))
	if err != nil {
		s.writeLookupError(w, err)
		return
	}
	if !s.requireManager(w, r, list) {
		return
	}
	http.Redirect(w, r, listPath(list)+"#recipients", http.StatusSeeOther)
}

func (s *Server) recipientsCSV(w http.ResponseWriter, r *http.Request) {
	list, emails, ok := s.loadRecipients(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+safeFilename(list.ID)+`.csv"`)
	w.WriteHeader(http.StatusOK)
	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"email"})
	for _, email := range emails {
		_ = writer.Write([]string{email})
	}
	writer.Flush()
}

func (s *Server) loadRecipients(w http.ResponseWriter, r *http.Request) (model.List, []string, bool) {
	list, err := s.findList(r.Context(), r.PathValue("domain"), r.PathValue("id"))
	if err != nil {
		s.writeLookupError(w, err)
		return model.List{}, nil, false
	}
	if !s.requireManager(w, r, list) {
		return model.List{}, nil, false
	}
	usernames, err := s.hive.Members(r.Context(), list.Domain, list.ID)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load list members")
		return model.List{}, nil, false
	}
	profiles, err := s.sso.Lookup(r.Context(), usernames)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to resolve list recipients")
		return model.List{}, nil, false
	}
	plain, err := s.hive.ExternalEmails(r.Context(), list.Domain, list.ID)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load plain-email recipients")
		return model.List{}, nil, false
	}
	seen := make(map[string]struct{}, len(profiles)+len(plain))
	var emails []string
	for _, profile := range profiles {
		appendUniqueEmail(&emails, seen, profile.Email)
	}
	for _, email := range plain {
		appendUniqueEmail(&emails, seen, email)
	}
	sort.Strings(emails)
	return list, emails, true
}

func appendUniqueEmail(emails *[]string, seen map[string]struct{}, email string) {
	address := strings.TrimSpace(email)
	key := strings.ToLower(address)
	if key == "" {
		return
	}
	if _, exists := seen[key]; exists {
		return
	}
	seen[key] = struct{}{}
	*emails = append(*emails, address)
}

func (s *Server) findList(ctx context.Context, domain, id string) (model.List, error) {
	for _, private := range []bool{false, true} {
		lists, err := s.hive.Lists(ctx, private)
		if err != nil {
			return model.List{}, err
		}
		for _, list := range lists {
			if list.Domain == domain && list.ID == id {
				list.Private = private
				return list, nil
			}
		}
	}
	return model.List{}, database.ErrNotFound
}

func (s *Server) managerListData(ctx context.Context, list model.List) ([]model.Member, []string, error) {
	usernames, err := s.hive.Members(ctx, list.Domain, list.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("load list members: %w", err)
	}
	profiles, err := s.sso.Lookup(ctx, usernames)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve list members: %w", err)
	}
	plainEmails, err := s.hive.ExternalEmails(ctx, list.Domain, list.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("load plain-email members: %w", err)
	}
	reasons := make(map[string]string)
	if list.Private {
		approvedRequests, err := s.requests.ApprovedForList(ctx, list.Domain, list.ID)
		if err != nil {
			return nil, nil, fmt.Errorf("load approved request history: %w", err)
		}
		reasons = approvedRequestReasons(approvedRequests)
	}
	magicEmails := make(map[string]struct{})
	emailMetadata := make(map[string]database.EmailMemberMetadata)
	if s.memberStore != nil {
		magicEmails, err = s.memberStore.MagicLinkEmails(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("load magic-link member identities: %w", err)
		}
		emailMetadata, err = s.memberStore.EmailMetadata(ctx, list.Domain, list.ID)
		if err != nil {
			return nil, nil, fmt.Errorf("load member metadata: %w", err)
		}
	}
	var members []model.Member
	seen := make(map[string]struct{}, len(profiles)+len(plainEmails))
	var recipients []string
	for _, profile := range profiles {
		reason := reasons[profile.Username]
		member := model.Member{
			Username: profile.Username, Email: profile.Email, Name: profile.Name,
			Type: "sso", Reason: reason, Removable: true, ReasonEditable: reason != "",
		}
		members = append(members, member)
		appendUniqueEmail(&recipients, seen, profile.Email)
	}
	for _, email := range plainEmails {
		normalizedEmail := strings.ToLower(strings.TrimSpace(email))
		member := externalMember(normalizedEmail, magicEmails, emailMetadata, reasons)
		members = append(members, member)
		appendUniqueEmail(&recipients, seen, email)
	}
	sort.Strings(recipients)
	return members, recipients, nil
}

func includeManagers(members []model.Member, managers []string, profiles []model.Profile) []model.Member {
	profilesByUsername := make(map[string]model.Profile, len(profiles))
	for _, profile := range profiles {
		profilesByUsername[profile.Username] = profile
	}
	for index := range members {
		member := &members[index]
		for _, username := range managers {
			profile, hasProfile := profilesByUsername[username]
			if member.Type == "sso" && member.Username == username || hasProfile && (member.Type == "email" || member.Type == "magic-link") && strings.EqualFold(member.Email, profile.Email) {
				member.Admin = true
				break
			}
		}
	}
	for _, username := range managers {
		profile, hasProfile := profilesByUsername[username]
		if !hasProfile {
			continue
		}
		if slices.ContainsFunc(members, func(member model.Member) bool {
			return member.Type == "sso" && member.Username == username || (member.Type == "email" || member.Type == "magic-link") && strings.EqualFold(member.Email, profile.Email)
		}) {
			continue
		}
		members = append(members, model.Member{
			Username: profile.Username, Email: profile.Email, Name: profile.Name,
			Type: "admin", Admin: true, Reason: "Hive list administrator",
		})
	}
	return members
}

func sortMembers(members []model.Member) {
	typeOrder := map[string]int{"sso": 1, "magic-link": 2, "email": 3, "admin": 0}
	sort.SliceStable(members, func(left, right int) bool {
		leftOrder, rightOrder := typeOrder[members[left].Type], typeOrder[members[right].Type]
		if members[left].Admin {
			leftOrder = 0
		}
		if members[right].Admin {
			rightOrder = 0
		}
		if leftOrder != rightOrder {
			return leftOrder < rightOrder
		}
		leftName := memberSortName(members[left])
		rightName := memberSortName(members[right])
		return leftName < rightName
	})
}

func memberSortName(member model.Member) string {
	name := member.Name
	if name == "" {
		name = member.Email
	}
	if name == "" {
		name = member.Username
	}
	return strings.ToLower(strings.TrimSpace(name))
}

func externalMember(email string, magicEmails map[string]struct{}, metadata map[string]database.EmailMemberMetadata, requestReasons map[string]string) model.Member {
	email = strings.ToLower(strings.TrimSpace(email))
	details := metadata[email]
	reason := requestReasons[emailIdentityKey(email)]
	if reason == "" {
		reason = details.Reason
	}
	name := details.Name
	if name == "" {
		name = email
	}
	memberType := "email"
	if _, ok := magicEmails[email]; ok {
		memberType = "magic-link"
	}
	return model.Member{
		Email: email, Name: name, Type: memberType, Reason: reason,
		Removable: true, ReasonEditable: reason != "",
	}
}

func approvedRequestReasons(requests []model.Request) map[string]string {
	reasons := make(map[string]string, len(requests))
	for _, request := range requests {
		if _, exists := reasons[request.Username]; !exists {
			reasons[request.Username] = request.Motivation
		}
	}
	return reasons
}

func emailIdentityKey(email string) string {
	return "email:" + strings.ToLower(strings.TrimSpace(email))
}

func (s *Server) isMember(ctx context.Context, list model.List, user auth.User) (bool, error) {
	if isEmailIdentity(ctx) {
		emails, err := s.hive.ExternalEmails(ctx, list.Domain, list.ID)
		if err != nil {
			return false, err
		}
		return slices.ContainsFunc(emails, func(email string) bool {
			return strings.EqualFold(strings.TrimSpace(email), user.Email)
		}), nil
	}
	tag := "email-list-public"
	if list.Private {
		tag = "email-list-private"
	}
	memberships, err := s.hive.Memberships(ctx, tag, user.Username)
	if err != nil {
		return false, err
	}
	return slices.Contains(memberships, model.ListKey{Domain: list.Domain, ID: list.ID}), nil
}

func (s *Server) writeLookupError(w http.ResponseWriter, err error) {
	if errors.Is(err, database.ErrNotFound) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "The list was not found")
		return
	}
	writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to load the list")
}

func (s *Server) managerFor(ctx context.Context, list model.List, r *http.Request) (bool, []model.Profile, error) {
	managers, err := s.hive.Managers(ctx, list.Domain, list.ID)
	if err != nil {
		return false, nil, err
	}
	profiles, err := s.sso.Lookup(ctx, managers)
	if err != nil {
		return false, nil, err
	}
	user, loggedIn := auth.FromContext(r.Context())
	return loggedIn && !isEmailIdentity(r.Context()) && slices.Contains(managers, user.Username), profiles, nil
}

func (s *Server) requireManager(w http.ResponseWriter, r *http.Request, list model.List) bool {
	manager, _, err := s.managerFor(r.Context(), list, r)
	if err != nil {
		writeError(w, http.StatusBadGateway, "UPSTREAM_ERROR", "Unable to verify list-admin access")
		return false
	}
	if !manager {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Only a Hive list manager can administer this list")
		return false
	}
	return true
}

func validEmail(value string) bool {
	address, err := mail.ParseAddress(strings.TrimSpace(value))
	return err == nil && address.Address == strings.TrimSpace(value) && strings.Contains(address.Address, "@")
}

func safeFilename(value string) string {
	value = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, value)
	return strings.Trim(value, "-")
}
