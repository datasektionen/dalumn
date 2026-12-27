# dAlumn

dAlumn is an alumni email list system.

The purpose of dAlumn is to:

- display alumni email lists,
- let users join and leave lists,
- let list admins manage memberships,
- store and handle join requests for private lists,
- let admins export recipient email addresses of lists

## External systems

dAlumn integrates with three existing systems:

1. SSO
   An SSO identity provider and user data system.

2. Hive
   A group and permission system.

3. Spam
   An email sending system.

At the moment, dAlumn does not need to send emails to the email lists itself. It should let admins export or view the email addresses belonging to a mailing list.

## Required external endpoints

The following endpoints are required for dAlumn based on this specification.

### Hive endpoints

- `GET /tagged/email-list-private/groups`
  Fetch all private email lists.

- `GET /tagged/email-list-public/groups`
  Fetch all public email lists.

- `GET /tagged/{tag_id}/memberships/{username}`
  Fetch which lists a logged-in user belongs to for a given list tag.

- `GET /group/{group_domain}/{group_id}/members`
  Fetch SSO-backed members for admin member view, counts, and export.

- `POST /group/{group_domain}/{group_id}/members`
  Add an SSO user as a member (public join and private request approval).

- `DELETE /group/{group_domain}/{group_id}/members/{username}`
  Remove an SSO user from a list (leave flow and admin removal).

- `GET /group/{group_domain}/{group_id}/tag/external-email-user`
  Fetch all external emails of a group

- `POST /group/{group_domain}/{group_id}/tag/external-email-user/content/email@email.se`
  Add a plain email member (admin action).

- `DELETE /group/{group_domain}/{group_id}/tag/external-email-user/content/email@email.se`
  Remove a plain email member (admin action).

### SSO endpoints

- `POST /users/lookup`
  Fetch multiple user profiles in one request (`username`, `email`, `name`, `start year`) for display and export.
  Ids in body
  Everything in body

### Spam endpoints

- `POST /send`
  Send request decision notifications (approved/denied) to private-list requesters.

## Lists and visibility

dAlumn fetches the existing email lists from Hive.

The lists are fetched through tagged group endpoints, once for public lists and once for private lists:

```http
GET /tagged/email-list-private/groups
GET /tagged/email-list-public/groups
```

The response looks like:

```json
[
  {
    "group_name": "XSCapo email list",
    "group_description": "Emailing list for XSCapo",
    "group_id": "el_xscapo",
    "group_domain": "dalumn.se",
    "tag_content": "jadu"
  },
  {
    "group_name": "Storasyskon email list",
    "group_description": "Emailing list for Storasyskon",
    "group_id": "el_storasyskon",
    "group_domain": "dalumn.se",
    "tag_content": "jadu"
  }
]
```

Public and private lists are distinguished entirely by which Hive tag is used:

- `email-list-public` means the list is public and free to join.
- `email-list-private` means the list is private and request-only.

All users, including anonymous non-logged-in users, can see all lists.

The following information about lists can be seen by non-admin users.

- name,
- description,
- number of members,
- admins.

Admin visibility is full for both public and private lists.

Non-logged-in users should also be informed that they need to log in or create an account in order to join or request to join.

## Logged-in user data

From SSO, dAlumn currently needs access to the following user fields:

- username,
- email,
- name,
- start year.

## Membership types

There are two kinds of members in a list.

### 1. Plain email

These are standalone email addresses stored in a Hive email group in a field separate from members.

They do not need to belong to an SSO user and are not coupled to dAlumn as an account-based concept.

Only list admins can add or remove plain email members.

When admins add plain email members, dAlumn should validate that the value is a syntactically valid email address.

### 2. SSO user

These are users who log in through SSO and become members of an email list.

When an SSO user is accepted into a list, they are represented as members of the corresponding Hive group.

## Getting the logged-in user's memberships

When a user logs in, dAlumn can fetch the lists they belong to by calling the membership endpoint for both public and private tags:

```http
GET /tagged/{tag_id}/memberships/{username}
```

In practice this means calling it once with `email-list-public` and once with `email-list-private`.

## List admins

List admins are determined from Hive.

Admins are assigned in Hive.

The admin usernames for a list are fetched using:

```http
GET /group/{group_domain}/{group_id}/managers
```

This endpoint returns a list of usernames, for example:

```json
["rmfseo", "bwidman"]
```

dAlumn should resolve these usernames to displayable user information through SSO when needed.

For dAlumn authorization, Hive manager status is the source of truth for list admin rights.

## Joining a list

There are two ways to be added to an email list.

### 1. A list admin adds an email address directly

An admin can add a plain email address directly to the Hive-backed list.

This does not require the email address to belong to any SSO account.

### 2. A user logs in or creates an SSO account and joins or requests access

The behavior depends on whether the list is public or private.

#### Public list

