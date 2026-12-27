package warmbly

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"time"
)

// OrganizationService manages the organization (workspace): its settings and
// AI voice profile, its members, custom roles and invitations, plan limits and
// sending posture, whole-workspace export and import, and the danger zone.
//
// Most of these routes are session-only. They accept a JWT obtained from
// [AuthService.Login] (pass it with [WithAccessToken] or [WithTokenSource]) and
// reject a long-lived API key, because organization governance should never sit
// behind a static credential. Members, roles, invitations and member access
// also take an API key: reads with [PermReadTeam] and changes with
// [PermManageTeam]. No OAuth app holds [PermManageTeam], and ownership,
// billing and deletion stay session-only.
type OrganizationService service

// Organization permission bits. A member's effective grant is the bitwise OR
// across their assigned roles, which is what travels in
// [Member.Permissions] and [Role.Permissions].
//
// These gate a human session and are distinct from the API key scopes (the
// Perm* constants in apikeys.go).
const (
	// OrgPermManageTeam allows inviting and removing members.
	OrgPermManageTeam uint16 = 1 << iota
	// OrgPermManageBilling allows viewing invoices and changing plans.
	OrgPermManageBilling
	// OrgPermManageCampaigns allows creating and editing campaigns.
	OrgPermManageCampaigns
	// OrgPermManageContacts allows creating and editing contacts.
	OrgPermManageContacts
	// OrgPermManageEmails allows connecting and editing mailboxes.
	OrgPermManageEmails
	// OrgPermViewAnalytics allows viewing reports.
	OrgPermViewAnalytics
	// OrgPermSendCampaigns allows starting campaigns, which sends real mail.
	OrgPermSendCampaigns
	// OrgPermAccessUnibox allows using the unified inbox.
	OrgPermAccessUnibox
	// OrgPermManageSequences allows creating and editing sequence steps.
	OrgPermManageSequences
	// OrgPermManageSettings allows changing organization settings.
	OrgPermManageSettings
	// OrgPermViewCampaigns grants read-only campaign access.
	OrgPermViewCampaigns
	// OrgPermViewContacts grants read-only contact access.
	OrgPermViewContacts
	// OrgPermTransferOwnership allows handing the workspace to another member.
	OrgPermTransferOwnership
	// OrgPermManageAPIKeys allows managing API keys and OAuth applications.
	OrgPermManageAPIKeys
	// OrgPermUseIntegrations allows operating connected integrations — pushing
	// records, running automations — without granting full settings access.
	OrgPermUseIntegrations
	// OrgPermUseAI allows using the AI features, which spend the shared credit
	// balance.
	OrgPermUseAI
)

// OrgPermAll is every organization permission, which is what the owner holds.
const OrgPermAll uint16 = 0xFFFF

// Built-in role names returned in [Member.Role].
const (
	RoleOwner   = "owner"
	RoleAdmin   = "admin"
	RoleManager = "manager"
	RoleViewer  = "viewer"
)

// Group is a user-scoped label: a campaign folder, a mailbox tag or a contact
// category. See [GroupService].
type Group struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Color string `json:"color"`
	// Position is the group's index in its ordered set.
	Position int32 `json:"position"`
	// ClearOnReply, on a conversation label (a category), removes the label
	// from a thread when a reply arrives. Nil when not set.
	ClearOnReply *bool     `json:"clear_on_reply,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// User is a Warmbly user account.
type User struct {
	ID        string   `json:"id"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Email     string   `json:"email"`
	AvatarURL *string  `json:"avatar_url,omitempty"`
	Roles     []string `json:"roles,omitempty"`
	// ContactEmail is the address a partner gave for a person it signs in.
	// It is never a sign-in or a mail destination. The caller's own profile
	// ([AuthService.Me]) already shows it as Email and leaves this empty.
	ContactEmail string `json:"contact_email,omitempty"`
	// PartnerAccount marks an account that signs in only through the partner
	// managing its workspace: it cannot set a password, passkey or second
	// factor ([ErrCodePartnerAccount]).
	PartnerAccount bool `json:"partner_account,omitempty"`

	ReferralSource        *string    `json:"referral_source,omitempty"`
	OnboardingCompletedAt *time.Time `json:"onboarding_completed_at,omitempty"`

	MaxOrganizations int  `json:"max_organizations,omitempty"`
	FreeTrialUsed    bool `json:"free_trial_used,omitempty"`

	// UndoSendSeconds is how long an instant send is held before it leaves, so
	// the user can still cancel it.
	UndoSendSeconds int `json:"undo_send_seconds,omitempty"`
	// DraftOnEmptyReply reports the shortcut that starts an AI draft from an
	// empty reply; nil when never set.
	DraftOnEmptyReply *bool `json:"draft_on_empty_reply,omitempty"`

	// IsAdmin reports platform-admin access; AdminPermissions is the raw
	// bitmask behind it. Both are only populated on the caller's own profile.
	AdminPermissions uint64 `json:"admin_permissions,omitempty"`
	IsAdmin          bool   `json:"is_admin,omitempty"`
	// SessionMFAVerified reports whether the session making the request
	// presented a second factor.
	SessionMFAVerified bool `json:"session_mfa_verified,omitempty"`

	// DeletionScheduledFor is set while the account is pending a hard delete.
	DeletionScheduledAt  *time.Time `json:"deletion_scheduled_at,omitempty"`
	DeletionScheduledFor *time.Time `json:"deletion_scheduled_for,omitempty"`

	// Folders, Tags and Categories are the user's label groups, returned on
	// their own profile.
	Folders    []Group `json:"folders,omitempty"`
	Tags       []Group `json:"tags,omitempty"`
	Categories []Group `json:"categories,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PendingDeletion reports whether the account is scheduled for a hard delete.
func (u *User) PendingDeletion() bool { return u.DeletionScheduledFor != nil }

// Organization is a workspace.
type Organization struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Slug *string `json:"slug,omitempty"`
	// Category is "standard", or "test" for a test workspace.
	Category string `json:"category"`
	// Timezone is the workspace's IANA zone: the default for new campaigns
	// and for mailboxes without one. Empty means not set.
	Timezone    string    `json:"timezone"`
	AvatarURL   *string   `json:"avatar_url,omitempty"`
	OwnerUserID string    `json:"owner_user_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// DeletionScheduledFor is set while the workspace is pending a hard delete.
	DeletionScheduledAt  *time.Time `json:"deletion_scheduled_at,omitempty"`
	DeletionScheduledFor *time.Time `json:"deletion_scheduled_for,omitempty"`

	// PresenceShowOnline and PresenceShowActivity control team-presence
	// privacy. With PresenceShowOnline false nobody is tracked at all; with
	// PresenceShowActivity false, presence is shown without the
	// viewing-or-editing detail.
	PresenceShowOnline   bool `json:"presence_show_online"`
	PresenceShowActivity bool `json:"presence_show_activity"`

	// ProductDescription, ICPNotes and VoiceProfile are the AI voice profile:
	// organization grounding folded into every AI writing surface.
	ProductDescription string `json:"product_description"`
	ICPNotes           string `json:"icp_notes"`
	VoiceProfile       string `json:"voice_profile"`
	// AILanguage is the default language for AI writing, a mail language
	// code such as "fr"; empty selects it automatically.
	AILanguage string `json:"ai_language"`

	// InboxAgentEnabled opts the workspace into the inbox agent, which drafts
	// a suggested reply on an inbound human reply. It sends on its own only
	// under InboxReplyRules.
	InboxAgentEnabled bool `json:"inbox_agent_enabled"`
	// InboxAgentAllReplies extends the agent to replies in other
	// conversations a workspace mailbox started.
	InboxAgentAllReplies bool `json:"inbox_agent_all_replies"`
	// InboxReplyRules are the replies the inbox agent may send by itself.
	InboxReplyRules InboxReplyRules `json:"inbox_reply_rules"`
	// AssistantSharedHistory makes AI assistant conversations visible to every
	// member with the use-AI permission rather than only their author.
	AssistantSharedHistory bool `json:"assistant_shared_history"`

	Owner *User `json:"owner,omitempty"`
}

