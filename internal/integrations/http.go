package integrations

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/datasektionen/dalumn/internal/model"
)

type HTTPClients struct {
	Hive Hive
	SSO  SSO
	Spam Spam
}

func NewHTTPClients(hiveURL, hiveToken, ssoURL, spamURL, spamKey string) HTTPClients {
	client := &http.Client{Timeout: 10 * time.Second}
	return HTTPClients{
		Hive: NewHiveHTTP(hiveURL, hiveToken),
		SSO:  &SSOHTTP{baseURL: strings.TrimRight(ssoURL, "/"), client: client},
		Spam: &SpamHTTP{baseURL: strings.TrimRight(spamURL, "/"), key: spamKey, client: client},
	}
}

const externalEmailTag = "external-email-user"

var ErrManagerMembership = errors.New("hive: list-admin membership must be changed in Hive")

type HiveHTTP struct {
	baseURL string
	token   string
	client  *http.Client
	now     func() time.Time
}

func NewHiveHTTP(baseURL, token string) *HiveHTTP {
	return &HiveHTTP{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		client:  &http.Client{Timeout: 10 * time.Second},
		now:     time.Now,
	}
}

type hiveDetailedMember struct {
	ID       *string `json:"id"`
	Username string  `json:"username"`
	Manager  bool    `json:"manager"`
}

func (c *HiveHTTP) Lists(ctx context.Context, private bool) ([]model.List, error) {
	tag := "email-list-public"
	if private {
		tag = "email-list-private"
	}
	var lists []model.List
	err := c.request(ctx, http.MethodGet, "/tagged/"+tag+"/groups?description=true", nil, &lists)
	for i := range lists {
		lists[i].Private = private
	}
	return lists, err
}

func (c *HiveHTTP) Memberships(ctx context.Context, tag, username string) ([]model.ListKey, error) {
	var memberships []model.ListKey
	err := c.request(ctx, http.MethodGet, "/tagged/"+url.PathEscape(tag)+"/memberships/"+url.PathEscape(username), nil, &memberships)
	return memberships, err
}

func (c *HiveHTTP) Members(ctx context.Context, domain, id string) ([]string, error) {
	var members []string
	err := c.request(ctx, http.MethodGet, groupPath(domain, id)+"/members", nil, &members)
	return members, err
}

func (c *HiveHTTP) memberDetails(ctx context.Context, domain, id string) ([]hiveDetailedMember, error) {
	var members []hiveDetailedMember
	err := c.request(ctx, http.MethodGet, groupPath(domain, id)+"/members/details", nil, &members)
	return members, err
}

func (c *HiveHTTP) Managers(ctx context.Context, domain, id string) ([]string, error) {
	members, err := c.memberDetails(ctx, domain, id)
	if err != nil {
		return nil, err
	}
	var managers []string
	for _, member := range members {
		if member.Manager && !slices.Contains(managers, member.Username) {
			managers = append(managers, member.Username)
		}
	}
	return managers, nil
}

func (c *HiveHTTP) AddMember(ctx context.Context, domain, id, username string) error {
	today := c.now()
	body := map[string]any{
		"username": username,
		"manager":  false,
		"from":     today.Format(time.DateOnly),
		"until":    today.AddDate(100, 0, 0).Format(time.DateOnly),
	}
	return c.request(ctx, http.MethodPost, groupPath(domain, id)+"/members", body, nil)
}

func (c *HiveHTTP) RemoveMember(ctx context.Context, domain, id, username string) error {
	members, err := c.memberDetails(ctx, domain, id)
	if err != nil {
		return err
	}
	removed, managerOnly := false, false
	for _, member := range members {
		if member.Username != username || member.ID == nil {
			continue
		}
		if member.Manager {
			managerOnly = true
			continue
		}
		if err := c.request(ctx, http.MethodDelete, groupPath(domain, id)+"/members/"+url.PathEscape(*member.ID), nil, nil); err != nil {
			return err
		}
		removed = true
	}
	if !removed && managerOnly {
		return ErrManagerMembership
	}
	if !removed {
		return fmt.Errorf("hive: %s has no direct membership in %s/%s", username, domain, id)
	}
	return nil
}

