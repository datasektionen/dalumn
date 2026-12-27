package integrations

import (
	"context"
	"slices"
	"testing"

	"github.com/datasektionen/dalumn/internal/model"
)

func TestLocalMockHiveMembershipMutations(t *testing.T) {
	mocks := NewLocalMocks()
	ctx := context.Background()

	if err := mocks.Hive.AddMember(ctx, "dalumn.se", "el_public", "marmed"); err != nil {
		t.Fatalf("AddMember() error = %v", err)
	}
	members, err := mocks.Hive.Members(ctx, "dalumn.se", "el_public")
	if err != nil {
		t.Fatalf("Members() error = %v", err)
	}
	if !slices.Contains(members, "marmed") {
		t.Fatalf("Members() = %#v, missing marmed", members)
	}
	if err := mocks.Hive.RemoveMember(ctx, "dalumn.se", "el_public", "marmed"); err != nil {
		t.Fatalf("RemoveMember() error = %v", err)
	}
	members, err = mocks.Hive.Members(ctx, "dalumn.se", "el_public")
	if err != nil {
		t.Fatalf("Members() error = %v", err)
	}
	if slices.Contains(members, "marmed") {
		t.Fatalf("Members() = %#v, still contains marmed", members)
	}
}

func TestLocalMocksContainPrivateListVariety(t *testing.T) {
	mocks := NewLocalMocks()
	lists, err := mocks.Hive.Lists(context.Background(), true)
	if err != nil {
		t.Fatalf("Lists() error = %v", err)
	}
	if len(lists) != 4 {
		t.Fatalf("private lists = %d, want 4", len(lists))
	}
	for _, list := range lists {
		managers, err := mocks.Hive.Managers(context.Background(), list.Domain, list.ID)
		if err != nil || len(managers) == 0 {
			t.Errorf("Managers(%s) = %#v, error = %v", list.ID, managers, err)
		}
		members, err := mocks.Hive.Members(context.Background(), list.Domain, list.ID)
		if err != nil {
			t.Errorf("Members(%s) error = %v", list.ID, err)
			continue
		}
		profiles, err := mocks.SSO.Lookup(context.Background(), members)
		if err != nil || len(profiles) != len(members) {
			t.Errorf("SSO profiles for %s = %d, members = %d, error = %v", list.ID, len(profiles), len(members), err)
		}
	}
}

func TestLocalMockSpamCapturesNotifications(t *testing.T) {
	mocks := NewLocalMocks()
	message := model.Notification{RequestID: 8, To: "requester@example.org", Subject: "Approved", Body: "Request approved"}
	if err := mocks.Spam.Send(context.Background(), message); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if len(mocks.Spam.Notifications) != 1 || mocks.Spam.Notifications[0] != message {
		t.Fatalf("captured notifications = %#v, want %#v", mocks.Spam.Notifications, message)
	}
}