If the list is public, the logged-in user can join directly.

The user is added immediately to the corresponding group in Hive.

#### Private list

If the list is private, the logged-in user must submit a join request.

The request is stored in dAlumn in PostgreSQL.

Each request should store at least:

- user,
- list,
- motivation,
- timestamp,
- status,
- who approved or denied the request,
- denial reason.

An admin of the list can accept or deny the request through a request page in the GUI.

If accepted, the user is added to the corresponding group in Hive.

Decision ordering for private-list requests is first-wins.
If multiple admins try to decide the same pending request at the same time, only the first successful decision should be persisted.
Later attempts must fail with a conflict and should not change the already-decided request.

For approve and deny flows, dAlumn should treat Hive as the external system that must succeed before the action is considered complete.
If the required Hive operation fails, the request should remain pending.

The same Hive-first rule applies to all membership mutations (public join, leave, and admin remove/add):
the operation is only successful after Hive confirms the change.

When a private-list request is accepted, the user should be notified by email.

## Request behavior for private lists

Users should not be able to submit duplicate join requests from the frontend.

If a user already:

- is a member of the list, or
- has a pending request,

then dAlumn should show the current state instead of allowing a new request to be created.

If a request is pending, the user should be able to:

- edit the motivation,
- cancel the request.

Request state model:

- `pending`: request created and waiting for admin decision,
- `approved`: request accepted by an admin,
- `denied`: request denied by an admin,
- `canceled`: canceled by the requesting user while pending.

State transitions:

- create request: `pending`,
- user edit motivation: remains `pending`,
- user cancel: `pending -> canceled`,
- admin approve: `pending -> approved`,
- admin deny: `pending -> denied`.

After `denied` or `canceled`, a user may submit a new request for the same private list.
Retries are unlimited.
New requests do not pre-fill the old motivation.

Backend uniqueness rule:

- at most one `pending` request may exist per `(user, list)` at any time.

## Leaving a list

A logged-in SSO user can choose to leave a list.

This should always require a confirmation dialog.

If the user leaves a public list, they should be informed that they can rejoin at any time.

If the user leaves a private list, they should be informed that they will need to submit a new request in order to rejoin.

When a user confirms that they want to leave a list, dAlumn should remove them from the Hive group immediately.

## Removing members from a list

A list admin can remove users from a list.

This applies to both:

- plain email members,
- SSO-backed members.

For SSO-backed members, removal means removing the user from the corresponding Hive group.

## Admin capabilities

A list admin should be able to:

- view the members of the list,
- view the admins of the list,
- add plain email addresses to the list,
- remove members from the list,
- review pending join requests for private lists,
- accept or deny join requests,
- export or view all recipient email addresses for the list.

Recipient export/view format requirements:

- provide CSV export,
- provide a copyable recipient list view in the UI.

## Membership display and counts

For user-facing list information:

- displayed member count should include both SSO-backed members and plain email members,
- member list views for admins should show both member types clearly,
- duplicate recipient emails should be de-duplicated for export output.

For SSO-backed members, recipient emails are read live from SSO at export/view time.

## Notifications

For private-list requests:

- send an email notification to the requester when a request is approved,
- send an email notification to the requester when a request is denied.

No other notification events are required.

## Data retention

Private-list join request records should be retained indefinitely.

## PostgreSQL data model

`join_requests` should be stored in PostgreSQL with at least:

- request identity,
- user,
- list,
- motivation,
- lifecycle timestamps,
- decision metadata.

Suggested schema:

```sql
CREATE TABLE join_requests (
    id                BIGSERIAL PRIMARY KEY,
    username          TEXT NOT NULL,
    group_domain      TEXT NOT NULL,
    group_id          TEXT NOT NULL,
    motivation        TEXT NOT NULL,
    status            TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'denied', 'canceled')),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    decided_at        TIMESTAMPTZ,
    decided_by        TEXT,
    denial_reason     TEXT,
    canceled_at       TIMESTAMPTZ,
    CONSTRAINT denial_reason_required_if_denied
        CHECK (
            (status = 'denied' AND denial_reason IS NOT NULL)
            OR (status <> 'denied')
        )
);

CREATE UNIQUE INDEX join_requests_unique_pending_per_user_list
    ON join_requests (username, group_domain, group_id)
    WHERE status = 'pending';

CREATE INDEX join_requests_by_list_status
    ON join_requests (group_domain, group_id, status, created_at);

CREATE INDEX join_requests_by_user
    ON join_requests (username, created_at DESC);
```

## Implementation approach

dAlumn should be implemented as one repository and one Go application, where:

- backend HTTP handlers, business logic, and integrations are in Go,
- frontend HTML is server-rendered using Go templates,
- static assets (CSS/JS/images) are served by the same Go app.

This gives a simpler deployment model, shared types between handlers and rendering, and fewer moving parts for a small-to-medium system.