// PendingDeletion reports whether the workspace is scheduled for a hard delete.
func (o *Organization) PendingDeletion() bool { return o.DeletionScheduledFor != nil }

// OrganizationWithLimits is an organization together with its plan limits and
// current usage.
type OrganizationWithLimits struct {
	Organization
	Limits *OrganizationLimits `json:"limits,omitempty"`
	Counts *OrganizationCounts `json:"counts,omitempty"`
	// Agency is the agency this workspace is a client of; nil when it is not
	// one.
	Agency *AgencyRef `json:"agency,omitempty"`
	// Partner is the reseller that manages and bills this workspace; nil when
	// none does.
	Partner *PartnerManagedRef `json:"partner,omitempty"`
}

// States of a partner-managed workspace, in [PartnerManagedRef.State]. Other
// values may appear.
const (
	PartnerOrgActive    = "active"
	PartnerOrgSuspended = "suspended"
	PartnerOrgCancelled = "cancelled" //nolint:misspell // wire value
)

// PartnerManagedRef is what a managed workspace's members see of the partner
// billing it. A suspended or canceled workspace is read-only (403
// [ErrCodeOrganizationSuspended] or [ErrCodeOrganizationCancelled] on
// changes), and billing changes are made with the partner
// ([ErrCodePartnerManaged]).
type PartnerManagedRef struct {
	DisplayName string `json:"display_name"`
	// State is one of the PartnerOrg* constants.
	State string `json:"state"`
	// SuspendedReason is why the partner suspended it, for example "billing",
	// "admin" or "reseller".
	SuspendedReason *string `json:"suspended_reason,omitempty"`
	// DeletesAt is when a canceled workspace is deleted unless the partner
	// restores it.
	DeletesAt *time.Time `json:"deletes_at,omitempty"`
}

// AgencyRef names the agency a workspace is a client of.
type AgencyRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// CanLeave reports whether the workspace's owner may leave the agency.
	// Current servers always send true, including when that owner also owns
	// the agency.
	CanLeave bool `json:"can_leave"`
}

// OrganizationLimits are the ceilings the server actually enforces: the plan's,
// raised by any approved limit increase. A nil field is unlimited.
type OrganizationLimits struct {
	MaxCampaigns       *int `json:"max_campaigns,omitempty"`
	MaxActiveCampaigns *int `json:"max_active_campaigns,omitempty"`
	MaxTeamMembers     *int `json:"max_team_members,omitempty"`
	MaxEmailAccounts   *int `json:"max_email_accounts,omitempty"`
	MaxContacts        *int `json:"max_contacts,omitempty"`
	DailyCampaignLimit *int `json:"daily_campaign_limit,omitempty"`
}

// OrganizationCounts is current usage against [OrganizationLimits].
type OrganizationCounts struct {
	TotalCampaigns  int `json:"total_campaigns"`
	ActiveCampaigns int `json:"active_campaigns"`
	TotalContacts   int `json:"total_contacts"`
	TotalMembers    int `json:"total_members"`
	EmailAccounts   int `json:"email_accounts"`
	EmailsSentToday int `json:"emails_sent_today"`
}

// LimitsAndCounts pairs the enforced ceilings with current usage, plus the two
// meters that have no plan column of their own: the mailbox allowance and
// attachment storage.
type LimitsAndCounts struct {
	Limits *OrganizationLimits `json:"limits"`
	Counts *OrganizationCounts `json:"counts"`
	// Mailboxes is how many mailboxes the workspace may hold and why.
	Mailboxes *MailboxAllowance `json:"mailboxes,omitempty"`
	// Storage is attachment storage against its quota.
	Storage *StorageUsage `json:"storage,omitempty"`
}

// StorageUsage is attachment storage used against the workspace's quota. A
// workspace that dropped to a smaller plan can be over quota with no upload
// refused yet, which is what OverQuota reports.
type StorageUsage struct {
	UsedBytes  int64 `json:"used_bytes"`
	LimitBytes int64 `json:"limit_bytes"`
	OverQuota  bool  `json:"over_quota"`
}

// The MailboxAllowance* constants and [MailboxAllowance] are declared in
// emails.go, alongside [EmailService.Allowance] which returns them.

// Sending postures returned in [OrgRisk.State].
const (
	// OrgRiskTrusted is the default: nothing is restricted.
	OrgRiskTrusted = "trusted"
	// OrgRiskWatch changes nothing the workspace can feel; evidence is
	// accumulating.
	OrgRiskWatch = "watch"
	// OrgRiskRestricted lowers send caps and confines warmup to the free
	// pool.
	OrgRiskRestricted = "restricted"
	// OrgRiskSuspended stops sending entirely, pending review.
	OrgRiskSuspended = "suspended"
)

// OrgRisk is the workspace's sending posture: whether its volume is capped or
// stopped, and the plain-language reason. The detector evidence behind it is
// deliberately not returned.
type OrgRisk struct {
	// State is one of the OrgRisk* constants.
	State string `json:"state"`
	// Restricted is true for restricted and suspended; volume is reduced.
	Restricted bool `json:"restricted"`
	// Suspended is true when sending is stopped entirely.
	Suspended bool `json:"suspended"`
	// Reason is the sentence a dashboard banner shows, when there is one.
	Reason string `json:"reason,omitempty"`
}

// MemberRole is a lightweight role reference for rendering the roles a member
// holds, without the permission payload.
type MemberRole struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// Member is a user's membership in an organization.
type Member struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organization_id"`
	UserID         string `json:"user_id"`
	// Role is the built-in role name, one of the Role* constants. Owner is a
	// membership flag rather than a role row.
	Role string `json:"role"`
	// RoleID is the member's first assigned role; Roles is the full set.
	RoleID *string      `json:"role_id,omitempty"`
	Roles  []MemberRole `json:"roles,omitempty"`
	// Permissions is the effective grant across every assigned role. Test it
	// with [Member.Can].
	Permissions uint16 `json:"permissions"`
	// AccessScope is which resources the roles apply to: [AccessScopeWorkspace]
	// or [AccessScopeRestricted]. Treat an unknown value as restricted.
	AccessScope string `json:"access_scope"`
	// Access lists the grants. It is filled only where the server loads them
	// (for example the result of [OrganizationService.SetMemberAccess]); read
	// [OrganizationService.MemberAccess] otherwise.
	Access *MemberAccess `json:"access,omitempty"`
	// ScopeActions are the OrgPerm* bits a restricted member may act with
	// inside their grants, where the server lists them.
	ScopeActions uint16 `json:"scope_actions,omitempty"`

	InvitedBy  *string    `json:"invited_by,omitempty"`
	InvitedAt  time.Time  `json:"invited_at"`
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`

	User         *User         `json:"user,omitempty"`
	Organization *Organization `json:"organization,omitempty"`
	// Agency is the agency the workspace is a client of. It is filled only on
	// the caller's own membership list ([OrganizationService.List]).
	Agency *AgencyRef `json:"agency,omitempty"`

	// Email and Name are flattened from the joined user for convenience.
	Email string `json:"email"`
	Name  string `json:"name"`
}

// Can reports whether the member holds every bit in perms. The owner always
// holds every permission.
func (m *Member) Can(perms uint16) bool {
	if m.Role == RoleOwner {
		return true
	}
	return m.Permissions&perms == perms
}

// IsOwner reports whether the member owns the organization.
func (m *Member) IsOwner() bool { return m.Role == RoleOwner }

// Role is an organization-scoped custom role: a named permission set members
// are assigned to. Editing a role writes through to every member holding it.
type Role struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organization_id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	Color          string `json:"color"`
	// Permissions is the role's grant, an OR of the OrgPerm* bits.
	Permissions uint16 `json:"permissions"`
	// ActsInScope lets a member restricted to selected resources act there
	// with the role's inbox and campaign permissions, not only read.
	ActsInScope bool      `json:"acts_in_scope"`
	MemberCount int       `json:"member_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RoleCreateParams creates a custom role. The name "owner" is reserved.
