package warmbly

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// --- inbox vendors ---
//
// An inbox vendor provisions mailboxes for you. Connecting a vendor account
// stores its API key, sealed, and lets the workspace import the mailboxes it
// holds without typing their passwords; a vendor whose
// [MailboxVendor.SignsIn] is set can also sign in again as its Google
// mailboxes so they reconnect in place.
//
// Every route here also takes an API key or OAuth token, except the two
// that return a browser link ([EmailService.StartGraphKitVendorLink] and
// [EmailService.StartGraphKitVendorAccount]); each method names its scope.
// Saving a vendor key takes [PermConnectEmails]. An API key limited to some
// mailboxes is refused with [ErrCodeAPIKeyMailboxLimited]. An import from a
// key or token without [PermConnectEmails] may carry no credential
// ([ErrCodeMailboxVendorImportCredentialRequiresSession]): each password is
// read from the vendor. All of them need the manage-emails permission ([OrgPermManageEmails]). Instances without the
// feature answer 404. A connection made from an agency's vendor account
// answers only that agency's staff ([ErrCodeAgencyVendorStaffOnly]) and has
// its key changed at the agency ([ErrCodeAgencyVendorManaged]).

// Error codes carried in [Error.Code] by inbox vendor calls.
const (
	// ErrCodeMailboxVendorUnknown refuses a vendor that is not in the
	// catalog.
	ErrCodeMailboxVendorUnknown = "mailbox_vendor_unknown"
	// ErrCodeMailboxVendorInvalidFields refuses a connection missing a
	// required [MailboxVendorField].
	ErrCodeMailboxVendorInvalidFields = "mailbox_vendor_invalid_fields"
	// ErrCodeMailboxVendorUnauthorized: the vendor refused the API key.
	ErrCodeMailboxVendorUnauthorized = "mailbox_vendor_unauthorized"
	// ErrCodeMailboxVendorNoWorkspace: the vendor shows no workspace for the
	// key.
	ErrCodeMailboxVendorNoWorkspace = "mailbox_vendor_no_workspace"
	// ErrCodeMailboxVendorRateLimited is the 429 passed on when the vendor
	// rate limits requests.
	ErrCodeMailboxVendorRateLimited = "mailbox_vendor_rate_limited"
	// ErrCodeMailboxVendorUnavailable: the vendor did not answer as expected,
	// or no longer has the mailbox.
	ErrCodeMailboxVendorUnavailable = "mailbox_vendor_unavailable"
	// ErrCodeMailboxVendorReconnectUnavailable: this instance has no Google
	// sign-in, so a vendor cannot sign in to mailboxes for it.
	ErrCodeMailboxVendorReconnectUnavailable = "mailbox_vendor_reconnect_unavailable"
	// ErrCodeMailboxVendorReconnectUnsupported: the vendor cannot sign in to
	// mailboxes ([MailboxVendor.SignsIn] is false).
	ErrCodeMailboxVendorReconnectUnsupported = "mailbox_vendor_reconnect_unsupported"
	// ErrCodeMailboxVendorReconnectNone: no Google mailbox from the
	// connection matches (404), or more than [MaxVendorReconnectMailboxes]
	// were named (400).
	ErrCodeMailboxVendorReconnectNone = "mailbox_vendor_reconnect_none"
	// ErrCodeMailboxVendorImportCredentialRequiresSession is the 403 for an
	// API key or OAuth token import that names shared_password or any other
	// credential.
	ErrCodeMailboxVendorImportCredentialRequiresSession = "mailbox_vendor_import_credential_requires_session"
	// ErrCodeMailboxVendorGraphKitUnavailable is the 503 when this instance
	// cannot link a GraphKit workspace.
	ErrCodeMailboxVendorGraphKitUnavailable = "mailbox_vendor_graphkit_unavailable"
	// ErrCodeMailboxVendorGraphKitNotLinked: the GraphKit link session was not
	// approved, so nothing was linked.
	ErrCodeMailboxVendorGraphKitNotLinked = "mailbox_vendor_graphkit_not_linked"
)

// MailboxVendorGraphKit is the [MailboxVendor.ID] of a linked GraphKit
// workspace. It takes no API key: start it with
// [EmailService.StartGraphKitVendorLink].
const MailboxVendorGraphKit = "graphkit"

// MaxVendorReconnectMailboxes is the most mailboxes one
// [EmailService.ReconnectVendorMailboxes] call reconnects.
const MaxVendorReconnectMailboxes = 1000

