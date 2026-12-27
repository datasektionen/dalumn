package integrations

import (
	"context"
	"os"
	"testing"

	"github.com/datasektionen/dalumn/internal/model"
)

func TestHiveLiveListReads(t *testing.T) {
	if os.Getenv("HIVE_LIVE_TEST") != "1" {
		t.Skip("set HIVE_LIVE_TEST=1 to run live Hive read checks")
	}
	token := os.Getenv("HIVE_API_TOKEN")
	if token == "" {
		t.Fatal("HIVE_API_TOKEN is required when HIVE_LIVE_TEST=1")
	}

	baseURL := os.Getenv("HIVE_BASE_URL")
	if baseURL == "" {
		baseURL = "https://hive.datasektionen.se/api/v1"
	}
	client := NewHiveHTTP(baseURL, token)
	ctx := context.Background()

	listsByTag := make(map[string][]model.List, 2)
	for _, tag := range []struct {
		name    string
		private bool
	}{
		{name: "public"},
		{name: "private", private: true},
	} {
		lists, err := client.Lists(ctx, tag.private)
		if err != nil {
			t.Fatalf("load %s lists: %v", tag.name, err)
		}
		listsByTag[tag.name] = lists
	}

	for _, list := range []struct {
		tag string
		id  string
	}{
		{tag: "public", id: "public"},
		{tag: "private", id: "private"},
	} {
		t.Run(list.tag, func(t *testing.T) {
			var found bool
			for _, candidate := range listsByTag[list.tag] {
				if candidate.Domain == "dalumn.internal" && candidate.ID == list.id {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("group dalumn.internal/%s is missing from %s lists", list.id, list.tag)
			}

			t.Run("members", func(t *testing.T) {
				if _, err := client.Members(ctx, "dalumn.internal", list.id); err != nil {
					t.Errorf("load members: %v", err)
				}
			})
			t.Run("managers", func(t *testing.T) {
				if _, err := client.Managers(ctx, "dalumn.internal", list.id); err != nil {
					t.Errorf("load managers: %v", err)
				}
			})
			t.Run("external emails", func(t *testing.T) {
				if _, err := client.ExternalEmails(ctx, "dalumn.internal", list.id); err != nil {
					t.Errorf("load external emails: %v", err)
				}
			})
		})
	}
}