type RoleCreateParams struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Color       string `json:"color,omitempty"`
	Permissions uint16 `json:"permissions"`
	// ActsInScope lets a member restricted to selected resources act there
	// with the role's inbox and campaign permissions, not only read.
	ActsInScope bool `json:"acts_in_scope,omitempty"`
}

// RoleUpdateParams edits a custom role. Nil fields are left unchanged; edits
// propagate to every member holding the role.
type RoleUpdateParams struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Color       *string `json:"color,omitempty"`
	Permissions *uint16 `json:"permissions,omitempty"`
	// ActsInScope lets a member restricted to selected resources act there
	// with the role's inbox and campaign permissions, not only read.
	ActsInScope *bool `json:"acts_in_scope,omitempty"`
}

// Invitation is a pending invitation to join an organization. The invite token
// is never returned in a listing; fetch it with
// [OrganizationService.InvitationLink].
type Invitation struct {
	ID             string       `json:"id"`
	OrganizationID string       `json:"organization_id"`
	Email          string       `json:"email"`
	Role           string       `json:"role"`
	RoleID         *string      `json:"role_id,omitempty"`
	Roles          []MemberRole `json:"roles,omitempty"`
	Permissions    uint16       `json:"permissions"`
	InvitedBy      string       `json:"invited_by"`
	ExpiresAt      time.Time    `json:"expires_at"`
	CreatedAt      time.Time    `json:"created_at"`
	// Access is the restriction the invitee joins with; nil is the entire
	// workspace.
	Access *MemberAccess `json:"access,omitempty"`
	// Lapsed is the server's "expired" flag, set on invitations listed for
	// sending again; such an invitation grants nothing. [Invitation.Expired]
	// folds it in.
	Lapsed bool `json:"expired,omitempty"`

	Organization  *Organization `json:"organization,omitempty"`
	InvitedByUser *User         `json:"invited_by_user,omitempty"`
}

// Expired reports whether the invitation has lapsed.
func (i *Invitation) Expired() bool { return i.Lapsed || timeNow().After(i.ExpiresAt) }

// InvitationPreview is the public view of an invitation, resolved from its
// token before the recipient commits to joining. It deliberately carries only
// what a human needs to decide: no ids, no permission bitmask, and not the
// token itself.
type InvitationPreview struct {
	OrganizationName   string `json:"organization_name"`
	OrganizationAvatar string `json:"organization_avatar,omitempty"`
	// InviterName is who sent it, when the API knows.
	InviterName string `json:"inviter_name,omitempty"`
	// Email is the address the invitation was issued to; only that address can
	// accept it.
	Email string `json:"email"`
	// Roles are the roles the invitee would land in.
	Roles []MemberRole `json:"roles"`
	// Expired is true when the invitation has lapsed and can no longer be
	// accepted.
	Expired bool `json:"expired"`
}

// OrganizationCreateParams creates a workspace.
type OrganizationCreateParams struct {
	Name string `json:"name"`
}

// OrganizationUpdateParams updates the current workspace. Nil fields are left
// unchanged; an empty string clears a text field.
type OrganizationUpdateParams struct {
	Name *string `json:"name,omitempty"`
	Slug *string `json:"slug,omitempty"`
	// Timezone is an IANA name; an empty string clears it.
	Timezone *string `json:"timezone,omitempty"`

	PresenceShowOnline   *bool `json:"presence_show_online,omitempty"`
	PresenceShowActivity *bool `json:"presence_show_activity,omitempty"`

	ProductDescription *string `json:"product_description,omitempty"`
	ICPNotes           *string `json:"icp_notes,omitempty"`
	VoiceProfile       *string `json:"voice_profile,omitempty"`

	// AILanguage is a supported mail language code, or "" for automatic; an
	// unsupported code answers 400.
	AILanguage *string `json:"ai_language,omitempty"`

	InboxAgentEnabled    *bool `json:"inbox_agent_enabled,omitempty"`
	InboxAgentAllReplies *bool `json:"inbox_agent_all_replies,omitempty"`
	// InboxReplyRules are the replies the inbox agent may send by itself.
	// Setting one needs unrestricted inbox and AI access, and contact access
	// when it moves a deal; a pointer to a zero value turns them all off.
	InboxReplyRules        *InboxReplyRules `json:"inbox_reply_rules,omitempty"`
	AssistantSharedHistory *bool            `json:"assistant_shared_history,omitempty"`
}

// InviteMemberParams invites someone by email into one or more roles.
type InviteMemberParams struct {
	Email string `json:"email"`
	// RoleIDs are the roles the invitee lands in; at least one is required.
	RoleIDs []string `json:"role_ids,omitempty"`
	// RoleID is a single-role shorthand for RoleIDs.
	RoleID *string `json:"role_id,omitempty"`
	// Access restricts the invitee from the moment they join; nil is the
	// entire workspace.
	Access *MemberAccessParams `json:"access,omitempty"`
}

// UpdateMemberParams replaces a member's assigned roles.
type UpdateMemberParams struct {
	RoleIDs []string `json:"role_ids,omitempty"`
	RoleID  *string  `json:"role_id,omitempty"`
}

// DangerZoneStatus describes a workspace's or account's deletion state, plus
// the confirmation phrase a client should require before scheduling one.
type DangerZoneStatus struct {
	// ResourceType is "organization" or "user".
	ResourceType string `json:"resource_type"`
	ResourceID   string `json:"resource_id"`
	ResourceName string `json:"resource_name"`
	// ConfirmationHint is what the user must type to confirm: the workspace
	// name, or their own email address.
	ConfirmationHint string `json:"confirmation_hint"`
	// GraceDays is how long the delete is delayed and remains cancelable.
	GraceDays int `json:"grace_days"`
	// PendingDeletion is set only while a delete is scheduled.
	PendingDeletion *ScheduledDeletion `json:"pending_deletion,omitempty"`
}

// Scheduled-deletion states returned in [ScheduledDeletion.Status].
const (
	DeletionStatusPending   = "pending"
	DeletionStatusExecuting = "executing"
	DeletionStatusCompleted = "completed"
	DeletionStatusCancelled = "cancelled" //nolint:misspell // wire value: the API sends "cancelled" here
	DeletionStatusFailed    = "failed"
)