// MailboxVendorField is one credential a vendor asks for when connecting.
type MailboxVendorField struct {
	// Key is the name to send in [VendorConnectionParams.Fields].
	Key      string `json:"key"`
	Label    string `json:"label"`
	Secret   bool   `json:"secret"`
	Required bool   `json:"required"`
	Help     string `json:"help,omitempty"`
}

// MailboxVendor is one supported inbox vendor and what connecting it asks
// for.
type MailboxVendor struct {
	ID         string               `json:"id"`
	Label      string               `json:"label"`
	Website    string               `json:"website"`
	KeyHelpURL string               `json:"key_help_url"`
	Fields     []MailboxVendorField `json:"fields"`
	// SignsIn is a vendor that can sign in again as its Google mailboxes, so
	// they reconnect in place ([EmailService.ReconnectVendorMailboxes]).
	SignsIn bool `json:"signs_in"`
	// Link is a vendor connected by approving a link on its site rather than
	// by a key ([EmailService.StartGraphKitVendorLink]).
	Link bool `json:"link,omitempty"`
}

// VendorConnection is an inbox vendor account the workspace imports from. Its
// credentials are never returned.
type VendorConnection struct {
	ID string `json:"id"`
	// Vendor is a [MailboxVendor.ID].
	Vendor string `json:"vendor"`
	Label  string `json:"label"`
	// Status is "active" while the key works and "invalid" once the vendor
	// refused it; LastError says why. The set is open.
	Status     string     `json:"status"`
	LastError  string     `json:"last_error,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	// Mailboxes counts the mailboxes imported through the account.
	Mailboxes int `json:"mailboxes"`
	// AgencyConnectionID is the agency vendor account the connection was
	// made from, when it was.
	AgencyConnectionID *string `json:"agency_connection_id,omitempty"`
	// AutoAdd imports the account's new mailboxes as they appear. Only a
	// linked GraphKit workspace offers it ([EmailService.SetVendorAutoAdd]).
	AutoAdd bool `json:"auto_add"`
	// GraphKitAccount marks a GraphKit link made for one mailbox account
	// ([EmailService.StartGraphKitVendorAccount]) rather than the whole
	// workspace.
	GraphKitAccount bool `json:"graphkit_account,omitempty"`
}

// VendorLinkPrepared is a GraphKit link session opened for one workspace
// without a browser page ([EmailService.PrepareGraphKitVendorLink]). GraphKit
// approves it on its side; finish it with
// [EmailService.CompleteGraphKitVendorLink].
type VendorLinkPrepared struct {
	SessionID      string    `json:"session_id"`
	OrganizationID string    `json:"organization_id"`
	WorkspaceID    string    `json:"workspace_id"`
	ExpiresAt      time.Time `json:"expires_at"`
}

// VendorLinkCompleteParams finishes a GraphKit link session.
type VendorLinkCompleteParams struct {
	// SessionID is the link session to record.
	SessionID string `json:"session_id"`
	// MailboxLinkAccount is the connection a per-account link renews, from
	// the mailbox_link_account the dashboard return URL carries. Empty for a
	// workspace-wide link.
	MailboxLinkAccount string `json:"mailbox_link_account,omitempty"`
	// AutoAdd controls whether a new connection imports future addresses that
	// are not administrators; nil means it does.
	AutoAdd *bool `json:"auto_add,omitempty"`
}

// VendorMailboxPageParams pages through a vendor account's mailboxes.
type VendorMailboxPageParams struct {
	// Offset is where the page starts; zero for the first page.
	Offset int
	// Limit is 1 to 500; zero means 50.
	Limit int
	// ActiveOnly lists only the vendor's active mailboxes.
	ActiveOnly bool
}

// VendorMailboxPage is one page of a vendor account's mailboxes.
type VendorMailboxPage struct {
	Data []VendorMailbox `json:"data"`
	// AvailableNonAdmin and AvailableAdmin count the active mailboxes across
	// the whole selection that are neither connected nor importing.
	AvailableNonAdmin int `json:"available_non_admin"`
	AvailableAdmin    int `json:"available_admin"`
	// NextOffset is the next page's Offset; zero on the last page.
	NextOffset int `json:"next_offset,omitempty"`
}

// VendorLinkStart is the vendor's page where the customer approves linking a
// workspace.
type VendorLinkStart struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
	// SessionID and AccountID are what [VendorLinkCompleteParams] takes, for a
	// client that cannot receive the vendor's return. An older server omits
	// them.
	SessionID string  `json:"session_id,omitempty"`
	AccountID *string `json:"mailbox_link_account,omitempty"`
}

// VendorMailbox is one mailbox in a vendor account, as the picker shows it.
type VendorMailbox struct {
	// ID is the vendor's own id. Pass it in [VendorImportParams.MailboxIDs].
	ID       string `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Domain   string `json:"domain"`
	Provider string `json:"provider"`
	Status   string `json:"status"`
	// Workspace names the vendor workspace holding the mailbox, when it has
	// several.
	Workspace string `json:"workspace,omitempty"`
	// Admin is the domain's administrator mailbox, where the vendor says so.
	Admin bool `json:"admin,omitempty"`
	// Authorizing is a mailbox the vendor is still authorizing Warmbly on;
	// it connects once that is done.
	Authorizing bool `json:"authorizing,omitempty"`
	Connected   bool `json:"connected"`
	// EmailAccountID is the connected mailbox, when Connected.
	EmailAccountID *string `json:"email_account_id,omitempty"`
	// ViaConnection reports a mailbox connected through this vendor
	// connection.
	ViaConnection bool `json:"via_connection,omitempty"`
	// ImportID is the import already bringing the mailbox in, if any.
	ImportID *string `json:"import_id,omitempty"`
}

