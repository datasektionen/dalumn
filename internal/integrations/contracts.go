package integrations

import (
	"context"

	"github.com/datasektionen/dalumn/internal/model"
)

type Hive interface {
	Lists(context.Context, bool) ([]model.List, error)
	Memberships(context.Context, string, string) ([]model.ListKey, error)
	Members(context.Context, string, string) ([]string, error)
	Managers(context.Context, string, string) ([]string, error)
	AddMember(context.Context, string, string, string) error
	RemoveMember(context.Context, string, string, string) error
	ExternalEmails(context.Context, string, string) ([]string, error)
	AddExternalEmail(context.Context, string, string, string) error
	RemoveExternalEmail(context.Context, string, string, string) error
}

type SSO interface {
	Lookup(context.Context, []string) ([]model.Profile, error)
}

type Spam interface {
	Send(context.Context, model.Notification) error
}