// ScheduledDeletion is a pending hard delete, cancelable until ExecuteAfter.
type ScheduledDeletion struct {
	ID             string  `json:"id"`
	ResourceType   string  `json:"resource_type"`
	ResourceID     string  `json:"resource_id"`
	OrganizationID *string `json:"organization_id,omitempty"`

	RequestedByUserID string  `json:"requested_by_user_id"`
	Reason            *string `json:"reason,omitempty"`

	ScheduledAt  time.Time `json:"scheduled_at"`
	ExecuteAfter time.Time `json:"execute_after"`
	GraceDays    int       `json:"grace_days"`
	// Status is the deletion's lifecycle state: one of the DeletionStatus*
	// constants.
	Status string `json:"status"`

	CancelledAt       *time.Time `json:"cancelled_at,omitempty"`         //nolint:misspell // wire value: the API sends "cancelled" here
	CancelledByUserID *string    `json:"cancelled_by_user_id,omitempty"` //nolint:misspell // wire value: the API sends "cancelled" here
	CancelledReason   *string    `json:"cancelled_reason,omitempty"`     //nolint:misspell // wire value: the API sends "cancelled" here

	ExecutedAt     *time.Time `json:"executed_at,omitempty"`
	ExecutionError *string    `json:"execution_error,omitempty"`
	LastReminderAt *time.Time `json:"last_reminder_at,omitempty"`
}

// ScheduleDeletionParams schedules a delayed hard delete. Confirmation must
// match the [DangerZoneStatus.ConfirmationHint] exactly.
type ScheduleDeletionParams struct {
	Confirmation string `json:"confirmation"`
	Reason       string `json:"reason,omitempty"`
}

// --- workspace archives ---

// Workspace archive job states returned in [OrgExportJob.Status] and
// [OrgImportJob.Status].
const (
	OrgTransferQueued    = "queued"
	OrgTransferRunning   = "running"
	OrgTransferCompleted = "completed"
	OrgTransferFailed    = "failed"
	// OrgTransferExpired is export-only: the archive was deleted after its
	// retention window and the row survives as history.
	OrgTransferExpired = "expired"
)

// orgTransferTerminal reports whether a job has stopped moving.
func orgTransferTerminal(status string) bool {
	switch status {
	case OrgTransferCompleted, OrgTransferFailed, OrgTransferExpired:
		return true
	}
	return false
}

// Data groups an archive can carry, in [OrgExportParams.Groups],
// [OrgImportParams.Groups] and [OrgDataGroupInfo.Key]. Read the live catalog
// with [OrganizationService.TransferGroups]; these are the keys it uses.
const (
	// OrgDataGroupCore is the workspace itself and is always included.
	OrgDataGroupCore        = "core"
	OrgDataGroupContacts    = "contacts"
	OrgDataGroupCampaigns   = "campaigns"
	OrgDataGroupCRM         = "crm"
	OrgDataGroupAutomations = "automations"
	OrgDataGroupAI          = "ai"
	OrgDataGroupWarmup      = "warmup"
	OrgDataGroupInbox       = "inbox"
	OrgDataGroupSending     = "sending"
	OrgDataGroupEvents      = "events"
	OrgDataGroupLogs        = "logs"
	// OrgDataGroupBilling is exported but never applied verbatim on import:
	// the destination instance owns billing.
	OrgDataGroupBilling = "billing"
)

// What to do with a row the destination already has, in
// [OrgImportParams.ConflictStrategy].
const (
	// OrgImportSkip keeps the row that is already there. The safe default: an
	// import never destroys data that was not in the archive.
	OrgImportSkip = "skip"
	// OrgImportOverwrite replaces the existing row with the archive's.
	OrgImportOverwrite = "overwrite"
)

// OrgDataGroupInfo describes one data group from the server's own catalog, so
// a picker renders from it rather than from a copy that drifts.
type OrgDataGroupInfo struct {
	// Key is one of the OrgDataGroup* constants.
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
	// Required groups cannot be switched off.
	Required bool `json:"required"`
	// Heavy marks the groups that dominate archive size on a busy workspace.
	Heavy bool `json:"heavy"`
	// Requires names the groups this one cannot travel without. Selecting a
	// group selects these too, on the server as well.
	Requires []string `json:"requires,omitempty"`
}

// OrgTransferCatalog is what an archive can carry and the rules around it.
type OrgTransferCatalog struct {
	Groups []OrgDataGroupInfo `json:"groups"`
	// FormatVersion is the archive layout this instance writes and reads.
	FormatVersion int `json:"format_version"`
	// MinPassphrase is the shortest secrets passphrase accepted.
	MinPassphrase int `json:"min_passphrase"`
	// RetentionDays is how long a finished export stays downloadable.
	RetentionDays int `json:"retention_days"`
}

// OrgExportJob is one archive build. Poll [OrganizationService.Export] until
// [OrgExportJob.Terminal]; a completed job can be downloaded until ExpiresAt.
type OrgExportJob struct {
	ID             string  `json:"id"`
	OrganizationID string  `json:"organization_id"`
	RequestedBy    *string `json:"requested_by,omitempty"`
	// Status is one of the OrgTransfer* constants.
	Status string `json:"status"`

	// Groups are the data groups the archive carries; IncludeSecrets whether
	// credentials were re-sealed into it.
	Groups         []string `json:"groups"`
	IncludeSecrets bool     `json:"include_secrets"`
	FormatVersion  int      `json:"format_version"`

	ProgressPercent int    `json:"progress_percent"`
	ProgressStage   string `json:"progress_stage"`

	// ArchiveBytes and ArchiveSHA256 describe the finished file; RowCounts is
	// per-table.
	ArchiveBytes  *int64           `json:"archive_bytes,omitempty"`
	ArchiveSHA256 *string          `json:"archive_sha256,omitempty"`
	RowCounts     map[string]int64 `json:"row_counts"`

	ErrorMessage *string    `json:"error_message,omitempty"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	// ExpiresAt is when the archive is deleted from storage.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// Terminal reports whether the job has stopped moving.
func (j *OrgExportJob) Terminal() bool { return orgTransferTerminal(j.Status) }

// TotalRows sums every table's row count.
func (j *OrgExportJob) TotalRows() int64 {
	var total int64
	for _, n := range j.RowCounts {
		total += n
	}
	return total
}

// OrgImportJob is one archive application. Poll [OrganizationService.Import]
// until [OrgImportJob.Terminal].
type OrgImportJob struct {
	ID             string  `json:"id"`
	OrganizationID string  `json:"organization_id"`
	RequestedBy    *string `json:"requested_by,omitempty"`
	// Status is one of the OrgTransfer* constants.
	Status string `json:"status"`

	ArchiveBytes  *int64  `json:"archive_bytes,omitempty"`
	ArchiveSHA256 *string `json:"archive_sha256,omitempty"`
	// SourceManifest summarizes the archive that was applied.
	SourceManifest *OrgArchiveInfo `json:"source_manifest,omitempty"`

	Groups []string `json:"groups"`
	// ConflictStrategy is [OrgImportSkip] or [OrgImportOverwrite].
	ConflictStrategy string `json:"conflict_strategy"`

	ProgressPercent int    `json:"progress_percent"`
	ProgressStage   string `json:"progress_stage"`

	RowCounts map[string]int64 `json:"row_counts"`
	Warnings  []string         `json:"warnings"`

	ErrorMessage *string    `json:"error_message,omitempty"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Terminal reports whether the job has stopped moving.
func (j *OrgImportJob) Terminal() bool { return orgTransferTerminal(j.Status) }

// OrgArchiveInfo is the safe-to-show summary of an archive's manifest.
type OrgArchiveInfo struct {
	FormatVersion    int              `json:"format_version"`
	SourceInstance   string           `json:"source_instance"`
	SourceAppVersion string           `json:"source_app_version"`
	OrganizationID   string           `json:"organization_id"`
	OrganizationName string           `json:"organization_name"`
	ExportedAt       time.Time        `json:"exported_at"`
	Groups           []string         `json:"groups"`
	HasSecrets       bool             `json:"has_secrets"`
	RowCounts        map[string]int64 `json:"row_counts"`
	BlobCount        int              `json:"blob_count"`
	Members          []OrgArchiveUser `json:"members"`
}

// OrgArchiveUser is a member carried by an archive. The importer matches
// these to destination accounts by email; there is no password material, so
// an archive can never mint a login.
type OrgArchiveUser struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      string `json:"role"`
	IsOwner   bool   `json:"is_owner"`
}