// VendorConnectionParams connects a vendor account, or with
// [EmailService.UpdateVendor] renames it or replaces its key.
type VendorConnectionParams struct {
	// Vendor is a [MailboxVendor.ID]; required on create, ignored on update.
	Vendor string `json:"vendor,omitempty"`
	// Label names the account; empty takes the vendor's name on create and
	// keeps the current one on update.
	Label string `json:"label,omitempty"`
	// Fields holds the credentials by [MailboxVendorField.Key]. They are
	// verified with the vendor before being stored. On update, empty keeps
	// the current key.
	Fields map[string]string `json:"fields,omitempty"`
}

// VendorImportParams picks the vendor mailboxes to import.
type VendorImportParams struct {
	// MailboxIDs are [VendorMailbox.ID] values.
	MailboxIDs []string `json:"mailbox_ids,omitempty"`
	// All imports every mailbox not connected yet.
	All bool `json:"all,omitempty"`
	// NewOnly, on an active GraphKit link, imports only the named mailboxes
	// that are active, unconnected and not already importing, skipping ones
	// already in the workspace. It takes 1 to 500 MailboxIDs.
	NewOnly bool `json:"new_only,omitempty"`
	// AllNonAdmin, on an active GraphKit link, imports every such mailbox
	// that is not a domain admin, up to 500. It takes no MailboxIDs.
	AllNonAdmin bool `json:"all_non_admin,omitempty"`
	// Options carries the import settings; the zero value uses the defaults.
	Options MailboxImportOptions `json:"options"`
}

// VendorReconnectParams names the mailboxes a vendor reconnect covers. Set
// EmailAccountID or EmailAccountIDs, not both; with neither, every Google
// mailbox imported from the connection is reconnected.
type VendorReconnectParams struct {
	EmailAccountID  *string  `json:"email_account_id,omitempty"`
	EmailAccountIDs []string `json:"email_account_ids,omitempty"`
}

// Per-mailbox states in [VendorReconnectMailbox.Status]. The set is open.
const (
	VendorReconnectQueued    = "queued"
	VendorReconnectTrusting  = "trusting"
	VendorReconnectSigningIn = "signing_in"
	VendorReconnectConnected = "connected"
	VendorReconnectFailed    = "failed"
)

// VendorReconnectMailbox is where one mailbox's vendor sign-in stands.
type VendorReconnectMailbox struct {
	EmailAccountID string `json:"email_account_id"`
	Email          string `json:"email"`
	// Status is one of the VendorReconnect* constants; connected and failed
	// are final.
	Status string `json:"status"`
	// Message says why a mailbox failed.
	Message string `json:"message,omitempty"`
}

func vendorPath(id string, rest ...string) string {
	p := "emails/vendors/" + url.PathEscape(id)
	for _, r := range rest {
		p += "/" + r
	}
	return p
}

