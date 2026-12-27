package model

import "time"

type List struct {
	Name        string `json:"group_name"`
	Description string `json:"group_description"`
	ID          string `json:"group_id"`
	Domain      string `json:"group_domain"`
	TagContent  string `json:"tag_content"`
	Private     bool   `json:"private"`
}

type Profile struct {
	Username  string `json:"username"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	StartYear string `json:"start_year"`
}

type Member struct {
	Username       string `json:"username,omitempty"`
	Email          string `json:"email,omitempty"`
	Name           string `json:"name,omitempty"`
	Type           string `json:"type"`
	Reason         string `json:"reason,omitempty"`
	Admin          bool   `json:"admin,omitempty"`
	Removable      bool   `json:"removable,omitempty"`
	ReasonEditable bool   `json:"reason_editable,omitempty"`
}

type Request struct {
	ID           int64      `json:"id"`
	Username     string     `json:"username"`
	Email        string     `json:"email,omitempty"`
	GroupDomain  string     `json:"group_domain"`
	GroupID      string     `json:"group_id"`
	Motivation   string     `json:"motivation"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DecidedAt    *time.Time `json:"decided_at,omitempty"`
	DecidedBy    string     `json:"decided_by,omitempty"`
	DenialReason string     `json:"denial_reason,omitempty"`
	CanceledAt   *time.Time `json:"canceled_at,omitempty"`
}

type Notification struct {
	RequestID int64  `json:"request_id,omitempty"`
	To        string `json:"to"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
	Attempts  int    `json:"-"`
}

type ListKey struct {
	Domain string `json:"group_domain"`
	ID     string `json:"group_id"`
}
type Recipient struct {
	Email string `json:"email"`
}