// OrgExportParams starts an archive build.
type OrgExportParams struct {
	// Groups to include (OrgDataGroup* constants). Empty means every group;
	// [OrgDataGroupCore] is always included, and a group's requirements are
	// pulled in with it.
	Groups []string `json:"groups,omitempty"`
	// IncludeSecrets re-seals mailbox and integration credentials into the
	// archive under Passphrase, so the destination brings mailboxes back
	// without everyone reconnecting. It requires Passphrase.
	IncludeSecrets bool `json:"include_secrets,omitempty"`
	// Passphrase protects the secrets bundle; at least
	// [OrgTransferCatalog.MinPassphrase] characters. It is never stored: lose
	// it and the credentials in that archive are unrecoverable.
	Passphrase string `json:"passphrase,omitempty"`
}

// OrgImportParams applies an archive.
type OrgImportParams struct {
	// Groups to apply. Empty means every group present in the archive.
	Groups []string `json:"groups,omitempty"`
	// ConflictStrategy is [OrgImportSkip] (the default) or
	// [OrgImportOverwrite].
	ConflictStrategy string `json:"conflict_strategy,omitempty"`
	// Passphrase unseals the archive's secrets bundle. Omit it and the import
	// still runs; mailboxes and integrations just arrive needing a reconnect.
	Passphrase string `json:"-"`
}

// OrgImportPreflight is what an archive would do, without writing anything.
type OrgImportPreflight struct {
	Archive *OrgArchiveInfo `json:"archive"`
	// SecretsUnsealed reports whether the passphrase actually opened the
	// secrets bundle, so mailboxes will reconnect on their own.
	SecretsUnsealed bool `json:"secrets_unsealed"`
	// Conflicts is the per-table count of rows already present here.
	Conflicts map[string]int64 `json:"conflicts"`
	// UnknownMembers have no account on this instance; they are imported as
	// pending invitations.
	UnknownMembers []OrgArchiveUser `json:"unknown_members"`
	// SkippedTables are in the archive but unknown here, usually because it
	// came from a newer release.
	SkippedTables []string `json:"skipped_tables"`
	Warnings      []string `json:"warnings"`
}

// Create provisions a new workspace and returns it.
func (s *OrganizationService) Create(ctx context.Context, params *OrganizationCreateParams, opts ...RequestOption) (*Organization, *Response, error) {
	return send[Organization](ctx, s.client.post, "organization", params, opts)
}

// List returns the memberships the caller holds across every workspace.
func (s *OrganizationService) List(ctx context.Context, opts ...RequestOption) ([]Member, *Response, error) {
	return fetchData[Member](ctx, s.client, "organization", opts)
}

// Switch points the caller's session at another workspace they belong to.
// Subsequent requests on that session act on the new workspace.
func (s *OrganizationService) Switch(ctx context.Context, id string, opts ...RequestOption) (*Response, error) {
	return s.client.post(ctx, "organization/switch/"+url.PathEscape(id), nil, nil, opts...)
}

// Current retrieves the workspace the session acts on, with its limits and
// current usage.
func (s *OrganizationService) Current(ctx context.Context, opts ...RequestOption) (*OrganizationWithLimits, *Response, error) {
	return fetch[OrganizationWithLimits](ctx, s.client, "organization/current", opts)
}

// Update modifies the current workspace.
func (s *OrganizationService) Update(ctx context.Context, params *OrganizationUpdateParams, opts ...RequestOption) (*Organization, *Response, error) {
	return send[Organization](ctx, s.client.patch, "organization/current", params, opts)
}

// Limits returns the ceilings the server enforces for the workspace alongside
// current usage, the mailbox allowance and attachment storage.
func (s *OrganizationService) Limits(ctx context.Context, opts ...RequestOption) (*LimitsAndCounts, *Response, error) {
	return fetch[LimitsAndCounts](ctx, s.client, "organization/current/limits", opts)
}

// UploadAvatar sets the workspace logo and returns the URL it is now served
// from. The image must be a PNG or JPEG, at most 2 MB and 1024 pixels on a
// side; anything else is refused. The previous logo is deleted.
func (s *OrganizationService) UploadAvatar(ctx context.Context, file *FileUpload, opts ...RequestOption) (string, *Response, error) {
	var out struct {
		AvatarURL string `json:"avatar_url"`
	}
	resp, err := s.client.postMultipart(ctx, "organization/avatar", "file", file, nil, &out, opts...)
	if err != nil {
		return "", resp, err
	}
	return out.AvatarURL, resp, nil
}

// DeleteAvatar removes the workspace logo.
func (s *OrganizationService) DeleteAvatar(ctx context.Context, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, "organization/avatar", opts...)
}

// --- members ---

// Members returns the workspace's members.
//
// Scope: PermReadTeam.
func (s *OrganizationService) Members(ctx context.Context, opts ...RequestOption) ([]Member, *Response, error) {
	return fetchData[Member](ctx, s.client, "organization/members", opts)
}

// Invite invites someone to the workspace by email and returns the pending
// invitation.
//
// Scope: PermManageTeam; the member needs the manage-team permission, a key
// acts only while the member who created it still manages the team, and a
// session needs a recently confirmed sign-in (see [AuthService.Reauth]).
func (s *OrganizationService) Invite(ctx context.Context, params *InviteMemberParams, opts ...RequestOption) (*Invitation, *Response, error) {
	var out struct {
		Invitation *Invitation `json:"invitation"`
	}
	resp, err := s.client.post(ctx, "organization/members/invite", params, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return out.Invitation, resp, nil
}

// UpdateMember replaces a member's assigned roles.
//
// Scope: PermManageTeam; the member needs the manage-team permission, a key
// acts only while the member who created it still manages the team, and a
// session needs a recently confirmed sign-in (see [AuthService.Reauth]).
func (s *OrganizationService) UpdateMember(ctx context.Context, id string, params *UpdateMemberParams, opts ...RequestOption) (*Member, *Response, error) {
	return send[Member](ctx, s.client.patch, "organization/members/"+url.PathEscape(id), params, opts)
}

// RemoveMember removes a member from the workspace.
//
// Scope: PermManageTeam; the member needs the manage-team permission, a key
// acts only while the member who created it still manages the team, and a
// session needs a recently confirmed sign-in (see [AuthService.Reauth]).
func (s *OrganizationService) RemoveMember(ctx context.Context, id string, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, "organization/members/"+url.PathEscape(id), opts...)
}

// TransferOwnership hands the workspace to another member. Only the current
// owner may call it.
func (s *OrganizationService) TransferOwnership(ctx context.Context, newOwnerUserID string, opts ...RequestOption) (*Response, error) {
	body := struct {
		NewOwnerUserID string `json:"new_owner_user_id"`
	}{NewOwnerUserID: newOwnerUserID}
	return s.client.post(ctx, "organization/transfer-ownership", body, nil, opts...)
}

// --- roles ---

// Roles returns the workspace's custom roles.
//
// Scope: PermReadTeam.
func (s *OrganizationService) Roles(ctx context.Context, opts ...RequestOption) ([]Role, *Response, error) {
	return fetchData[Role](ctx, s.client, "organization/roles", opts)
}