// VendorCatalog lists the inbox vendors the instance supports and the
// credentials each asks for.
//
// Scope: PermReadEmails; the member needs the manage-emails permission.
func (s *EmailService) VendorCatalog(ctx context.Context, opts ...RequestOption) ([]MailboxVendor, *Response, error) {
	return fetchData[MailboxVendor](ctx, s.client, "emails/vendors/catalog", opts)
}

// ListVendors returns the workspace's connected vendor accounts, never their
// keys. The list is not paginated.
//
// Scope: PermWriteEmails; the member needs the manage-emails permission.
func (s *EmailService) ListVendors(ctx context.Context, opts ...RequestOption) ([]VendorConnection, *Response, error) {
	return fetchData[VendorConnection](ctx, s.client, "emails/vendors", opts)
}

// CreateVendor verifies the key with the vendor and stores it sealed,
// answering 201.
//
// Scope: PermConnectEmails; the member needs the manage-emails permission.
func (s *EmailService) CreateVendor(ctx context.Context, params *VendorConnectionParams, opts ...RequestOption) (*VendorConnection, *Response, error) {
	return send[VendorConnection](ctx, s.client.post, "emails/vendors", params, opts)
}

// UpdateVendor renames a vendor account or, when params.Fields is set,
// replaces its key after verifying it with the vendor.
//
// Scope: PermConnectEmails; the member needs the manage-emails permission.
func (s *EmailService) UpdateVendor(ctx context.Context, id string, params *VendorConnectionParams, opts ...RequestOption) (*VendorConnection, *Response, error) {
	if params == nil {
		params = &VendorConnectionParams{}
	}
	return send[VendorConnection](ctx, s.client.patch, vendorPath(id), params, opts)
}

// DeleteVendor removes a vendor account. Mailboxes it brought in stay
// connected. The server answers 204.
//
// Scope: PermWriteEmails; the member needs the manage-emails permission.
func (s *EmailService) DeleteVendor(ctx context.Context, id string, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, vendorPath(id), opts...)
}

// VendorMailboxes lists every mailbox held in a vendor account, with whether
// each is already connected. Use [EmailService.VendorMailboxPage] to page
// through a large account and read the available counts.
//
// Scope: PermWriteEmails; the member needs the manage-emails permission.
func (s *EmailService) VendorMailboxes(ctx context.Context, id string, opts ...RequestOption) ([]VendorMailbox, *Response, error) {
	return fetchData[VendorMailbox](ctx, s.client, vendorPath(id, "mailboxes"), opts)
}

// VendorMailboxPage returns one page of the mailboxes held in a vendor
// account, with how many are available to import.
//
// Scope: PermWriteEmails; the member needs the manage-emails permission.
func (s *EmailService) VendorMailboxPage(ctx context.Context, id string, params *VendorMailboxPageParams, opts ...RequestOption) (*VendorMailboxPage, *Response, error) {
	if params == nil {
		params = &VendorMailboxPageParams{}
	}
	limit := params.Limit
	if limit <= 0 {
		limit = 50
	}
	q := url.Values{"offset": {strconv.Itoa(params.Offset)}, "limit": {strconv.Itoa(limit)}}
	if params.ActiveOnly {
		q.Set("status", "active")
	}
	return fetch[VendorMailboxPage](ctx, s.client, withQuery(vendorPath(id, "mailboxes"), q), opts)
}

// ImportVendorMailboxes starts a background import of the picked vendor
// mailboxes and returns it, answering 201. The credentials are read from the
// vendor as each row is worked. Follow it with [EmailService.GetImport].
// Repeating the call updates what the first connected. An API key or OAuth
// token without PermConnectEmails must leave
// [MailboxImportOptions.SharedPassword] empty. A GraphKit mailbox already
// importing fails with [ErrCodeMailboxImportInProgress].
//
// Scope: PermWriteEmails; the member needs the manage-emails permission.
func (s *EmailService) ImportVendorMailboxes(ctx context.Context, id string, params *VendorImportParams, opts ...RequestOption) (*MailboxImport, *Response, error) {
	if params == nil {
		params = &VendorImportParams{}
	}
	return send[MailboxImport](ctx, s.client.post, vendorPath(id, "import"), params, opts)
}

