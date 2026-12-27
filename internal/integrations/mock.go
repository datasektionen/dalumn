package integrations

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"

	"github.com/datasektionen/dalumn/internal/model"
)

type LocalMocks struct {
	Hive *MockHive
	SSO  *MockSSO
	Spam *MockSpam
}

func NewLocalMocks() LocalMocks {
	profiles := []model.Profile{
		{Username: "turetek", Email: "turetek@kth.se", Name: "Ture Teknolog", StartYear: "D-83"},
		{Username: "diadat", Email: "diadat@kth.se", Name: "Diana Datalog", StartYear: "D-83"},
		{Username: "marmed", Email: "marmed@kth.se", Name: "Martin Median", StartYear: "Me-02"},
		{Username: "doufis", Email: "doufis@kth.se", Name: "Douglas Fischer", StartYear: "D-22"},
		{Username: "niljal", Email: "niljal@example.org", Name: "Nils Jalm", StartYear: "D-12"},
		{Username: "mimivek", Email: "mimi.veks@example.org", Name: "Mimi Veks", StartYear: "D-12"},
		{Username: "sagaal", Email: "saga.al@example.org", Name: "Saga Alm", StartYear: "D-14"},
		{Username: "emilno", Email: "emil.no@example.org", Name: "Emil Nord", StartYear: "D-16"},
	}
	hive := &MockHive{
		lists: []model.List{
			{Name: "Alumni public", Description: "Open alumni announcements", ID: "el_public", Domain: "dalumn.se", TagContent: "jadu"},
			{Name: "Alumni private", Description: "A members-only alumni list", ID: "el_private", Domain: "dalumn.se", TagContent: "jadu", Private: true},
			{Name: "Alumni D-12", Description: "Updates and reunions for D-12 alumni", ID: "el_alumni_d12", Domain: "dalumn.se", TagContent: "jadu", Private: true},
			{Name: "D-Festeriet alumni", Description: "Former members of D-Festeriet", ID: "el_dfest_alumni", Domain: "dalumn.se", TagContent: "jadu", Private: true},
			{Name: "Mentorprogrammet", Description: "Coordination for alumni mentors", ID: "el_mentors", Domain: "dalumn.se", TagContent: "jadu", Private: true},
		},
		members: map[string][]string{
			"dalumn.se/el_public":       {"turetek", "diadat"},
			"dalumn.se/el_private":      {"marmed"},
			"dalumn.se/el_alumni_d12":   {"niljal", "mimivek"},
			"dalumn.se/el_dfest_alumni": {"sagaal"},
			"dalumn.se/el_mentors":      {"niljal"},
		},
		managers: map[string][]string{
			"dalumn.se/el_public":       {"turetek"},
			"dalumn.se/el_private":      {"turetek"},
			"dalumn.se/el_alumni_d12":   {"niljal"},
			"dalumn.se/el_dfest_alumni": {"turetek"},
			"dalumn.se/el_mentors":      {"emilno"},
		},
		emails: map[string][]string{
			"dalumn.se/el_public":       {"alumni@example.org"},
			"dalumn.se/el_alumni_d12":   {"d12@example.org"},
			"dalumn.se/el_dfest_alumni": {"festival@example.org"},
		},
	}
	return LocalMocks{
		Hive: hive,
		SSO:  &MockSSO{profiles: profiles},
		Spam: &MockSpam{},
	}
}

type MockHive struct {
	mu       sync.RWMutex
	lists    []model.List
	members  map[string][]string
	managers map[string][]string
	emails   map[string][]string
}

func (m *MockHive) Lists(_ context.Context, private bool) ([]model.List, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []model.List
	for _, list := range m.lists {
		if list.Private == private {
			result = append(result, list)
		}
	}
	return result, nil
}

func (m *MockHive) Memberships(_ context.Context, tag, username string) ([]model.ListKey, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []model.ListKey
	for _, list := range m.lists {
		if list.Private != (tag == "email-list-private") {
			continue
		}
		if slices.Contains(m.members[listKey(list.Domain, list.ID)], username) {
			result = append(result, model.ListKey{Domain: list.Domain, ID: list.ID})
		}
	}
	return result, nil
}

func (m *MockHive) Members(_ context.Context, domain, id string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return slices.Clone(m.members[listKey(domain, id)]), nil
}

func (m *MockHive) Managers(_ context.Context, domain, id string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return slices.Clone(m.managers[listKey(domain, id)]), nil
}

func (m *MockHive) AddMember(_ context.Context, domain, id, username string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := listKey(domain, id)
	if slices.Contains(m.members[key], username) {
		return errors.New("member already exists")
	}
	m.members[key] = append(m.members[key], username)
	return nil
}

func (m *MockHive) RemoveMember(_ context.Context, domain, id, username string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := listKey(domain, id)
	for index, member := range m.members[key] {
		if member == username {
			m.members[key] = slices.Delete(m.members[key], index, index+1)
			return nil
		}
	}
	return errors.New("member not found")
}

func (m *MockHive) ExternalEmails(_ context.Context, domain, id string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return slices.Clone(m.emails[listKey(domain, id)]), nil
}

func (m *MockHive) AddExternalEmail(_ context.Context, domain, id, email string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := listKey(domain, id)
	if slices.ContainsFunc(m.emails[key], func(existing string) bool { return strings.EqualFold(existing, email) }) {
		return errors.New("email already exists")
	}
	m.emails[key] = append(m.emails[key], email)
	return nil
}

func (m *MockHive) RemoveExternalEmail(_ context.Context, domain, id, email string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := listKey(domain, id)
	for index, existing := range m.emails[key] {
		if strings.EqualFold(existing, email) {
			m.emails[key] = slices.Delete(m.emails[key], index, index+1)
			return nil
		}
	}
	return errors.New("email not found")
}

func listKey(domain, id string) string { return domain + "/" + id }

type MockSSO struct {
	profiles []model.Profile
}

func (m *MockSSO) Lookup(_ context.Context, usernames []string) ([]model.Profile, error) {
	var result []model.Profile
	for _, profile := range m.profiles {
		if slices.Contains(usernames, profile.Username) {
			result = append(result, profile)
		}
	}
	return result, nil
}

type MockSpam struct {
	mu            sync.Mutex
	Notifications []model.Notification
}

func (m *MockSpam) Send(_ context.Context, notification model.Notification) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Notifications = append(m.Notifications, notification)
	return nil
}