// CreateRole adds a custom role.
//
// Scope: PermManageTeam; the member needs the manage-team permission, a key
// acts only while the member who created it still manages the team, and a
// session needs a recently confirmed sign-in (see [AuthService.Reauth]).
func (s *OrganizationService) CreateRole(ctx context.Context, params *RoleCreateParams, opts ...RequestOption) (*Role, *Response, error) {
	return send[Role](ctx, s.client.post, "organization/roles", params, opts)
}

// UpdateRole edits a custom role. Changes propagate to every member holding it.
//
// Scope: PermManageTeam; the member needs the manage-team permission, a key
// acts only while the member who created it still manages the team, and a
// session needs a recently confirmed sign-in (see [AuthService.Reauth]).
func (s *OrganizationService) UpdateRole(ctx context.Context, id string, params *RoleUpdateParams, opts ...RequestOption) (*Role, *Response, error) {
	return send[Role](ctx, s.client.patch, "organization/roles/"+url.PathEscape(id), params, opts)
}

// DeleteRole removes a custom role.
//
// Scope: PermManageTeam; the member needs the manage-team permission, a key
// acts only while the member who created it still manages the team, and a
// session needs a recently confirmed sign-in (see [AuthService.Reauth]).
func (s *OrganizationService) DeleteRole(ctx context.Context, id string, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, "organization/roles/"+url.PathEscape(id), opts...)
}

// --- invitations ---

// Invitations returns the workspace's pending invitations.
//
// Scope: PermManageTeam; the member needs the manage-team permission, a key
// acts only while the member who created it still manages the team.
func (s *OrganizationService) Invitations(ctx context.Context, opts ...RequestOption) ([]Invitation, *Response, error) {
	return fetchData[Invitation](ctx, s.client, "organization/invitations", opts)
}

// CancelInvitation withdraws a pending invitation.
//
// Scope: PermManageTeam; the member needs the manage-team permission, a key
// acts only while the member who created it still manages the team.
func (s *OrganizationService) CancelInvitation(ctx context.Context, id string, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, "organization/invitations/"+url.PathEscape(id), opts...)
}

// InvitationLink returns the invite token for a pending invitation, so it can
// be shared out of band. Treat it as a credential: anyone holding it can join.
//
// Scope: PermManageTeam; the member needs the manage-team permission, a key
// acts only while the member who created it still manages the team.
func (s *OrganizationService) InvitationLink(ctx context.Context, id string, opts ...RequestOption) (string, *Response, error) {
	var out struct {
		Token string `json:"token"`
	}
	resp, err := s.client.get(ctx, "organization/invitations/"+url.PathEscape(id)+"/link", &out, opts...)
	if err != nil {
		return "", resp, err
	}
	return out.Token, resp, nil
}

// MyInvitations returns the invitations awaiting the caller across every
// workspace.
func (s *OrganizationService) MyInvitations(ctx context.Context, opts ...RequestOption) ([]Invitation, *Response, error) {
	return fetchData[Invitation](ctx, s.client, "invitations", opts)
}

// PreviewInvitation resolves an invite token to the workspace it points at,
// before the caller commits to joining. It needs no credentials: the token is
// the capability. The answer is the safe public view — see [InvitationPreview]
// — not the workspace-side [Invitation] row.
func (s *OrganizationService) PreviewInvitation(ctx context.Context, token string, opts ...RequestOption) (*InvitationPreview, *Response, error) {
	q := url.Values{"token": {token}}
	return fetch[InvitationPreview](ctx, s.client, withQuery("invitations/lookup", q), opts)
}

// AcceptInvitation joins the workspace an invite token points at.
func (s *OrganizationService) AcceptInvitation(ctx context.Context, token string, opts ...RequestOption) (*Member, *Response, error) {
	body := struct {
		Token string `json:"token"`
	}{Token: token}
	var out struct {
		Member *Member `json:"member"`
	}
	resp, err := s.client.post(ctx, "invitations/accept", body, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return out.Member, resp, nil
}

// --- plan limit increases ---

// Limit-request states returned in [LimitRequest.Status].
const (
	LimitRequestPending   = "pending"
	LimitRequestApproved  = "approved"
	LimitRequestRejected  = "rejected"
	LimitRequestCancelled = "cancelled" //nolint:misspell // wire value: the API sends "cancelled" here
)

// Ceilings a limit increase can be requested for, in
// [LimitRequestParams.Field] and [LimitRequest.Field].
const (
	LimitFieldMaxCampaigns       = "max_campaigns"
	LimitFieldMaxActiveCampaigns = "max_active_campaigns"
	LimitFieldMaxTeamMembers     = "max_team_members"
	LimitFieldMaxEmailAccounts   = "max_email_accounts"
	LimitFieldMaxContacts        = "max_contacts"
	LimitFieldDailyCampaignLimit = "daily_campaign_limit"
)

// LimitRequest is an ask for a higher plan ceiling, pending review.
type LimitRequest struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organization_id"`
	// Field names the ceiling being raised: one of the LimitField*
	// constants.
	Field string `json:"field"`
	// CurrentEffective is what the limit was when the request was filed, so a
	// reviewer sees what the asker was looking at.
	CurrentEffective int    `json:"current_effective"`
	Requested        int    `json:"requested"`
	Reason           string `json:"reason"`
	// Status is one of the LimitRequest* constants.
	Status      string    `json:"status"`
	SubmittedBy string    `json:"submitted_by"`
	SubmittedAt time.Time `json:"submitted_at"`

	ReviewedBy  *string    `json:"reviewed_by,omitempty"`
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
	ReviewNotes string     `json:"review_notes,omitempty"`
}

// LimitRequestParams asks for a higher ceiling. Field is one of the
// LimitField* constants, Requested must exceed the current effective limit,
// and Reason (up to 2000 characters) is required. A mailbox request on a
// workspace whose allowance is unlimited is refused.
type LimitRequestParams struct {
	Field     string `json:"field"`
	Requested int    `json:"requested"`
	Reason    string `json:"reason"`
}

// LimitRequests returns the workspace's limit-increase requests.
func (s *OrganizationService) LimitRequests(ctx context.Context, orgID string, opts ...RequestOption) ([]LimitRequest, *Response, error) {
	return fetchData[LimitRequest](ctx, s.client, "organization/"+url.PathEscape(orgID)+"/limit-requests", opts)
}

// RequestLimitIncrease files a request to raise one plan ceiling.
func (s *OrganizationService) RequestLimitIncrease(ctx context.Context, orgID string, params *LimitRequestParams, opts ...RequestOption) (*LimitRequest, *Response, error) {
	return send[LimitRequest](ctx, s.client.post, "organization/"+url.PathEscape(orgID)+"/limit-requests", params, opts)
}

// CancelLimitRequest withdraws a pending request. Only its submitter may.
func (s *OrganizationService) CancelLimitRequest(ctx context.Context, id string, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, "limit-requests/"+url.PathEscape(id), opts...)
}

// Risk returns the workspace's sending posture: whether volume is capped or
// stopped, and why. Any member may read it; a workspace whose sending is
// limited should be able to see that it is.
func (s *OrganizationService) Risk(ctx context.Context, opts ...RequestOption) (*OrgRisk, *Response, error) {
	return fetch[OrgRisk](ctx, s.client, "organization/current/risk", opts)
}

// --- workspace archives ---
//
// A workspace archive is one file holding everything a workspace owns, for
// moving it between instances. Every route here is owner-only: an export with
// credentials holds every mailbox password in the workspace, and an import
// rewrites the workspace wholesale, so both sit at the level of deleting it.
// A non-owner gets 403. On an instance without the transfer service the
// exports and imports lists are empty and everything else is 400 or 404.