// StartGraphKitVendorLink opens GraphKit's page where the customer picks a
// workspace and approves Warmbly. Send the browser to [VendorLinkStart.URL],
// then finish with [EmailService.CompleteGraphKitVendorLink].
//
// Session only; needs the manage-emails permission. An API key or OAuth token
// uses [EmailService.PrepareGraphKitVendorLink].
func (s *EmailService) StartGraphKitVendorLink(ctx context.Context, opts ...RequestOption) (*VendorLinkStart, *Response, error) {
	return send[VendorLinkStart](ctx, s.client.post, "emails/vendors/graphkit/link", nil, opts)
}

// StartGraphKitVendorAccount opens GraphKit's page for linking a single
// mailbox account rather than the whole workspace. connectionID renews an
// existing per-account link ([VendorConnection.GraphKitAccount]); leave it
// empty for a new one. The dashboard return URL carries the
// mailbox_link_account to pass to [EmailService.CompleteGraphKitVendorLink].
//
// Session only; needs the manage-emails permission.
func (s *EmailService) StartGraphKitVendorAccount(ctx context.Context, connectionID string, opts ...RequestOption) (*VendorLinkStart, *Response, error) {
	q := make(url.Values)
	setNonEmpty(q, "connection_id", connectionID)
	return send[VendorLinkStart](ctx, s.client.post, withQuery("emails/vendors/graphkit/link/account", q), nil, opts)
}

// PrepareGraphKitVendorLink opens a link session for one GraphKit workspace
// without a browser page, for a caller that approves the link inside
// GraphKit. Finish it with [EmailService.CompleteGraphKitVendorLink].
//
// Scope: PermWriteEmails; the member needs the manage-emails permission.
func (s *EmailService) PrepareGraphKitVendorLink(ctx context.Context, workspaceID string, opts ...RequestOption) (*VendorLinkPrepared, *Response, error) {
	body := map[string]string{"workspace_id": workspaceID}
	return send[VendorLinkPrepared](ctx, s.client.post, "emails/vendors/graphkit/link/prepare", body, opts)
}

// CompleteGraphKitVendorLink records the GraphKit workspace approved in the
// link session as a vendor account and returns it. A session with no
// current link fails with [ErrCodeMailboxVendorGraphKitNotLinked].
//
// Scope: PermWriteEmails; the member needs the manage-emails permission.
func (s *EmailService) CompleteGraphKitVendorLink(ctx context.Context, params *VendorLinkCompleteParams, opts ...RequestOption) (*VendorConnection, *Response, error) {
	if params == nil {
		params = &VendorLinkCompleteParams{}
	}
	return send[VendorConnection](ctx, s.client.post, "emails/vendors/graphkit/link/complete", params, opts)
}

// SetVendorAutoAdd turns on or off importing a vendor account's new mailboxes
// as they appear, and returns the account. Only a linked GraphKit workspace
// offers it; other vendors fail with
// [ErrCodeMailboxVendorDomainUnsupported].
//
// Scope: PermWriteEmails; the member needs the manage-emails permission.
func (s *EmailService) SetVendorAutoAdd(ctx context.Context, id string, enabled bool, opts ...RequestOption) (*VendorConnection, *Response, error) {
	body := map[string]bool{"enabled": enabled}
	return send[VendorConnection](ctx, s.client.put, vendorPath(id, "auto-add"), body, opts)
}

// ReconnectVendorMailboxes has the vendor sign in again as the connection's
// Google mailboxes, renewing each in place. The server answers 202 at once
// with each mailbox's starting state; follow it with
// [EmailService.VendorReconnectStatus]. params may be nil to reconnect every
// Google mailbox from the connection.
//
// Scope: PermWriteEmails; the member needs the manage-emails permission.
func (s *EmailService) ReconnectVendorMailboxes(ctx context.Context, id string, params *VendorReconnectParams, opts ...RequestOption) ([]VendorReconnectMailbox, *Response, error) {
	if params == nil {
		params = &VendorReconnectParams{}
	}
	return sendData[VendorReconnectMailbox](ctx, s.client.post, vendorPath(id, "reconnect"), params, opts)
}

// VendorReconnectStatus reports where the connection's last reconnect
// stands, mailbox by mailbox. It is empty when none ran recently.
//
// Scope: PermWriteEmails; the member needs the manage-emails permission.
func (s *EmailService) VendorReconnectStatus(ctx context.Context, id string, opts ...RequestOption) ([]VendorReconnectMailbox, *Response, error) {
	return fetchData[VendorReconnectMailbox](ctx, s.client, vendorPath(id, "reconnect"), opts)
}