func (c *HiveHTTP) ExternalEmails(ctx context.Context, domain, id string) ([]string, error) {
	var emails []string
	err := c.request(ctx, http.MethodGet, groupPath(domain, id)+"/tag/"+externalEmailTag, nil, &emails)
	return emails, err
}

func (c *HiveHTTP) AddExternalEmail(ctx context.Context, domain, id, email string) error {
	return c.request(ctx, http.MethodPost, groupPath(domain, id)+"/tag", map[string]string{"tag": externalEmailTag, "content": email}, nil)
}

func (c *HiveHTTP) RemoveExternalEmail(ctx context.Context, domain, id, email string) error {
	return c.request(ctx, http.MethodDelete, groupPath(domain, id)+"/tag/"+externalEmailTag+"/content/"+url.PathEscape(email), nil, nil)
}

func groupPath(domain, id string) string {
	return "/group/" + url.PathEscape(domain) + "/" + url.PathEscape(id)
}

type HiveError struct {
	Method string
	Path   string
	Status int
	Key    string
}

func (e *HiveError) Error() string {
	return fmt.Sprintf("hive %s %s returned %d %s", e.Method, e.Path, e.Status, e.Key)
}

func (c *HiveHTTP) request(ctx context.Context, method, path string, body, result any) error {
	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
		payload = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, payload)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("call hive %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		var payload struct {
			Info struct {
				Key string `json:"key"`
			} `json:"info"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&payload)
		return &HiveError{Method: method, Path: path, Status: resp.StatusCode, Key: payload.Info.Key}
	}
	if result == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("decode hive response from %s: %w", path, err)
	}
	return nil
}

type SSOHTTP struct {
	baseURL string
	client  *http.Client
}

// ssoLookupBatch bounds the number of usernames per request to keep the
// query string a reasonable length.
const ssoLookupBatch = 100

type ssoUser struct {
	KTHID      string `json:"kthid"`
	Email      string `json:"email"`
	FirstName  string `json:"firstName"`
	FamilyName string `json:"familyName"`
	YearTag    string `json:"yearTag"`
}

// Lookup uses SSO's internal GET /api/users API. Unknown usernames are skipped.
func (c *SSOHTTP) Lookup(ctx context.Context, usernames []string) ([]model.Profile, error) {
	var unique []string
	for _, username := range usernames {
		if username != "" && !slices.Contains(unique, username) {
			unique = append(unique, username)
		}
	}
	profiles := make([]model.Profile, 0, len(unique))
	for batch := range slices.Chunk(unique, ssoLookupBatch) {
		query := url.Values{"format": {"map"}, "u": batch}
		var users map[string]ssoUser
		if err := requestJSON(ctx, c.client, c.baseURL+"/api/users?"+query.Encode(), http.MethodGet, nil, &users); err != nil {
			return nil, err
		}
		for _, username := range batch {
			user, ok := users[username]
			if !ok {
				continue
			}
			profiles = append(profiles, model.Profile{
				Username:  user.KTHID,
				Email:     user.Email,
				Name:      strings.TrimSpace(user.FirstName + " " + user.FamilyName),
				StartYear: user.YearTag,
			})
		}
	}
	return profiles, nil
}

const spamSender = "dalumn-no-reply@datasektionen.se"

type SpamHTTP struct {
	baseURL string
	key     string
	client  *http.Client
}

// Send uses Spam's legacy sendmail API, the same one cashflow, tiki and harmony use.
func (c *SpamHTTP) Send(ctx context.Context, notification model.Notification) error {
	body := map[string]string{
		"from":    spamSender,
		"to":      notification.To,
		"subject": notification.Subject,
		"content": notification.Body,
		"key":     c.key,
	}
	return requestJSON(ctx, c.client, c.baseURL+"/api/legacy/sendmail", http.MethodPost, body, nil)
}

func requestJSON(ctx context.Context, client *http.Client, target, method string, body, result any) error {
	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
		payload = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, payload)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("call %s: %w", target, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("call %s returned %s", target, resp.Status)
	}
	if result == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("decode response from %s: %w", target, err)
	}
	return nil
}