// TransferGroups returns the data groups an archive can carry and the rules
// around one: format version, passphrase floor, export retention.
func (s *OrganizationService) TransferGroups(ctx context.Context, opts ...RequestOption) (*OrgTransferCatalog, *Response, error) {
	return fetch[OrgTransferCatalog](ctx, s.client, "organization/current/transfer/groups", opts)
}

// CreateExport starts an archive build in the background and returns the job
// (202). Poll it with [OrganizationService.Export] until
// [OrgExportJob.Terminal], then fetch the file with
// [OrganizationService.DownloadExport]. Owner-only.
func (s *OrganizationService) CreateExport(ctx context.Context, params *OrgExportParams, opts ...RequestOption) (*OrgExportJob, *Response, error) {
	if params == nil {
		params = &OrgExportParams{}
	}
	return send[OrgExportJob](ctx, s.client.post, "organization/current/export", params, opts)
}

// Exports returns the workspace's recent archive builds, including expired
// ones. Owner-only.
func (s *OrganizationService) Exports(ctx context.Context, opts ...RequestOption) ([]OrgExportJob, *Response, error) {
	return fetchData[OrgExportJob](ctx, s.client, "organization/current/export", opts)
}

// Export returns one archive build, for progress polling. Owner-only.
func (s *OrganizationService) Export(ctx context.Context, id string, opts ...RequestOption) (*OrgExportJob, *Response, error) {
	return fetch[OrgExportJob](ctx, s.client, "organization/current/export/"+url.PathEscape(id), opts)
}

// DownloadExport streams a completed archive (a zip) into w. The response
// carries the size in Content-Length and the digest in X-Archive-SHA256, so
// the copy can be verified against [OrgExportJob.ArchiveSHA256]. A job that
// has not completed, or whose archive has expired, answers 404. Owner-only,
// and audited. The download is not retried, so a failure mid-stream leaves w
// partially written.
func (s *OrganizationService) DownloadExport(ctx context.Context, id string, w io.Writer, opts ...RequestOption) (*Response, error) {
	if w == nil {
		return nil, errors.New("warmbly: a writer is required to download an export")
	}
	return s.client.get(ctx, "organization/current/export/"+url.PathEscape(id)+"/download", w, opts...)
}

// DeleteExport removes an archive and its stored file. Owner-only.
func (s *OrganizationService) DeleteExport(ctx context.Context, id string, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, "organization/current/export/"+url.PathEscape(id), opts...)
}

// PreflightImport uploads an archive and reports what applying it would do —
// what it holds, which rows conflict, which members are unknown — without
// writing anything. Pass the passphrase the archive was exported with to
// learn whether its secrets unseal; an empty one is fine. The upload is
// multipart and buffered in memory. Owner-only.
func (s *OrganizationService) PreflightImport(ctx context.Context, file *FileUpload, passphrase string, opts ...RequestOption) (*OrgImportPreflight, *Response, error) {
	fields := map[string]string{}
	if passphrase != "" {
		fields["passphrase"] = passphrase
	}
	out := new(OrgImportPreflight)
	resp, err := s.client.postMultipart(ctx, "organization/current/import/preflight", "file", file, fields, out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CreateImport uploads an archive and applies it to the current workspace in
// the background, returning the job (202). Poll it with
// [OrganizationService.Import]. Run [OrganizationService.PreflightImport]
// first: an import is irreversible. The upload is multipart (the archive as
// the file, the options as a JSON form field) and buffered in memory.
// Owner-only.
func (s *OrganizationService) CreateImport(ctx context.Context, file *FileUpload, params *OrgImportParams, opts ...RequestOption) (*OrgImportJob, *Response, error) {
	fields := map[string]string{}
	if params != nil {
		if params.Passphrase != "" {
			fields["passphrase"] = params.Passphrase
		}
		if len(params.Groups) > 0 || params.ConflictStrategy != "" {
			raw, err := json.Marshal(params)
			if err != nil {
				return nil, nil, err
			}
			fields["options"] = string(raw)
		}
	}
	out := new(OrgImportJob)
	resp, err := s.client.postMultipart(ctx, "organization/current/import", "file", file, fields, out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Imports returns the workspace's recent imports. Owner-only.
func (s *OrganizationService) Imports(ctx context.Context, opts ...RequestOption) ([]OrgImportJob, *Response, error) {
	return fetchData[OrgImportJob](ctx, s.client, "organization/current/import", opts)
}

// Import returns one import, for progress polling. Owner-only.
func (s *OrganizationService) Import(ctx context.Context, id string, opts ...RequestOption) (*OrgImportJob, *Response, error) {
	return fetch[OrgImportJob](ctx, s.client, "organization/current/import/"+url.PathEscape(id), opts)
}

// --- danger zone ---

// DangerZone returns the workspace's deletion state and the confirmation
// phrase required to schedule one.
func (s *OrganizationService) DangerZone(ctx context.Context, opts ...RequestOption) (*DangerZoneStatus, *Response, error) {
	return fetch[DangerZoneStatus](ctx, s.client, "organization/current/danger-zone", opts)
}

// ScheduleDeletion schedules the workspace for a delayed hard delete. It is
// owner-only, and Confirmation must match
// [DangerZoneStatus.ConfirmationHint] — the workspace name.
func (s *OrganizationService) ScheduleDeletion(ctx context.Context, params *ScheduleDeletionParams, opts ...RequestOption) (*ScheduledDeletion, *Response, error) {
	return send[ScheduledDeletion](ctx, s.client.post, "organization/current/danger-zone/delete", params, opts)
}

// CancelDeletion cancels a pending workspace deletion.
func (s *OrganizationService) CancelDeletion(ctx context.Context, reason string, opts ...RequestOption) (*Response, error) {
	body := struct {
		Reason string `json:"reason,omitempty"`
	}{Reason: reason}
	return s.client.deleteBody(ctx, "organization/current/danger-zone/delete", body, opts...)
}

// --- agency ---

// LeaveAgency takes the workspace out of the agency it is a client of
// ([OrganizationWithLimits.Agency]). Only the workspace's owner may call it
// (403 "agency_leave_not_owner" otherwise), and it needs a recently confirmed
// session (see [AuthService.Reauth]). An owner who also owns the agency may
// leave too; older servers refused that with 409
// [ErrCodeAgencyLeaveAgencyOwner]. Leaving lets a client workspace choose its
// own plan. A workspace that is no agency's client answers 204 too. Answers
// 204.
func (s *OrganizationService) LeaveAgency(ctx context.Context, opts ...RequestOption) (*Response, error) {
	return s.client.post(ctx, "organization/agency/leave", nil, nil, opts...)
}

// --- white-label brand ---

// Where a brand resolution came from, for [BrandResolution.Source]. Other
// values may appear.
const (
	// BrandSourceWorkspace: the workspace's own brand.
	BrandSourceWorkspace = "workspace"
	// BrandSourceAgency: the brand of the agency the workspace is a client of.
	BrandSourceAgency = "agency"
	// BrandSourceDeployment: the instance's own brand; nothing overrides it.
	BrandSourceDeployment = "deployment"
)

// BrandSettings is one stored brand. Empty fields mean nothing was set.
type BrandSettings struct {
	DisplayName string `json:"display_name"`
	LogoURL     string `json:"logo_url"`
	// AccentColor is a #rrggbb value.
	AccentColor string `json:"accent_color"`
	WebsiteURL  string `json:"website_url"`
	// HidePoweredBy removes the instance's attribution from public pages; it
	// takes effect only on a plan with full white-label.
	HidePoweredBy bool      `json:"hide_powered_by"`
	UpdatedAt     time.Time `json:"updated_at"`
	UpdatedBy     *string   `json:"updated_by,omitempty"`
}

// PoweredBy is the instance's attribution line.
type PoweredBy struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

// PortalTheme is how an agency's portal looks beyond its name, logo and
// accent. Empty fields mean the default. A workspace's own brand carries none;
// it appears on an [EffectiveBrand] inherited from an agency.
type PortalTheme struct {
	// Font is "system", "geometric" or "serif".
	Font string `json:"font,omitempty"`
	// Corners is "sharp" or "round".
	Corners string `json:"corners,omitempty"`
	// Appearance is "light" or "dark".
	Appearance string `json:"appearance,omitempty"`
	// SignInLayout is "split" or "cover".
	SignInLayout string `json:"sign_in_layout,omitempty"`
	// SignInBackground is "accent", "dark" or "image".
	SignInBackground string `json:"sign_in_background,omitempty"`
	SignInHeading    string `json:"sign_in_heading,omitempty"`
	SignInMessage    string `json:"sign_in_message,omitempty"`
	SupportEmail     string `json:"support_email,omitempty"`
	SupportURL       string `json:"support_url,omitempty"`
	TermsURL         string `json:"terms_url,omitempty"`
	PrivacyURL       string `json:"privacy_url,omitempty"`
}

// EffectiveBrand is the brand a workspace's public pages actually show.
type EffectiveBrand struct {
	Name        string `json:"name"`
	LogoURL     string `json:"logo_url,omitempty"`
	AccentColor string `json:"accent_color,omitempty"`
	WebsiteURL  string `json:"website_url,omitempty"`
	// IconURL, SignInImageURL and Theme come only from an agency's brand.
	IconURL        string       `json:"icon_url,omitempty"`
	SignInImageURL string       `json:"sign_in_image_url,omitempty"`
	Theme          *PortalTheme `json:"theme,omitempty"`
	// PoweredBy is the instance's attribution; nil when the brand removed it
	// or the instance configured none.
	PoweredBy *PoweredBy `json:"powered_by,omitempty"`
}

// BrandResolution is which brand won and why.
type BrandResolution struct {
	Brand EffectiveBrand `json:"brand"`
	// Source is one of the BrandSource* constants.
	Source string `json:"source"`
	// AgencyID is the agency the workspace is a client of, whether or not its
	// brand is the one shown.
	AgencyID *string `json:"agency_id,omitempty"`
	// PortalHost is the agency's verified portal domain; empty when none.
	PortalHost string `json:"portal_host,omitempty"`
	// FullWhiteLabel reports whether "Powered by" may be removed.
	FullWhiteLabel bool `json:"full_white_label"`
}

// WorkspaceBrand is the workspace's white-label state: what it stored, what
// it would inherit, and what its public pages show.
type WorkspaceBrand struct {
	// Brand is what the workspace stored; empty fields mean it stored nothing.
	Brand BrandSettings `json:"brand"`
	// Inherited is the agency's brand the workspace shows when it sets none;
	// nil when there is no agency brand.
	Inherited *BrandSettings  `json:"inherited,omitempty"`
	Effective BrandResolution `json:"effective"`
	// PortalHost is the host connect links and reports are built on;
	// PortalSource is "agency" for an agency's verified domain, else
	// "shared".
	PortalHost   string `json:"portal_host"`
	PortalSource string `json:"portal_source"`
	// PortalBaseURL is PortalHost as an origin, for embed snippets.
	PortalBaseURL string `json:"portal_base_url"`
	// PoweredBy is the instance's attribution whether or not this brand hides
	// it; nil when the instance configured none.
	PoweredBy *PoweredBy `json:"powered_by,omitempty"`
}

// WorkspaceBrandParams replaces the workspace's brand whole: a field left
// empty is cleared. The logo is set separately with
// [OrganizationService.UploadBrandLogo].
type WorkspaceBrandParams struct {
	DisplayName string `json:"display_name"`
	// AccentColor is a hex color such as "#0284c7" (400
	// "invalid_accent_color" otherwise).
	AccentColor string `json:"accent_color"`
	// WebsiteURL is a full https:// address (400 "invalid_website_url"
	// otherwise).
	WebsiteURL string `json:"website_url"`
	// HidePoweredBy needs a plan with full white-label to turn on (403
	// "white_label_not_entitled").
	HidePoweredBy bool `json:"hide_powered_by"`
}

// Brand returns the workspace's white-label brand. Any member may read it.
func (s *OrganizationService) Brand(ctx context.Context, opts ...RequestOption) (*WorkspaceBrand, *Response, error) {
	return fetch[WorkspaceBrand](ctx, s.client, "organization/brand", opts)
}

// UpdateBrand replaces the workspace's brand and returns the result. It is a
// full-state write, so a retry is safe. Needs the manage-settings
// permission ([OrgPermManageSettings]).
func (s *OrganizationService) UpdateBrand(ctx context.Context, params *WorkspaceBrandParams, opts ...RequestOption) (*WorkspaceBrand, *Response, error) {
	return send[WorkspaceBrand](ctx, s.client.put, "organization/brand", params, opts)
}

// ResetBrand clears the workspace's brand, logo included, so it falls back
// to its agency's brand or the instance's. Needs the manage-settings
// permission ([OrgPermManageSettings]).
func (s *OrganizationService) ResetBrand(ctx context.Context, opts ...RequestOption) (*WorkspaceBrand, *Response, error) {
	return deleteFor[WorkspaceBrand](ctx, s.client, "organization/brand", opts)
}

// UploadBrandLogo sets the brand's logo and returns the brand. The image is
// sent as the multipart field "file" and must be a PNG or JPEG, at most 2 MB
// and 1024 pixels on a side. The previous logo is deleted. Needs the
// manage-settings permission ([OrgPermManageSettings]).
func (s *OrganizationService) UploadBrandLogo(ctx context.Context, file *FileUpload, opts ...RequestOption) (*WorkspaceBrand, *Response, error) {
	out := new(WorkspaceBrand)
	resp, err := s.client.postMultipart(ctx, "organization/brand/logo", "file", file, nil, out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// DeleteBrandLogo removes the brand's logo and returns the brand. Needs the
// manage-settings permission ([OrgPermManageSettings]).
func (s *OrganizationService) DeleteBrandLogo(ctx context.Context, opts ...RequestOption) (*WorkspaceBrand, *Response, error) {
	return deleteFor[WorkspaceBrand](ctx, s.client, "organization/brand/logo", opts)
}

// InboxReplyRules are fixed replies the inbox agent sends on its own to
// interested campaign leads. Each non-empty reply is the exact text sent for
// its kind of answer, up to 2,000 characters of plain text; an empty one sends
// nothing. Automatic replies wait at least 30 seconds, during which
// [UniboxService.DiscardAgentDraft] stops them.
type InboxReplyRules struct {
	// OtherConversations also answers outside campaigns.
	OtherConversations bool `json:"other_conversations,omitempty"`
	// Interested answers a lead who shows interest, Details one who asks for
	// more, and Meeting one who wants to talk, followed by BookingURL.
	Interested string `json:"interested,omitempty"`
	Details    string `json:"details,omitempty"`
	Meeting    string `json:"meeting,omitempty"`
	// BookingURL is an https link. It goes with Meeting: set both or neither.
	BookingURL string `json:"booking_url,omitempty"`
	// PipelineID and StageID move the lead's deal to an open stage of a
	// Warmbly pipeline. Set both or neither.
	PipelineID *string `json:"pipeline_id,omitempty"`
	StageID    *string `json:"stage_id,omitempty"`
}
