package warmbly

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"time"
)

// SocialService is the social accounts add-on: LinkedIn, Instagram, WhatsApp,
// Telegram and Facebook accounts run through GraphKit on the instance's store
// connection, their conversations, and LinkedIn lead search.
//
// Every route accepts a session, an API key, an OAuth token, or an agency key
// acting in a client workspace (see [WithAgencyOrganization]), needs a current
// workspace and counts against the write rate limit. A key or token needs
// [PermReadSocial] to read and [PermManageSocial] to change anything; the
// member behind the call also needs the workspace permission named on each
// method, checked on every request. Anything that charges or removes a seat
// also needs manage-billing ([OrgPermManageBilling]), and the two calls marked
// "fresh sign-in" need a recent sign-in from a session (see
// [AuthService.Reauth]), which API keys and OAuth tokens skip.
//
// When the instance has no GraphKit connection, [SocialService.Status]
// answers Available false and every other call fails with 503
// [ErrCodeSocialUnavailable].
//
// Money is integer micro-USD (1000000 is $1.00) in every field ending in
// Micros. IDs Warmbly assigns (accounts, conversations, messages, saved
// searches, imports) are UUIDs; connect sessions ("scs_…"), link sessions
// ("sls_…") and recordings ("aud_…") are GraphKit's.
//
// Changes reach the realtime gateway as SOCIAL_ACCOUNT_UPDATED,
// SOCIAL_CONNECTION_UPDATED, SOCIAL_LINK_UPDATED, SOCIAL_MESSAGE,
// SOCIAL_IMPORT_UPDATED and SOCIAL_ACTION_UPDATED events.
type SocialService service

// --- shared enums ---------------------------------------------------------

// SocialChannel is a social network. The list is open: a value this SDK does
// not name decodes unchanged.
type SocialChannel string

// Values for [SocialChannel], in the order the dashboard shows them.
const (
	SocialLinkedIn  SocialChannel = "linkedin"
	SocialInstagram SocialChannel = "instagram"
	SocialWhatsApp  SocialChannel = "whatsapp"
	SocialTelegram  SocialChannel = "telegram"
	SocialFacebook  SocialChannel = "facebook"
)

// SocialConsentBasis is what outreach on a consent channel (WhatsApp,
// Telegram, Facebook; see [SocialChannelSpec.ConsentRequired]) rests on.
// Which bases a channel accepts is in [SocialChannelSpec.ConsentBases].
type SocialConsentBasis string

// Values for [SocialConsentBasis].
const (
	SocialConsentOptIn                SocialConsentBasis = "opt_in"
	SocialConsentExistingConversation SocialConsentBasis = "existing_conversation"
	SocialConsentImportedWithConsent  SocialConsentBasis = "imported_with_consent"
	// SocialConsentFriend is accepted on Facebook only.
	SocialConsentFriend SocialConsentBasis = "friend"
)

// SocialActionType is a social step action as GraphKit names it. Which
// actions a channel offers is in [SocialChannelSpec.Actions]; the keys of
// [SocialAccount.Limits] and [SocialAccount.Capabilities] are these too.
type SocialActionType string

// Values for [SocialActionType].
const (
	SocialActionInvite         SocialActionType = "invite"
	SocialActionMessage        SocialActionType = "message"
	SocialActionInmail         SocialActionType = "inmail"
	SocialActionVoiceNote      SocialActionType = "voice_note"
	SocialActionProfileVisit   SocialActionType = "profile_visit"
	SocialActionFollow         SocialActionType = "follow"
	SocialActionLikePost       SocialActionType = "like_post"
	SocialActionCommentPost    SocialActionType = "comment_post"
	SocialActionEndorse        SocialActionType = "endorse"
	SocialActionWithdrawInvite SocialActionType = "withdraw_invite"
)

// SocialActionStatus is the state of one social step queued for one contact
// ([SocialActionRecord.Status]).
type SocialActionStatus string

// Values for [SocialActionStatus]. Pending is reserved in Warmbly and not yet
// queued at GraphKit.
const (
	SocialActionPending   SocialActionStatus = "pending"
	SocialActionQueued    SocialActionStatus = "queued"
	SocialActionRunning   SocialActionStatus = "running"
	SocialActionSucceeded SocialActionStatus = "succeeded"
	SocialActionSkipped   SocialActionStatus = "skipped"
	SocialActionFailed    SocialActionStatus = "failed"
	SocialActionCancelled SocialActionStatus = "cancelled" //nolint:misspell // wire value
	SocialActionExpired   SocialActionStatus = "expired"
)

// SocialReaction is the reaction a like_post step leaves. Which a channel
// offers is in [SocialChannelSpec.Reactions]; Instagram and Facebook offer
// only like.
type SocialReaction string

// Values for [SocialReaction].
const (
	SocialReactionLike       SocialReaction = "like"
	SocialReactionCelebrate  SocialReaction = "celebrate"
	SocialReactionSupport    SocialReaction = "support"
	SocialReactionLove       SocialReaction = "love"
	SocialReactionInsightful SocialReaction = "insightful"
	SocialReactionFunny      SocialReaction = "funny"
)

// SocialIfMissing is what a social step does with a contact it cannot reach
// (no handle on the channel, or no consent basis where one is needed).
type SocialIfMissing string

// Values for [SocialIfMissing]. Empty means skip.
const (
	// SocialIfMissingSkip skips the step and moves the contact on.
	SocialIfMissingSkip SocialIfMissing = "skip"
	// SocialIfMissingStop takes the contact out of the campaign.
	SocialIfMissingStop SocialIfMissing = "stop"
)

// SocialVoiceMode is where a voice note's audio comes from.
type SocialVoiceMode string

// Values for [SocialVoiceMode].
const (
	// SocialVoiceRecording sends a recording uploaded with
	// [SocialService.UploadAudio].
	SocialVoiceRecording SocialVoiceMode = "recording"
	// SocialVoiceWritten reads a script in the account's voice; it needs
	// [SocialAccount.Voice] to be available.
	SocialVoiceWritten SocialVoiceMode = "written"
)

// SocialSignal is something a branch can check on a social channel, listed
// per channel in [SocialChannelSpec.Signals].
type SocialSignal string

// Values for [SocialSignal]. Only LinkedIn offers more than replied.
const (
	SocialSignalReplied       SocialSignal = "replied"
	SocialSignalConnected     SocialSignal = "connected"
	SocialSignalInvitePending SocialSignal = "invite_pending"
	SocialSignalOpenProfile   SocialSignal = "open_profile"
)

// SocialMode is how a workspace holds social accounts.
type SocialMode string

// Values for [SocialMode].
const (
	// SocialModeNone: no account connected and no GraphKit workspace linked.
	SocialModeNone SocialMode = "none"
	// SocialModeManaged: accounts on Warmbly's GraphKit workspace, billed per
	// seat from the Warmbly balance.
	SocialModeManaged SocialMode = "managed"
	// SocialModeLinked: the customer's own GraphKit workspace is linked and
	// bills its seats.
	SocialModeLinked SocialMode = "linked"
)

// SocialPriceTier is the seat price the workspace's plan sets.
type SocialPriceTier string

// Values for [SocialPriceTier].
const (
	SocialTierStandard  SocialPriceTier = "standard"
	SocialTierAgency    SocialPriceTier = "agency"
	SocialTierAgencyPro SocialPriceTier = "agency_pro"
)

// SocialBuyBlockedReason is why a workspace cannot take a managed seat.
type SocialBuyBlockedReason string

// Values for [SocialBuyBlockedReason].
const (
	SocialBuyBlockedPlanRequired   SocialBuyBlockedReason = "plan_required"
	SocialBuyBlockedPartnerManaged SocialBuyBlockedReason = "partner_managed"
)

// SocialAuthMethod is how an account signs in. Which a channel takes is in
// [SocialChannelSpec.AuthMethods].
type SocialAuthMethod string

// Values for [SocialAuthMethod].
const (
	SocialAuthPassword    SocialAuthMethod = "password"
	SocialAuthCookie      SocialAuthMethod = "cookie"
	SocialAuthQR          SocialAuthMethod = "qr"
	SocialAuthPairingCode SocialAuthMethod = "pairing_code"
)

// SocialConnectStatus is where a connect session is.
type SocialConnectStatus string

// Values for [SocialConnectStatus]. Succeeded, failed, canceled and expired
// are final.
const (
	SocialConnectSignIn     SocialConnectStatus = "sign_in"
	SocialConnectCheckpoint SocialConnectStatus = "checkpoint"
	SocialConnectSucceeded  SocialConnectStatus = "succeeded"
	SocialConnectFailed     SocialConnectStatus = "failed"
	SocialConnectCancelled  SocialConnectStatus = "cancelled" //nolint:misspell // wire value
	SocialConnectExpired    SocialConnectStatus = "expired"
)

// Ended reports a final status: the session will not change again.
func (s SocialConnectStatus) Ended() bool {
	switch s {
	case SocialConnectSucceeded, SocialConnectFailed, SocialConnectCancelled, SocialConnectExpired:
		return true
	}
	return false
}

// SocialConnectKind says whether a session connects a new account or
// reconnects an existing one.
type SocialConnectKind string

// Values for [SocialConnectKind].
const (
	SocialConnectKindConnect   SocialConnectKind = "connect"
	SocialConnectKindReconnect SocialConnectKind = "reconnect"
)

// SocialCheckpointType is what a connect session waits for.
type SocialCheckpointType string

// Values for [SocialCheckpointType].
const (
	SocialCheckpointTwoFactor      SocialCheckpointType = "two_factor"
	SocialCheckpointOTP            SocialCheckpointType = "otp"
	SocialCheckpointOTPOrApp       SocialCheckpointType = "otp_or_app"
	SocialCheckpointAppApproval    SocialCheckpointType = "app_approval"
	SocialCheckpointPhoneNumber    SocialCheckpointType = "phone_number"
	SocialCheckpointCaptcha        SocialCheckpointType = "captcha"
	SocialCheckpointChooseContract SocialCheckpointType = "choose_contract"
	SocialCheckpointChooseMethod   SocialCheckpointType = "choose_method"
	SocialCheckpointUnsupported    SocialCheckpointType = "unsupported"
	// SocialCheckpointQRCode carries a rotating [SocialCheckpoint.QRCode];
	// poll the session about every 2 seconds until it moves on.
	SocialCheckpointQRCode SocialCheckpointType = "qr_code"
	// SocialCheckpointPairingCode carries [SocialCheckpoint.PairingCode] to
	// enter in WhatsApp.
	SocialCheckpointPairingCode SocialCheckpointType = "pairing_code"
	// SocialCheckpointLoading takes no answer and moves on by itself.
	SocialCheckpointLoading SocialCheckpointType = "loading"
	// SocialCheckpointEncryptedHistory asks how to unlock Facebook's
	// end-to-end encrypted chats; answer with a choice and a secret.
	SocialCheckpointEncryptedHistory SocialCheckpointType = "encrypted_history"
)

// SocialAccountStatus is a social account's state.
type SocialAccountStatus string

// Values for [SocialAccountStatus].
const (
	SocialAccountConnecting        SocialAccountStatus = "connecting"
	SocialAccountActive            SocialAccountStatus = "active"
	SocialAccountReconnectRequired SocialAccountStatus = "reconnect_required"
	SocialAccountRestricted        SocialAccountStatus = "restricted"
	SocialAccountPaused            SocialAccountStatus = "paused"
	SocialAccountDisconnected      SocialAccountStatus = "disconnected"
	SocialAccountRemoved           SocialAccountStatus = "removed"
)

// SocialLicense is a LinkedIn product an account holds.
type SocialLicense string

// Values for [SocialLicense].
const (
	SocialLicensePremium        SocialLicense = "premium"
	SocialLicenseSalesNavigator SocialLicense = "sales_navigator"
	SocialLicenseRecruiter      SocialLicense = "recruiter"
)

// SocialBillingMode is who pays an account's seat.
type SocialBillingMode string

// Values for [SocialBillingMode].
const (
	// SocialBillingStore is paid monthly from the Warmbly balance.
	SocialBillingStore SocialBillingMode = "store"
	// SocialBillingLinked is paid by the customer's linked GraphKit plan.
	SocialBillingLinked SocialBillingMode = "linked"
)

// SocialSearchSource is the LinkedIn product a lead search runs on.
type SocialSearchSource string

// Values for [SocialSearchSource].
const (
	SocialSourceSalesNavigatorLeads    SocialSearchSource = "sales_navigator_leads"
	SocialSourceSalesNavigatorAccounts SocialSearchSource = "sales_navigator_accounts"
	SocialSourceClassicPeople          SocialSearchSource = "classic_people"
	SocialSourceRecruiterPeople        SocialSearchSource = "recruiter_people"
)

// SocialOutreach is how far the workspace has got with a search hit.
type SocialOutreach string

// Values for [SocialOutreach].
const (
	SocialOutreachNone          SocialOutreach = "none"
	SocialOutreachInvitePending SocialOutreach = "invite_pending"
	SocialOutreachConnected     SocialOutreach = "connected"
	SocialOutreachMessaged      SocialOutreach = "messaged"
	SocialOutreachReplied       SocialOutreach = "replied"
)

// SocialImportStatus is the state of a background LinkedIn import.
type SocialImportStatus string

// Values for [SocialImportStatus].
const (
	SocialImportQueued  SocialImportStatus = "queued"
	SocialImportRunning SocialImportStatus = "running"
	SocialImportDone    SocialImportStatus = "done"
	SocialImportFailed  SocialImportStatus = "failed"
)

// SocialMessageDirection says who sent a message.
type SocialMessageDirection string

// Values for [SocialMessageDirection].
const (
	SocialInbound  SocialMessageDirection = "inbound"
	SocialOutbound SocialMessageDirection = "outbound"
)

// --- contact and campaign mirrors ----------------------------------------

// ContactSocialIdentity is a contact's handle on one channel and the consent
// basis for outreach there.
type ContactSocialIdentity struct {
	// Handle is a LinkedIn profile URL or public id, an Instagram username, a
	// WhatsApp number in E.164 form, a Telegram username, t.me link or numeric
	// id, or a numeric Facebook id. The server stores its normalized form.
	Handle string `json:"handle"`
	// ConsentBasis is required for outreach on a consent channel; nil when
	// none was recorded.
	ConsentBasis *SocialConsentBasis `json:"consent_basis"`
	// ConsentRecordedAt is when the basis was set. Read only.
	ConsentRecordedAt *time.Time `json:"consent_recorded_at,omitempty"`
}

// ContactSocial is a contact's identities keyed by channel ([SocialChannel]
// values); channels the contact has no handle on are absent.
type ContactSocial map[string]ContactSocialIdentity

// ContactSocialPatch sets identities keyed by channel. A nil value (or an
// empty handle) clears that channel; absent channels are unchanged. A handle
// that names nobody on its channel answers 400 [ErrCodeInvalidSocialHandle].
type ContactSocialPatch map[string]*ContactSocialIdentity

// Social step bounds beyond the channel catalog.
const (
	// SocialMaxVariants is the most A/B variants a step takes.
	SocialMaxVariants = 4
	// SocialMaxComments is the most comments a comment_post step takes.
	SocialMaxComments = 10
	// SocialBaseVariantID names a step's own copy among its variants; a
	// variant may not use it, and [SocialStep.Winner] may.
	SocialBaseVariantID = "a"
)

// SocialVoice is a voice note step's audio: an uploaded recording or a script
// read in the account's voice.
type SocialVoice struct {
	Mode SocialVoiceMode `json:"mode"`
	// AudioID is the recording ([SocialAudio.ID]) for
	// [SocialVoiceRecording].
	AudioID string `json:"audio_id,omitempty"`
	// DurationSeconds is the recording's length, at most the channel's
	// [SocialChannelSpec.VoiceNoteMaxSeconds].
	DurationSeconds int `json:"duration_seconds,omitempty"`
	// Script is read for [SocialVoiceWritten]; it may use template variables.
	Script string `json:"script,omitempty"`
	// FallbackScript replaces Script for a contact missing a variable it
	// prints.
	FallbackScript string `json:"fallback_script,omitempty"`
}

// SocialVariant is one A/B alternative of an invite, message or InMail step's
// copy. A variant replaces only the parts it writes.
type SocialVariant struct {
	// ID is unique within the step, at most 16 characters, and not
	// [SocialBaseVariantID].
	ID string `json:"id"`
	// Weight is 0 to 100; the base copy takes what the variants leave of 100.
	Weight  int    `json:"weight"`
	Note    string `json:"note,omitempty"`
	Subject string `json:"subject,omitempty"`
	Body    string `json:"body,omitempty"`
}

// SocialStep is the config of a social sequence step. Lengths are checked
// against the channel's limits in [SocialChannelSpec]; a step with missing
// content saves but cannot run.
type SocialStep struct {
	Channel SocialChannel    `json:"channel"`
	Action  SocialActionType `json:"action"`
	// Note is an invite's note; FallbackNote replaces it for a contact
	// missing a variable it prints. Likewise Body and Subject.
	Note            string `json:"note,omitempty"`
	FallbackNote    string `json:"fallback_note,omitempty"`
	Body            string `json:"body,omitempty"`
	FallbackBody    string `json:"fallback_body,omitempty"`
	Subject         string `json:"subject,omitempty"`
	FallbackSubject string `json:"fallback_subject,omitempty"`
	// Reaction is a like_post step's reaction.
	Reaction SocialReaction `json:"reaction,omitempty"`
	// PostAgeDays bounds how old a post a like or comment step acts on.
	PostAgeDays int `json:"post_age_days,omitempty"`
	// Comments are a comment_post step's comments, one picked per contact.
	Comments []string     `json:"comments,omitempty"`
	Voice    *SocialVoice `json:"voice,omitempty"`
	// MaxSkills is an endorse step's skill count, 1 to 3.
	MaxSkills int `json:"max_skills,omitempty"`
	// Variants are A/B alternatives of an invite, message or InMail.
	Variants []SocialVariant `json:"variants,omitempty"`
	// Winner pins one variant (or [SocialBaseVariantID]) for every contact.
	Winner    string          `json:"winner,omitempty"`
	IfMissing SocialIfMissing `json:"if_missing,omitempty"`
}

// SocialChannelStats is one channel's part of a campaign's social analytics.
type SocialChannelStats struct {
	ActionsSent int `json:"actions_sent"`
	Replies     int `json:"replies"`
}

// SocialCampaignStats is the social block of a campaign's analytics, counted
// over the campaign's life.
type SocialCampaignStats struct {
	InvitesSent     int `json:"invites_sent"`
	InvitesAccepted int `json:"invites_accepted"`
	// AcceptanceRate is a percentage of InvitesSent.
	AcceptanceRate float64                              `json:"acceptance_rate"`
	MessagesSent   int                                  `json:"messages_sent"`
	InmailsSent    int                                  `json:"inmails_sent"`
	VoiceNotesSent int                                  `json:"voice_notes_sent"`
	Replies        int                                  `json:"replies"`
	ByChannel      map[SocialChannel]SocialChannelStats `json:"by_channel"`
}

// --- status, channels, link ----------------------------------------------

// SocialLinkedWorkspace names a linked GraphKit workspace.
type SocialLinkedWorkspace struct {
	Name string `json:"name"`
}

// SocialPrice is a seat's monthly price for the workspace, the same on every
// channel.
type SocialPrice struct {
	MonthlyMicros int64           `json:"monthly_micros"`
	Tier          SocialPriceTier `json:"tier"`
	// IncludedAccounts is how many accounts the plan covers; only accounts
	// beyond it pay MonthlyMicros.
	IncludedAccounts int `json:"included_accounts,omitempty"`
}

// SocialStatus is the workspace's social state.
type SocialStatus struct {
	// Available is false when the instance has no GraphKit connection or it
	// is unavailable right now.
	Available       bool                   `json:"available"`
	Mode            SocialMode             `json:"mode"`
	LinkedWorkspace *SocialLinkedWorkspace `json:"linked_workspace"`
	LinkedAt        *time.Time             `json:"linked_at"`
	// CanBuy reports whether the workspace may take a managed seat;
	// BuyBlockedReason says why not.
	CanBuy           bool                    `json:"can_buy"`
	BuyBlockedReason *SocialBuyBlockedReason `json:"buy_blocked_reason"`
	Price            SocialPrice             `json:"price"`
	// AcknowledgementVersion is the version of the automation terms a
	// connection acknowledges.
	AcknowledgementVersion string `json:"acknowledgement_version"`
	// Accounts counts the connected accounts.
	Accounts int `json:"accounts"`
	// Metered is false on an instance that charges nothing for seats.
	Metered bool `json:"metered"`
	// Stale reports that GraphKit did not answer in time, so the status is
	// the last stored copy.
	Stale bool `json:"stale,omitempty"`
}

// SocialCookieNames are the session cookies a channel signs in with.
type SocialCookieNames struct {
	Required []string `json:"required"`
	Optional []string `json:"optional"`
}

// SocialChannelSpec is one channel of the catalog: how it signs in, what it
// does and its limits.
type SocialChannelSpec struct {
	Channel     SocialChannel      `json:"channel"`
	Label       string             `json:"label"`
	AuthMethods []SocialAuthMethod `json:"auth_methods"`
	// CookieNames is nil for a channel that does not sign in with cookies.
	CookieNames         *SocialCookieNames   `json:"cookie_names"`
	Actions             []SocialActionType   `json:"actions"`
	Signals             []SocialSignal       `json:"signals"`
	ConsentRequired     bool                 `json:"consent_required"`
	ConsentBases        []SocialConsentBasis `json:"consent_bases"`
	MessageMaxChars     int                  `json:"message_max_chars"`
	CommentMaxChars     int                  `json:"comment_max_chars"`
	VoiceNoteMaxSeconds int                  `json:"voice_note_max_seconds"`
	VoiceScriptMaxChars int                  `json:"voice_script_max_chars"`
	InviteNoteMaxChars  int                  `json:"invite_note_max_chars"`
	InmailSubjectMax    int                  `json:"inmail_subject_max_chars"`
	InmailBodyMax       int                  `json:"inmail_body_max_chars"`
	Reactions           []SocialReaction     `json:"reactions"`
	MaxPostAgeDays      int                  `json:"max_post_age_days"`
}

// SocialLinkStart is GraphKit's page where the customer approves linking a
// GraphKit workspace they administer.
type SocialLinkStart struct {
	URL string `json:"url"`
	// SessionID is what [SocialService.CompleteLink] takes, for a client that
	// cannot receive the return. An older server omits it.
	SessionID string    `json:"session_id,omitempty"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Status returns the workspace's social state. It answers even on an
// instance without the add-on (Available false, Mode none).
//
// Scope: PermReadSocial; the member needs the manage-emails permission.
func (s *SocialService) Status(ctx context.Context, opts ...RequestOption) (*SocialStatus, *Response, error) {
	return fetch[SocialStatus](ctx, s.client, "social/status", opts)
}

// Channels returns the channel catalog: what each channel can do and its
// limits. It answers from a built-in catalog when GraphKit cannot.
//
// Scope: PermReadSocial; the member needs the manage-emails permission.
func (s *SocialService) Channels(ctx context.Context, opts ...RequestOption) ([]SocialChannelSpec, *Response, error) {
	var out struct {
		Channels []SocialChannelSpec `json:"channels"`
	}
	resp, err := s.client.get(ctx, "social/channels", &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	if out.Channels == nil {
		out.Channels = []SocialChannelSpec{}
	}
	return out.Channels, resp, nil
}

// StartLink opens GraphKit's page where the customer links their own GraphKit
// workspace. It returns to the dashboard's /app/settings/social with
// link_session and status in the query; pass link_session to
// [SocialService.CompleteLink].
//
// Scope: PermManageSocial; the member needs manage-emails and manage-billing.
func (s *SocialService) StartLink(ctx context.Context, opts ...RequestOption) (*SocialLinkStart, *Response, error) {
	return send[SocialLinkStart](ctx, s.client.post, "social/link", nil, opts)
}

// CompleteLink reads a link session ("sls_…") back from GraphKit and returns
// the workspace's status; repeating it changes nothing. A workspace with
// managed accounts fails with 409 [ErrCodeSocialModeConflict].
//
// Scope: PermManageSocial; the member needs manage-emails and manage-billing.
func (s *SocialService) CompleteLink(ctx context.Context, session string, opts ...RequestOption) (*SocialStatus, *Response, error) {
	return send[SocialStatus](ctx, s.client.post, "social/link/"+url.PathEscape(session)+"/complete", nil, opts)
}

// StartGraphKitLink opens GraphKit's page for linking only social accounts
// from a GraphKit workspace the member uses, without connecting the rest of
// that workspace. Send the browser to [SocialLinkStart.URL], then pass the
// challenge and code it returns to [SocialService.CompleteGraphKitLink].
// [GraphKitConnection.CanLinkSocialOnly] says whether it is offered.
//
// Session only; the member needs manage-emails and manage-billing.
func (s *SocialService) StartGraphKitLink(ctx context.Context, opts ...RequestOption) (*SocialLinkStart, *Response, error) {
	return send[SocialLinkStart](ctx, s.client.post, "graphkit/social-link", nil, opts)
}

// CompleteGraphKitLink finishes [SocialService.StartGraphKitLink] and returns
// the workspace's social status. An expired link, or a return that does not
// match the member or workspace, fails with 400 [ErrCodeBadRequest]; another
// connection in place fails with 409 [ErrCodeConflict].
//
// Session only; the member needs manage-emails and manage-billing.
func (s *SocialService) CompleteGraphKitLink(ctx context.Context, challenge, code string, opts ...RequestOption) (*SocialStatus, *Response, error) {
	body := map[string]string{"challenge": challenge, "code": code}
	return send[SocialStatus](ctx, s.client.post, "graphkit/social-link/complete", body, opts)
}

// Reasons in [GraphKitConnection.Reason] that the member cannot connect a
// GraphKit workspace. The set is open.
const (
	GraphKitReasonUnavailable         = "unavailable"
	GraphKitReasonDisconnecting       = "disconnecting"
	GraphKitReasonOtherMember         = "other_member"
	GraphKitReasonRole                = "role"
	GraphKitReasonPublicHTTPSRequired = "public_https_required"
)

// GraphKitConnection is the workspace's link to a GraphKit workspace and
// what the calling member may do with it.
type GraphKitConnection struct {
	// Connected reports an active link. Tools reports that the caller is the
	// member who connected it, and so can use its AI tools.
	Connected     bool       `json:"connected"`
	ConnectedAt   *time.Time `json:"connected_at,omitempty"`
	WorkspaceID   string     `json:"workspace_id,omitempty"`
	WorkspaceName string     `json:"workspace_name,omitempty"`
	Tools         bool       `json:"tools"`
	// Social and Mailboxes report the services the link carries; SocialPaused
	// that social access is paused.
	Social       bool `json:"social"`
	SocialPaused bool `json:"social_paused,omitempty"`
	Mailboxes    bool `json:"mailboxes"`
	// CanLinkSocial and CanLinkMailboxes report what the instance's GraphKit
	// plan offers.
	CanLinkSocial    bool `json:"can_link_social"`
	CanLinkMailboxes bool `json:"can_link_mailboxes"`
	// CanConnect reports that the caller may connect a workspace at
	// ConnectURL; Reason, one of the GraphKitReason* constants, says why not.
	CanConnect bool   `json:"can_connect"`
	Reason     string `json:"reason,omitempty"`
	ConnectURL string `json:"connect_url,omitempty"`
	// CanLinkSocialOnly offers [SocialService.StartGraphKitLink], and
	// SocialOnly reports a social-only link already in place, named
	// SocialWorkspaceName.
	CanLinkSocialOnly   bool   `json:"can_link_social_only"`
	SocialOnly          bool   `json:"social_only"`
	SocialWorkspaceName string `json:"social_workspace_name,omitempty"`
	// SocialSettingsURL is the dashboard page for social accounts, set for a
	// member who manages emails and billing.
	SocialSettingsURL string `json:"social_settings_url,omitempty"`
}

// GraphKitConnection returns the workspace's GraphKit connection and whether
// the caller may connect one. It holds no secret.
//
// Scope: PermGraphKit; the member needs the use-integrations or manage-emails
// permission. An API key limited to some mailboxes is refused with
// [ErrCodeAPIKeyMailboxLimited].
func (s *SocialService) GraphKitConnection(ctx context.Context, opts ...RequestOption) (*GraphKitConnection, *Response, error) {
	return fetch[GraphKitConnection](ctx, s.client, "graphkit/connection", opts)
}

// Unlink ends the link to the customer's GraphKit workspace and answers 204.
// Its accounts stay in GraphKit and leave Warmbly.
//
// Scope: PermManageSocial; the member needs manage-emails and manage-billing.
func (s *SocialService) Unlink(ctx context.Context, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, "social/link", opts...)
}

// --- audio ----------------------------------------------------------------

// SocialAudio is an uploaded recording for voice notes.
type SocialAudio struct {
	ID              string    `json:"id"`
	DurationSeconds int       `json:"duration_seconds"`
	ContentType     string    `json:"content_type"`
	CreatedAt       time.Time `json:"created_at"`
}

// UploadAudio uploads a recording for voice note steps and replies, sent as
// the multipart field "file" (MP3, M4A, OGG, WebM or WAV, at most 16 MiB)
// with its length in durationSeconds (1 to 300, measured by the caller, since
// GraphKit does not measure audio; no longer than the channel's
// [SocialChannelSpec.VoiceNoteMaxSeconds]). It answers 201.
//
// Scope: PermManageSocial; the member needs the manage-campaigns permission.
func (s *SocialService) UploadAudio(ctx context.Context, file *FileUpload, durationSeconds int, opts ...RequestOption) (*SocialAudio, *Response, error) {
	out := new(SocialAudio)
	fields := map[string]string{"duration_seconds": strconv.Itoa(durationSeconds)}
	resp, err := s.client.postMultipart(ctx, "social/audio", "file", file, fields, out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// DeleteAudio removes a recording ("aud_…") and answers 204. GraphKit refuses
// while a queued step still sends it.
//
// Scope: PermManageSocial; the member needs the manage-campaigns permission.
func (s *SocialService) DeleteAudio(ctx context.Context, audioID string, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, "social/audio/"+url.PathEscape(audioID), opts...)
}

// --- connections ----------------------------------------------------------

// SocialConnectQuote is what connecting an account takes now.
type SocialConnectQuote struct {
	MonthlyMicros int64           `json:"monthly_micros"`
	Tier          SocialPriceTier `json:"tier"`
	// DueNowMicros is the first month charged on connect; 0 when Free.
	DueNowMicros int64 `json:"due_now_micros"`
	// Payment previews how DueNowMicros would be paid (zero when Free).
	Payment StorePayment `json:"payment"`
	// Free is a reconnect, a linked GraphKit workspace, or an instance that
	// charges nothing.
	Free bool `json:"free"`
	// Included means the plan covers this account, which also makes it Free.
	// The quote does not reserve the place.
	Included bool `json:"included,omitempty"`
}

// SocialConnectQuoteParams narrows [SocialService.ConnectQuote].
type SocialConnectQuoteParams struct {
	// AccountID quotes a reconnect of that account, which is free.
	AccountID string
}

// SocialConnectParams starts a connect or reconnect.
type SocialConnectParams struct {
	// Channel is the network of a new account; a reconnect keeps its
	// account's.
	Channel SocialChannel `json:"channel,omitempty"`
	// AccountID reconnects one of the workspace's accounts; never charged.
	AccountID *string `json:"account_id,omitempty"`
	// Timezone is an IANA zone for the account's working hours.
	Timezone string `json:"timezone,omitempty"`
	// Accept accepts the charge. A new managed account that costs something
	// fails with 409 [ErrCodeSocialAcceptRequired] (details.quote) without it.
	Accept bool `json:"accept,omitempty"`
	// Acknowledged accepts the terms of automating the account; it must be
	// true (400 [ErrCodeSocialAcknowledgementRequired]).
	Acknowledged bool `json:"acknowledged"`
}

// SocialCheckpointChoice is one option a checkpoint offers.
type SocialCheckpointChoice struct {
	ID                string `json:"id"`
	Label             string `json:"label,omitempty"`
	Description       string `json:"description,omitempty"`
	AttemptsRemaining *int   `json:"attempts_remaining,omitempty"`
}

// UnmarshalJSON accepts an option as an object or as a bare id.
func (c *SocialCheckpointChoice) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*c = SocialCheckpointChoice{ID: s, Label: s}
		return nil
	}
	type plain SocialCheckpointChoice
	return json.Unmarshal(b, (*plain)(c))
}

// SocialCheckpoint is what a connect session waits for.
type SocialCheckpoint struct {
	Type SocialCheckpointType `json:"type"`
	// Delivery says where a code went, such as "cloud_password" for
	// Telegram's two-factor password.
	Delivery          *string                  `json:"delivery"`
	Choices           []SocialCheckpointChoice `json:"choices"`
	AttemptsRemaining *int                     `json:"attempts_remaining"`
	LastError         *string                  `json:"last_error"`
	CaptchaKey        *string                  `json:"captcha_key,omitempty"`
	CaptchaData       *string                  `json:"captcha_data,omitempty"`
	// QRCode is the payload to render as a QR code, PairingCode the code to
	// enter on the phone; both rotate until ExpiresAt.
	QRCode      *string    `json:"qr_code,omitempty"`
	PairingCode *string    `json:"pairing_code,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// SocialError is the error a failed session carries.
type SocialError struct {
	Code      string `json:"code"`
	Message   string `json:"message,omitempty"`
	Retryable bool   `json:"retryable,omitempty"`
}

// SocialConnectSession is a connect or reconnect in progress.
type SocialConnectSession struct {
	ID      string            `json:"id"`
	Kind    SocialConnectKind `json:"kind"`
	Channel SocialChannel     `json:"channel"`
	// Method is the sign-in method once one was sent.
	Method     *SocialAuthMethod   `json:"method"`
	Status     SocialConnectStatus `json:"status"`
	Checkpoint *SocialCheckpoint   `json:"checkpoint"`
	CanResend  bool                `json:"can_resend"`
	// Account is set once the session succeeded.
	Account   *SocialAccount `json:"account"`
	Error     *SocialError   `json:"error"`
	ExpiresAt time.Time      `json:"expires_at"`
	CreatedAt time.Time      `json:"created_at"`
}

// SocialConnectResult is the answer to [SocialService.CreateConnection].
type SocialConnectResult struct {
	Session *SocialConnectSession `json:"session"`
	// ChargedMicros is the first month charged now; refunded in full if the
	// session ends failed, canceled or expired.
	ChargedMicros int64 `json:"charged_micros"`
}

// SocialSignInParams is one sign-in attempt. Send only the fields the method
// uses: password takes Username and Password (and Recruiter on LinkedIn),
// cookie takes Cookies keyed by the channel's [SocialCookieNames], qr takes
// nothing, pairing_code takes PhoneNumber. A field the method does not use is
// refused. The secrets are passed to GraphKit once and never kept.
type SocialSignInParams struct {
	Method   SocialAuthMethod  `json:"method"`
	Username string            `json:"username,omitempty"`
	Password string            `json:"password,omitempty"`
	Cookies  map[string]string `json:"cookies,omitempty"`
	// PhoneNumber is E.164 with its country code, such as +447700900123.
	PhoneNumber string `json:"phone_number,omitempty"`
	// TwoFactorPassword is Telegram's cloud password, Telegram only.
	TwoFactorPassword string `json:"two_factor_password,omitempty"`
	// Recruiter signs a LinkedIn account in to Recruiter.
	Recruiter bool `json:"recruiter,omitempty"`
	// Country is an ISO 3166 alpha-2 code for the sign-in's location.
	Country string `json:"country,omitempty"`
}

// SocialCheckpointAnswer answers a checkpoint with a code, one choice,
// several choices, Telegram's two-factor password, or a choice with a secret
// (an encrypted_history checkpoint's PIN or recovery code).
type SocialCheckpointAnswer struct {
	Code              string   `json:"code,omitempty"`
	Choice            string   `json:"choice,omitempty"`
	Choices           []string `json:"choices,omitempty"`
	TwoFactorPassword string   `json:"two_factor_password,omitempty"`
	Secret            string   `json:"secret,omitempty"`
}

// ConnectQuote prices a connect: a new managed seat pays its first month now,
// a reconnect or a linked workspace nothing.
//
// Scope: PermReadSocial; the member needs the manage-emails permission.
func (s *SocialService) ConnectQuote(ctx context.Context, params *SocialConnectQuoteParams, opts ...RequestOption) (*SocialConnectQuote, *Response, error) {
	q := make(url.Values)
	if params != nil {
		setNonEmpty(q, "account_id", params.AccountID)
	}
	return fetch[SocialConnectQuote](ctx, s.client, withQuery("social/connect-quote", q), opts)
}

// CreateConnection starts a connect (or, with AccountID, a reconnect) at
// GraphKit and answers 201. A new managed seat's first month is charged here
// from the balance and the saved card, with the store's payment refusals; a
// linked workspace whose plan has no room fails with 402
// [ErrCodeSocialCheckoutRequired] (details.url). Send [WithIdempotencyKey].
//
// Scope: PermManageSocial; the member needs manage-emails and manage-billing;
// fresh sign-in.
func (s *SocialService) CreateConnection(ctx context.Context, params *SocialConnectParams, opts ...RequestOption) (*SocialConnectResult, *Response, error) {
	if params == nil {
		params = &SocialConnectParams{}
	}
	return send[SocialConnectResult](ctx, s.client.post, "social/connections", params, opts)
}

// GetConnection returns a connect session's current state. Poll it about
// every 2 seconds on a qr_code, pairing_code or loading checkpoint.
//
// Scope: PermReadSocial; the member needs the manage-emails permission.
func (s *SocialService) GetConnection(ctx context.Context, session string, opts ...RequestOption) (*SocialConnectSession, *Response, error) {
	return fetch[SocialConnectSession](ctx, s.client, socialConnectionPath(session), opts)
}

// SignIn passes the account's sign-in to GraphKit. A refused sign-in fails
// with 422 [ErrCodeSocialSignInFailed], too many in a day with 429
// [ErrCodeSocialTooManySignIns]. The server keeps no idempotency record for
// this call.
//
// Scope: PermManageSocial; the member needs the manage-emails permission.
func (s *SocialService) SignIn(ctx context.Context, session string, params *SocialSignInParams, opts ...RequestOption) (*SocialConnectSession, *Response, error) {
	if params == nil {
		return nil, nil, errors.New("warmbly: sign-in parameters are required")
	}
	return send[SocialConnectSession](ctx, s.client.post, socialConnectionPath(session)+"/sign-in", params, opts)
}

// Answer answers the session's checkpoint. The server keeps no idempotency
// record for this call.
//
// Scope: PermManageSocial; the member needs the manage-emails permission.
func (s *SocialService) Answer(ctx context.Context, session string, params *SocialCheckpointAnswer, opts ...RequestOption) (*SocialConnectSession, *Response, error) {
	if params == nil {
		return nil, nil, errors.New("warmbly: checkpoint answer is required")
	}
	return send[SocialConnectSession](ctx, s.client.post, socialConnectionPath(session)+"/answer", params, opts)
}

// ChooseMethod picks how a checkpoint's code is delivered; challenge is one of
// the checkpoint's choice IDs.
//
// Scope: PermManageSocial; the member needs the manage-emails permission.
func (s *SocialService) ChooseMethod(ctx context.Context, session, challenge string, opts ...RequestOption) (*SocialConnectSession, *Response, error) {
	body := struct {
		Challenge string `json:"challenge"`
	}{Challenge: challenge}
	return send[SocialConnectSession](ctx, s.client.post, socialConnectionPath(session)+"/method", body, opts)
}

// Resend sends a checkpoint's code again (see [SocialConnectSession.CanResend]).
//
// Scope: PermManageSocial; the member needs the manage-emails permission.
func (s *SocialService) Resend(ctx context.Context, session string, opts ...RequestOption) (*SocialConnectSession, *Response, error) {
	return send[SocialConnectSession](ctx, s.client.post, socialConnectionPath(session)+"/resend", nil, opts)
}

// CancelConnection cancels a connect session and answers 204; a first month
// it charged is refunded.
//
// Scope: PermManageSocial; the member needs the manage-emails permission.
func (s *SocialService) CancelConnection(ctx context.Context, session string, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, socialConnectionPath(session), opts...)
}

func socialConnectionPath(session string) string {
	return "social/connections/" + url.PathEscape(session)
}

// --- accounts ---------------------------------------------------------------

// SocialCapability says whether an account can run an action, and why not.
type SocialCapability struct {
	Supported bool    `json:"supported"`
	Reason    *string `json:"reason"`
}

// SocialVoiceState says whether an account has a voice for written voice
// notes.
type SocialVoiceState struct {
	Available bool `json:"available"`
}

// SocialWorkingHours are when an account's actions run, in its timezone.
type SocialWorkingHours struct {
	// Days are ISO weekdays, 1 (Monday) to 7 (Sunday).
	Days []int `json:"days"`
	// Start and End are "HH:MM".
	Start string `json:"start"`
	End   string `json:"end"`
}

// SocialWarmup is an account's warm-up as read back.
type SocialWarmup struct {
	Enabled bool `json:"enabled"`
	// Percent is today's share of the full limits.
	Percent *int `json:"percent,omitempty"`
	// EndsOn is the YYYY-MM-DD day the warm-up ends.
	EndsOn *string `json:"ends_on,omitempty"`
}

// SocialUsage is one action's use today and this week.
type SocialUsage struct {
	Action      SocialActionType `json:"action"`
	Today       int              `json:"today"`
	DailyLimit  int              `json:"daily_limit"`
	Week        int              `json:"week"`
	WeeklyLimit *int             `json:"weekly_limit"`
}

// SocialInmailCredits are a LinkedIn account's InMail credits per product;
// nil where it holds none.
type SocialInmailCredits struct {
	Classic        *int `json:"classic"`
	SalesNavigator *int `json:"sales_navigator"`
	Recruiter      *int `json:"recruiter"`
}

// SocialAccountBilling is how a seat is paid.
type SocialAccountBilling struct {
	Mode SocialBillingMode `json:"mode"`
	// MonthlyMicros is the seat's monthly price; nil for a linked seat.
	MonthlyMicros *int64 `json:"monthly_micros"`
	// Included reports a seat the plan covers.
	Included    bool       `json:"included,omitempty"`
	PaidThrough *time.Time `json:"paid_through"`
	// UnpaidSince is set while the seat's month went unpaid.
	UnpaidSince *time.Time `json:"unpaid_since"`
}

// SocialAccount is one connected social account: GraphKit's view plus
// Warmbly's billing.
type SocialAccount struct {
	ID           string              `json:"id"`
	Channel      SocialChannel       `json:"channel"`
	Status       SocialAccountStatus `json:"status"`
	StatusReason *string             `json:"status_reason"`
	// InvitePause says why LinkedIn invitations are paused while the account
	// keeps running; nil when they are not. See
	// [SocialService.ResumeInvites].
	InvitePause *string `json:"invite_pause,omitempty"`
	DisplayName string  `json:"display_name"`
	Headline    string  `json:"headline"`
	AvatarURL   string  `json:"avatar_url"`
	ProfileURL  string  `json:"profile_url"`
	PublicID    string  `json:"public_id"`
	// Licenses are the LinkedIn products the account holds.
	Licenses []SocialLicense `json:"licences"` //nolint:misspell // wire name
	// Limits, WeeklyLimits and their ceilings are keyed by action type,
	// holding only the channel's actions. LimitCeilings are daily.
	Limits              map[SocialActionType]int              `json:"limits"`
	WeeklyLimits        map[SocialActionType]int              `json:"weekly_limits"`
	LimitCeilings       map[SocialActionType]int              `json:"limit_ceilings"`
	WeeklyLimitCeilings map[SocialActionType]int              `json:"weekly_limit_ceilings"`
	Capabilities        map[SocialActionType]SocialCapability `json:"capabilities"`
	Voice               SocialVoiceState                      `json:"voice"`
	WorkingHours        *SocialWorkingHours                   `json:"working_hours"`
	Timezone            string                                `json:"timezone"`
	Warmup              *SocialWarmup                         `json:"warmup"`
	Usage               []SocialUsage                         `json:"usage"`
	InmailCredits       *SocialInmailCredits                  `json:"inmail_credits"`
	PendingInvites      *int                                  `json:"pending_invites"`
	AcceptanceRate      *float64                              `json:"acceptance_rate"`
	// WithdrawInvitesAfterDays withdraws LinkedIn invites left pending this
	// long; nil when off.
	WithdrawInvitesAfterDays *int                 `json:"withdraw_invites_after_days"`
	Billing                  SocialAccountBilling `json:"billing"`
	// ConnectedBy is the member who connected the account.
	ConnectedBy *string    `json:"connected_by"`
	ConnectedAt *time.Time `json:"connected_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// SocialWarmupParams changes an account's warm-up.
type SocialWarmupParams struct {
	Enabled      bool `json:"enabled"`
	Weeks        *int `json:"weeks,omitempty"`
	StartPercent *int `json:"start_percent,omitempty"`
}

// SocialAccountUpdateParams changes an account's settings at GraphKit. Unset
// fields are unchanged. A limit above its ceiling fails with 400
// [ErrCodeSocialInvalidRequest] and details.fields.
type SocialAccountUpdateParams struct {
	Limits       map[SocialActionType]int `json:"limits,omitempty"`
	WeeklyLimits map[SocialActionType]int `json:"weekly_limits,omitempty"`
	WorkingHours *SocialWorkingHours      `json:"working_hours,omitempty"`
	// Timezone is an IANA zone such as Europe/London.
	Timezone                 *string             `json:"timezone,omitempty"`
	Warmup                   *SocialWarmupParams `json:"warmup,omitempty"`
	WithdrawInvitesAfterDays *int                `json:"withdraw_invites_after_days,omitempty"`
}

// ListAccounts lists the workspace's social accounts, newest first, removed
// ones included.
//
// Scope: PermReadSocial; the member needs the manage-emails permission.
func (s *SocialService) ListAccounts(ctx context.Context, params *ListOptions, opts ...RequestOption) (*Page[SocialAccount], error) {
	q := make(url.Values)
	params.apply(q)
	return listJSON[SocialAccount](ctx, s.client, "social/accounts", q, opts...)
}

// GetAccount returns one account, refreshed from GraphKit when it answers in
// time.
//
// Scope: PermReadSocial; the member needs the manage-emails permission.
func (s *SocialService) GetAccount(ctx context.Context, id string, opts ...RequestOption) (*SocialAccount, *Response, error) {
	return fetch[SocialAccount](ctx, s.client, socialAccountPath(id), opts)
}

// UpdateAccount changes an account's limits, working hours, time zone,
// warm-up or invite withdrawal. A removed account fails with 409
// [ErrCodeAccountUnavailable].
//
// Scope: PermManageSocial; the member needs the manage-emails permission.
func (s *SocialService) UpdateAccount(ctx context.Context, id string, params *SocialAccountUpdateParams, opts ...RequestOption) (*SocialAccount, *Response, error) {
	if params == nil {
		params = &SocialAccountUpdateParams{}
	}
	return send[SocialAccount](ctx, s.client.patch, socialAccountPath(id), params, opts)
}

// PauseAccount pauses an account's actions.
//
// Scope: PermManageSocial; the member needs the manage-emails permission.
func (s *SocialService) PauseAccount(ctx context.Context, id string, opts ...RequestOption) (*SocialAccount, *Response, error) {
	return send[SocialAccount](ctx, s.client.post, socialAccountPath(id)+"/pause", nil, opts)
}

// ResumeAccount resumes a paused account. One paused because its month went
// unpaid fails with 402 [ErrCodeSocialUnpaid]; it resumes with the next
// payment.
//
// Scope: PermManageSocial; the member needs the manage-emails permission.
func (s *SocialService) ResumeAccount(ctx context.Context, id string, opts ...RequestOption) (*SocialAccount, *Response, error) {
	return send[SocialAccount](ctx, s.client.post, socialAccountPath(id)+"/resume", nil, opts)
}

// ResumeInvites starts LinkedIn invitations again after
// [SocialAccount.InvitePause], with a fresh sample. It does not lift a pause of
// the whole account.
//
// Scope: PermManageSocial; the member needs the manage-emails permission.
func (s *SocialService) ResumeInvites(ctx context.Context, id string, opts ...RequestOption) (*SocialAccount, *Response, error) {
	return send[SocialAccount](ctx, s.client.post, socialAccountPath(id)+"/resume-invites", nil, opts)
}

// SocialCapacity is how a social account splits today between its campaigns.
// Its wire names are camelCase.
type SocialCapacity struct {
	AccountID string    `json:"accountId"`
	Timezone  string    `json:"timezone"`
	AsOf      time.Time `json:"asOf"`
	Status    string    `json:"status"`
	// Actions are the account's limits and use per action type.
	Actions   []SocialCapacityAction   `json:"actions"`
	Campaigns []SocialCapacityCampaign `json:"campaigns"`
	Queue     []SocialQueuedAction     `json:"queue"`
}

// SocialCapacityAction is one action type's limits and use.
type SocialCapacityAction struct {
	Type        SocialActionType `json:"type"`
	DailyLimit  int              `json:"dailyLimit"`
	Used        int              `json:"used"`
	Remaining   int              `json:"remaining"`
	WeeklyLimit int              `json:"weeklyLimit"`
	WeeklyUsed  int              `json:"weeklyUsed"`
}

// SocialCapacityCampaign is one campaign's share of one action type.
type SocialCapacityCampaign struct {
	CampaignID       string           `json:"campaignId"`
	Name             string           `json:"name"`
	Priority         string           `json:"priority"`
	AllocationMode   string           `json:"allocationMode"`
	AllocationWeight int              `json:"allocationWeight"`
	ReservedSlots    int              `json:"reservedSlots"`
	Action           SocialActionType `json:"action"`
	Used             int              `json:"used"`
	// ExpectedToday is the day's total with the previewed campaign launched
	// and PreviousExpectedToday without it. Both include Used.
	ExpectedToday         int        `json:"expectedToday"`
	PreviousExpectedToday int        `json:"previousExpectedToday"`
	Demand                int        `json:"demand"`
	NextAt                *time.Time `json:"nextAt"`
	Reason                string     `json:"reason"`
}

// SocialQueuedAction is one upcoming action.
type SocialQueuedAction struct {
	CampaignID string           `json:"campaignId"`
	Name       string           `json:"name"`
	Action     SocialActionType `json:"action"`
	FollowUp   bool             `json:"followUp"`
	At         time.Time        `json:"at"`
}

// Capacity forecasts how the account splits today between campaigns. With a
// campaignID it previews launching that saved campaign; empty reads the live
// split.
//
// Scope: PermReadSocial and PermReadCampaigns; the member needs the
// manage-emails and view-campaigns permissions.
func (s *SocialService) Capacity(ctx context.Context, id, campaignID string, opts ...RequestOption) (*SocialCapacity, *Response, error) {
	q := make(url.Values)
	setNonEmpty(q, "campaign_id", campaignID)
	return fetch[SocialCapacity](ctx, s.client, withQuery(socialAccountPath(id)+"/capacity", q), opts)
}

// ResyncAccount has GraphKit read the account again from its network.
//
// Scope: PermManageSocial; the member needs the manage-emails permission.
func (s *SocialService) ResyncAccount(ctx context.Context, id string, opts ...RequestOption) (*SocialAccount, *Response, error) {
	return send[SocialAccount](ctx, s.client.post, socialAccountPath(id)+"/resync", nil, opts)
}

// RemoveAccount removes an account and its seat and answers 204. The month in
// progress is not refunded; a month charged ahead that has not started is.
// Removing an account already removed succeeds.
//
// Scope: PermManageSocial; the member needs manage-emails and manage-billing;
// fresh sign-in.
func (s *SocialService) RemoveAccount(ctx context.Context, id string, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, socialAccountPath(id), opts...)
}

func socialAccountPath(id string) string {
	return "social/accounts/" + url.PathEscape(id)
}

// --- lead search ----------------------------------------------------------

// SocialQueryValue is one filter value of a search query: an ID from the
// catalog or typeahead, or free text.
type SocialQueryValue struct {
	ID      string `json:"id,omitempty"`
	Text    string `json:"text,omitempty"`
	Exclude bool   `json:"exclude,omitempty"`
}

// SocialSearchQuery is a LinkedIn lead search. The server passes it to
// GraphKit verbatim, so keys this SDK does not name are kept on a decoded
// query and sent again when it is encoded.
type SocialSearchQuery struct {
	Source   SocialSearchSource `json:"source"`
	Keywords string             `json:"keywords,omitempty"`
	// Filters are keyed by the filter keys in [SocialSearchFilter.Key].
	Filters map[string][]SocialQueryValue `json:"filters,omitempty"`
	// URL is the LinkedIn search address the query was parsed from.
	URL *string `json:"url,omitempty"`

	extra map[string]json.RawMessage
}

type socialSearchQueryFields struct {
	Source   SocialSearchSource            `json:"source"`
	Keywords string                        `json:"keywords,omitempty"`
	Filters  map[string][]SocialQueryValue `json:"filters,omitempty"`
	URL      *string                       `json:"url,omitempty"`
}

var socialSearchQueryKeys = []string{"source", "keywords", "filters", "url"}

// UnmarshalJSON decodes a query, keeping keys this SDK does not name.
func (q *SocialSearchQuery) UnmarshalJSON(b []byte) error {
	var f socialSearchQueryFields
	if err := json.Unmarshal(b, &f); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(b, &all); err != nil {
		return err
	}
	for _, k := range socialSearchQueryKeys {
		delete(all, k)
	}
	if len(all) == 0 {
		all = nil
	}
	*q = SocialSearchQuery{Source: f.Source, Keywords: f.Keywords, Filters: f.Filters, URL: f.URL, extra: all}
	return nil
}

// MarshalJSON encodes a query with any keys kept from decoding it.
func (q SocialSearchQuery) MarshalJSON() ([]byte, error) {
	f := socialSearchQueryFields{Source: q.Source, Keywords: q.Keywords, Filters: q.Filters, URL: q.URL}
	if len(q.extra) == 0 {
		return json.Marshal(f)
	}
	b, err := json.Marshal(f)
	if err != nil {
		return nil, err
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	for k, v := range q.extra {
		if _, known := out[k]; !known {
			out[k] = v
		}
	}
	return json.Marshal(out)
}

// SocialSearchOption is one value an options filter offers.
type SocialSearchOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// SocialSearchFilter is one filter a search source takes.
type SocialSearchFilter struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	// Kind is "typeahead" (values from [SocialService.Typeahead]), "options"
	// (values from Options) or "toggle".
	Kind     string               `json:"kind"`
	Suggest  bool                 `json:"suggest,omitempty"`
	FreeText bool                 `json:"free_text,omitempty"`
	Options  []SocialSearchOption `json:"options,omitempty"`
	// Exclude reports a filter whose values may be excluded.
	Exclude bool `json:"exclude"`
	// License is the LinkedIn product the filter needs, beyond the source's.
	License *SocialLicense `json:"licence"` //nolint:misspell // wire name
}

// SocialSearchFilterGroup is a titled group of filters.
type SocialSearchFilterGroup struct {
	Key     string               `json:"key"`
	Label   string               `json:"label"`
	Filters []SocialSearchFilter `json:"filters"`
}

// SocialSearchSourceSpec is one search source of the catalog: its filters and
// the most results it reaches.
type SocialSearchSourceSpec struct {
	Source SocialSearchSource `json:"source"`
	Label  string             `json:"label"`
	// Category is "people" or "companies".
	Category string `json:"category"`
	// License is the LinkedIn product the source needs; nil for none.
	License  *SocialLicense            `json:"licence"` //nolint:misspell // wire name
	Cap      int                       `json:"cap"`
	PageSize int                       `json:"page_size"`
	Groups   []SocialSearchFilterGroup `json:"groups"`
}

// SocialPerson is a LinkedIn member.
type SocialPerson struct {
	ProviderID      string `json:"provider_id"`
	PublicID        string `json:"public_id"`
	FullName        string `json:"full_name"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Headline        string `json:"headline"`
	Location        string `json:"location"`
	ProfileURL      string `json:"profile_url"`
	PictureURL      string `json:"picture_url"`
	NetworkDistance string `json:"network_distance"`
	Premium         bool   `json:"premium"`
	OpenProfile     bool   `json:"open_profile"`
	CanInmail       bool   `json:"can_inmail"`
}

// SocialCompany is a LinkedIn company page.
type SocialCompany struct {
	ProviderID string `json:"provider_id"`
	Name       string `json:"name"`
	Industry   string `json:"industry"`
	// Headcount is GraphKit's headcount as given: a number, a range or null.
	Headcount   json.RawMessage `json:"headcount"`
	Location    string          `json:"location"`
	Website     string          `json:"website"`
	LinkedInURL string          `json:"linkedin_url"`
	LogoURL     string          `json:"logo_url"`
}

// SocialInsights is what a search knows about a hit's current position.
type SocialInsights struct {
	CurrentTitle      string `json:"current_title"`
	CurrentCompany    string `json:"current_company"`
	CurrentCompanyID  string `json:"current_company_id"`
	PositionStartedOn string `json:"position_started_on,omitempty"`
	CompanyStartedOn  string `json:"company_started_on,omitempty"`
	Industry          string `json:"industry"`
	SharedConnections int    `json:"shared_connections"`
	RecentlyHired     bool   `json:"recently_hired"`
	RecentlyPromoted  bool   `json:"recently_promoted"`
	PostedRecently    bool   `json:"posted_recently"`
	ViewedYourProfile bool   `json:"viewed_your_profile"`
	FollowsCompany    bool   `json:"follows_company"`
	PastColleague     bool   `json:"past_colleague"`
	OpenToWork        bool   `json:"open_to_work"`
}

// SocialReachReason is one reason a hit is easy or hard to reach.
type SocialReachReason struct {
	Code   string `json:"code"`
	Label  string `json:"label"`
	Weight int    `json:"weight"`
}

// SocialReach scores how reachable a hit is.
type SocialReach struct {
	Score   int                 `json:"score"`
	Level   string              `json:"level"`
	Reasons []SocialReachReason `json:"reasons"`
}

// SocialCampaignRef names one campaign a contact is in.
type SocialCampaignRef struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// SocialHitMarks is what Warmbly knows about a search hit.
type SocialHitMarks struct {
	// ContactID is the workspace contact the person already is, matched by
	// LinkedIn profile.
	ContactID       *string             `json:"contact_id"`
	Campaigns       []SocialCampaignRef `json:"campaigns"`
	Outreach        SocialOutreach      `json:"outreach"`
	CompanyContacts int                 `json:"company_contacts"`
}

// SocialSearchHit is one search result: a person, a company, or both, with
// Warmbly's marks.
type SocialSearchHit struct {
	// Key names the hit for [SocialImportParams.Keys].
	Key      string          `json:"key"`
	Person   *SocialPerson   `json:"person"`
	Company  *SocialCompany  `json:"company"`
	Insights *SocialInsights `json:"insights"`
	Reach    *SocialReach    `json:"reach"`
	Warmbly  *SocialHitMarks `json:"warmbly"`
}

// SocialAccountRef names the account a search ran on.
type SocialAccountRef struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
}

// SocialSearchUsage is the account's search budget.
type SocialSearchUsage struct {
	Used      int        `json:"used"`
	Limit     int        `json:"limit"`
	Remaining int        `json:"remaining"`
	ResetsAt  *time.Time `json:"resets_at"`
}

// SocialSearchPage is one page of search results. Pass NextCursor back in
// [SocialSearchParams.Cursor] with the same query for the next page.
type SocialSearchPage struct {
	Data       []SocialSearchHit `json:"data"`
	NextCursor *string           `json:"next_cursor"`
	Total      *int              `json:"total"`
	// Cap is the most results the source reaches.
	Cap       int               `json:"cap"`
	EndReason *string           `json:"end_reason"`
	Account   *SocialAccountRef `json:"account"`
	Usage     SocialSearchUsage `json:"usage"`
	// LinkedInURL opens the same search on LinkedIn.
	LinkedInURL *string `json:"linkedin_url"`
}

// SocialSearchParams runs one page of a lead search.
type SocialSearchParams struct {
	// AccountID runs the search from that account; empty lets GraphKit pick
	// one holding the source's license.
	AccountID *string            `json:"account_id,omitempty"`
	Query     *SocialSearchQuery `json:"query"`
	Cursor    *string            `json:"cursor,omitempty"`
	// Limit is 1 to 100; zero uses the source's page size.
	Limit int `json:"limit,omitempty"`
}

// SocialTypeaheadParams asks for suggestions for one filter.
type SocialTypeaheadParams struct {
	Source SocialSearchSource
	// Filter is a typeahead filter's [SocialSearchFilter.Key].
	Filter string
	// Q is the text typed so far, at most 200 characters.
	Q         string
	AccountID string
}

// SocialTypeaheadItem is one suggestion; use ID in a [SocialQueryValue].
type SocialTypeaheadItem struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Label string `json:"label"`
}

// SocialParsedURL is a LinkedIn search address turned into a query.
type SocialParsedURL struct {
	Query SocialSearchQuery `json:"query"`
	// Skipped lists the parts of the address the query could not carry, as
	// GraphKit reports them.
	Skipped json.RawMessage `json:"skipped,omitempty"`
}

// SocialAIParams asks the search builder for a query.
type SocialAIParams struct {
	// Prompt describes the people to find, 1 to 2000 characters.
	Prompt string             `json:"prompt"`
	Source SocialSearchSource `json:"source,omitempty"`
	// CurrentQuery is refined rather than replaced.
	CurrentQuery *SocialSearchQuery `json:"current_query,omitempty"`
}

// SocialAIChange is one filter change the search builder made.
type SocialAIChange struct {
	Filter string             `json:"filter"`
	Action string             `json:"action"`
	Values []SocialQueryValue `json:"values"`
}

// SocialAIResult is the search builder's query and what it cost.
type SocialAIResult struct {
	Query       SocialSearchQuery `json:"query"`
	Summary     string            `json:"summary"`
	Changes     []SocialAIChange  `json:"changes"`
	Assumptions []string          `json:"assumptions"`
	// Unresolved is what the builder could not map to a filter, as GraphKit
	// reports it.
	Unresolved  json.RawMessage `json:"unresolved"`
	Suggestions []string        `json:"suggestions"`
	// CostMicros is charged to the workspace's AI balance.
	CostMicros int64 `json:"cost_micros"`
}

// SocialImportParams adds search hits to contacts: the hits named by Keys, or
// the first Max (1 to 500) of Query.
type SocialImportParams struct {
	Query       *SocialSearchQuery `json:"query"`
	Keys        []string           `json:"keys,omitempty"`
	Max         int                `json:"max,omitempty"`
	AccountID   *string            `json:"account_id,omitempty"`
	SegmentIDs  []string           `json:"segment_ids,omitempty"`
	CategoryIDs []string           `json:"category_ids,omitempty"`
	CampaignIDs []string           `json:"campaign_ids,omitempty"`
	// SkipExisting keeps a person already a contact as is (it still joins
	// the segments, categories and campaigns).
	SkipExisting bool `json:"skip_existing,omitempty"`
	// FindEmails looks up a work email for each person without one, in the
	// background; the call then answers 202 with only ImportID set. An
	// instance without the lead finder fails with 503
	// [ErrCodeLinkedInEmailFinderUnavailable].
	FindEmails bool `json:"find_emails,omitempty"`
}

// SocialImportResult says what became of an import.
type SocialImportResult struct {
	Created int `json:"created"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
	// NoEmail counts people skipped because a contact needs an email address
	// and LinkedIn gives none.
	NoEmail    int      `json:"no_email"`
	ContactIDs []string `json:"contact_ids"`
	// ImportID is set, and the counts are zero, when FindEmails started a
	// background import; follow it with [SocialService.GetImport].
	ImportID string `json:"import_id,omitempty"`
}

// SocialImport is a background LinkedIn import that looks up work emails.
type SocialImport struct {
	ID          string             `json:"id"`
	Status      SocialImportStatus `json:"status"`
	Total       int                `json:"total"`
	Processed   int                `json:"processed"`
	Created     int                `json:"created"`
	Updated     int                `json:"updated"`
	Skipped     int                `json:"skipped"`
	NoEmail     int                `json:"no_email"`
	EmailsFound int                `json:"emails_found"`
	ContactIDs  []string           `json:"contact_ids"`
	// Error is set when the import failed or stopped looking up addresses
	// early; the people it reached are imported either way.
	Error     *string   `json:"error"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SearchCatalog returns the search sources, their filters and caps.
//
// Scope: PermReadSocial; the member needs the view-contacts permission.
func (s *SocialService) SearchCatalog(ctx context.Context, opts ...RequestOption) ([]SocialSearchSourceSpec, *Response, error) {
	return fetchData[SocialSearchSourceSpec](ctx, s.client, "social/search/catalog", opts)
}

// Search runs one page of a LinkedIn lead search and marks each hit with the
// workspace's contacts, campaigns and conversations. A workspace with no
// LinkedIn account and no linked workspace fails with 409
// [ErrCodeAccountUnavailable].
//
// Scope: PermReadSocial; the member needs the view-contacts permission.
func (s *SocialService) Search(ctx context.Context, params *SocialSearchParams, opts ...RequestOption) (*SocialSearchPage, *Response, error) {
	if params == nil || params.Query == nil {
		return nil, nil, errors.New("warmbly: a search query is required")
	}
	return send[SocialSearchPage](ctx, s.client.post, "social/search", params, opts)
}

// Typeahead suggests values for a typeahead filter.
//
// Scope: PermReadSocial; the member needs the view-contacts permission.
func (s *SocialService) Typeahead(ctx context.Context, params *SocialTypeaheadParams, opts ...RequestOption) ([]SocialTypeaheadItem, *Response, error) {
	q := make(url.Values)
	if params != nil {
		setNonEmpty(q, "source", string(params.Source))
		setNonEmpty(q, "filter", params.Filter)
		setNonEmpty(q, "q", params.Q)
		setNonEmpty(q, "account_id", params.AccountID)
	}
	return fetchData[SocialTypeaheadItem](ctx, s.client, withQuery("social/search/typeahead", q), opts)
}

// ParseURL turns a LinkedIn search address into a query.
//
// Scope: PermReadSocial; the member needs the view-contacts permission.
func (s *SocialService) ParseURL(ctx context.Context, rawURL string, opts ...RequestOption) (*SocialParsedURL, *Response, error) {
	body := struct {
		URL string `json:"url"`
	}{URL: rawURL}
	return send[SocialParsedURL](ctx, s.client.post, "social/search/parse-url", body, opts)
}

// BuildQuery has the search builder turn a description into a query, charged
// to the AI balance at cost (402 [ErrCodeInsufficientCredits] when it is
// empty, 429 [ErrCodeUsageCapExceeded] at the spend limit). Send
// [WithIdempotencyKey] so a retry is charged once.
//
// Scope: PermReadSocial; the member needs the view-contacts permission.
func (s *SocialService) BuildQuery(ctx context.Context, params *SocialAIParams, opts ...RequestOption) (*SocialAIResult, *Response, error) {
	if params == nil {
		return nil, nil, errors.New("warmbly: a prompt is required")
	}
	return send[SocialAIResult](ctx, s.client.post, "social/search/ai", params, opts)
}

// Import adds search hits to contacts, segments, categories and campaigns,
// at most 500 at once. A person already a contact is updated (or kept with
// SkipExisting); a person with no contact and no email is skipped. It
// answers 200 with the counts, or 202 with ImportID when FindEmails is set.
//
// Scope: PermManageSocial; the member needs the manage-contacts permission.
func (s *SocialService) Import(ctx context.Context, params *SocialImportParams, opts ...RequestOption) (*SocialImportResult, *Response, error) {
	if params == nil || params.Query == nil {
		return nil, nil, errors.New("warmbly: a search query is required")
	}
	return send[SocialImportResult](ctx, s.client.post, "social/search/import", params, opts)
}

// GetImport returns a background import started by [SocialService.Import]
// with FindEmails.
//
// Scope: PermReadSocial; the member needs the view-contacts permission.
func (s *SocialService) GetImport(ctx context.Context, id string, opts ...RequestOption) (*SocialImport, *Response, error) {
	return fetch[SocialImport](ctx, s.client, "social/imports/"+url.PathEscape(id), opts)
}

// --- saved searches -------------------------------------------------------

// SocialSavedSearch is a named LinkedIn lead search.
type SocialSavedSearch struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Query     SocialSearchQuery `json:"query"`
	CreatedBy *string           `json:"created_by"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// SocialSavedSearchCreateParams saves a search.
type SocialSavedSearchCreateParams struct {
	// Name is 1 to 120 characters.
	Name  string             `json:"name"`
	Query *SocialSearchQuery `json:"query"`
}

// SocialSavedSearchUpdateParams renames a saved search or replaces its query.
// Nil fields are unchanged.
type SocialSavedSearchUpdateParams struct {
	Name  *string            `json:"name,omitempty"`
	Query *SocialSearchQuery `json:"query,omitempty"`
}

// ListSavedSearches lists the workspace's saved searches, newest first.
//
// Scope: PermReadSocial; the member needs the view-contacts permission.
func (s *SocialService) ListSavedSearches(ctx context.Context, params *ListOptions, opts ...RequestOption) (*Page[SocialSavedSearch], error) {
	q := make(url.Values)
	params.apply(q)
	return listJSON[SocialSavedSearch](ctx, s.client, "social/saved-searches", q, opts...)
}

// CreateSavedSearch saves a search and answers 201.
//
// Scope: PermManageSocial; the member needs the view-contacts permission.
func (s *SocialService) CreateSavedSearch(ctx context.Context, params *SocialSavedSearchCreateParams, opts ...RequestOption) (*SocialSavedSearch, *Response, error) {
	if params == nil {
		return nil, nil, errors.New("warmbly: saved search parameters are required")
	}
	return send[SocialSavedSearch](ctx, s.client.post, "social/saved-searches", params, opts)
}

// UpdateSavedSearch renames a saved search or replaces its query.
//
// Scope: PermManageSocial; the member needs the view-contacts permission.
func (s *SocialService) UpdateSavedSearch(ctx context.Context, id string, params *SocialSavedSearchUpdateParams, opts ...RequestOption) (*SocialSavedSearch, *Response, error) {
	if params == nil {
		params = &SocialSavedSearchUpdateParams{}
	}
	return send[SocialSavedSearch](ctx, s.client.patch, "social/saved-searches/"+url.PathEscape(id), params, opts)
}

// DeleteSavedSearch deletes a saved search and answers 204.
//
// Scope: PermManageSocial; the member needs the view-contacts permission.
func (s *SocialService) DeleteSavedSearch(ctx context.Context, id string, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, "social/saved-searches/"+url.PathEscape(id), opts...)
}

// --- profiles -------------------------------------------------------------

// SocialProfileRelation is the account's relation to a profile.
type SocialProfileRelation struct {
	NetworkDistance   string `json:"network_distance"`
	InvitationPending bool   `json:"invitation_pending"`
	IsFollowing       bool   `json:"is_following"`
}

// SocialExperience is one position on a profile.
type SocialExperience struct {
	Title     string  `json:"title"`
	Company   string  `json:"company"`
	StartedOn string  `json:"started_on,omitempty"`
	EndedOn   *string `json:"ended_on"`
}

// SocialProfile is one LinkedIn profile looked up from an account.
type SocialProfile struct {
	Person         SocialPerson          `json:"person"`
	Summary        string                `json:"summary"`
	CurrentTitle   string                `json:"current_title"`
	CurrentCompany string                `json:"current_company"`
	Industry       string                `json:"industry"`
	FollowerCount  int                   `json:"follower_count"`
	Relation       SocialProfileRelation `json:"relation"`
	Experience     []SocialExperience    `json:"experience"`
}

// SocialProfileParams names the profile to look up.
type SocialProfileParams struct {
	// Identifier is a LinkedIn profile address or public id.
	Identifier string
	// AccountID looks the profile up from that account.
	AccountID string
}

// Profile looks up one LinkedIn profile; one that does not exist fails with
// 422 [ErrCodeRecipientInvalid].
//
// Scope: PermReadSocial; the member needs the view-contacts permission.
func (s *SocialService) Profile(ctx context.Context, params *SocialProfileParams, opts ...RequestOption) (*SocialProfile, *Response, error) {
	q := make(url.Values)
	if params != nil {
		setNonEmpty(q, "identifier", params.Identifier)
		setNonEmpty(q, "account_id", params.AccountID)
	}
	return fetch[SocialProfile](ctx, s.client, withQuery("social/profiles", q), opts)
}

// --- conversations --------------------------------------------------------

// SocialParticipant is the other side of a conversation.
type SocialParticipant struct {
	ProviderID string `json:"provider_id"`
	PublicID   string `json:"public_id"`
	FullName   string `json:"full_name"`
	Headline   string `json:"headline"`
	ProfileURL string `json:"profile_url"`
	PictureURL string `json:"picture_url"`
}

// SocialConversation is one synced social conversation.
type SocialConversation struct {
	ID        string        `json:"id"`
	AccountID string        `json:"account_id"`
	Channel   SocialChannel `json:"channel"`
	// ContactID is the workspace contact the participant is, matched on the
	// handle stored for the channel.
	ContactID   *string           `json:"contact_id"`
	Participant SocialParticipant `json:"participant"`
	// Kind is GraphKit's conversation kind, "chat" by default.
	Kind               string     `json:"kind"`
	UnreadCount        int        `json:"unread_count"`
	LastMessageAt      *time.Time `json:"last_message_at"`
	LastMessagePreview string     `json:"last_message_preview"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// SocialMessage is one message of a conversation.
type SocialMessage struct {
	ID             string                 `json:"id"`
	ConversationID string                 `json:"conversation_id"`
	Channel        SocialChannel          `json:"channel,omitempty"`
	Direction      SocialMessageDirection `json:"direction"`
	Body           string                 `json:"body"`
	SentAt         *time.Time             `json:"sent_at"`
	// Status is GraphKit's delivery status.
	Status string `json:"status"`
	// Kind is GraphKit's message kind, "message" by default.
	Kind string `json:"kind"`
	// SentBy is the member who sent an outbound reply from Warmbly.
	SentBy    *string   `json:"sent_by"`
	CreatedAt time.Time `json:"created_at"`
}

// SocialActionRecord is one social campaign step queued for one contact.
type SocialActionRecord struct {
	ID           string             `json:"id"`
	AccountID    *string            `json:"account_id"`
	CampaignID   *string            `json:"campaign_id"`
	CampaignName string             `json:"campaign_name,omitempty"`
	ContactID    string             `json:"contact_id"`
	StepID       *string            `json:"step_id"`
	Channel      SocialChannel      `json:"channel"`
	Type         SocialActionType   `json:"type"`
	Status       SocialActionStatus `json:"status"`
	SkipReason   *string            `json:"skip_reason"`
	ErrorCode    *string            `json:"error_code"`
	QueuedAt     *time.Time         `json:"queued_at"`
	CompletedAt  *time.Time         `json:"completed_at"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

// SocialContactActivity is a contact's social campaign steps and
// conversations on every channel, newest first.
type SocialContactActivity struct {
	Actions       []SocialActionRecord `json:"actions"`
	Conversations []SocialConversation `json:"conversations"`
}

// SocialConversationListParams filters [SocialService.ListConversations].
type SocialConversationListParams struct {
	ListOptions
	AccountID string
	ContactID string
	Channel   SocialChannel
	// Unread keeps only conversations with unread messages.
	Unread bool
}

// SocialMessageVoice is a voice note reply: a recording or a script read in
// the account's voice.
type SocialMessageVoice struct {
	Mode    SocialVoiceMode `json:"mode"`
	AudioID string          `json:"audio_id,omitempty"`
	Script  string          `json:"script,omitempty"`
}

// SocialSendMessageParams is a reply: a Body (1 character up to the channel's
// [SocialChannelSpec.MessageMaxChars]) or, on a channel whose conversations
// take one (not Instagram), a Voice note; not both.
type SocialSendMessageParams struct {
	Body  string              `json:"body,omitempty"`
	Voice *SocialMessageVoice `json:"voice,omitempty"`
}

// ContactActivity returns a contact's social campaign steps and
// conversations on every channel, newest first, up to 100 of each.
//
// Scope: PermReadSocial; the member needs the view-contacts permission.
func (s *SocialService) ContactActivity(ctx context.Context, contactID string, opts ...RequestOption) (*SocialContactActivity, *Response, error) {
	out, resp, err := fetch[SocialContactActivity](ctx, s.client, "social/contacts/"+url.PathEscape(contactID)+"/activity", opts)
	if err != nil {
		return nil, resp, err
	}
	if out.Actions == nil {
		out.Actions = []SocialActionRecord{}
	}
	if out.Conversations == nil {
		out.Conversations = []SocialConversation{}
	}
	return out, resp, nil
}

// ListConversations lists the workspace's social conversations.
//
// Scope: PermReadSocial; the member needs the access-unibox permission.
func (s *SocialService) ListConversations(ctx context.Context, params *SocialConversationListParams, opts ...RequestOption) (*Page[SocialConversation], error) {
	q := make(url.Values)
	if params != nil {
		params.apply(q)
		setNonEmpty(q, "account_id", params.AccountID)
		setNonEmpty(q, "contact_id", params.ContactID)
		setNonEmpty(q, "channel", string(params.Channel))
		if params.Unread {
			q.Set("unread", "true")
		}
	}
	return listJSON[SocialConversation](ctx, s.client, "social/conversations", q, opts...)
}

// GetConversation returns one conversation.
//
// Scope: PermReadSocial; the member needs the access-unibox permission.
func (s *SocialService) GetConversation(ctx context.Context, id string, opts ...RequestOption) (*SocialConversation, *Response, error) {
	return fetch[SocialConversation](ctx, s.client, socialConversationPath(id), opts)
}

// ListMessages lists a conversation's messages.
//
// Scope: PermReadSocial; the member needs the access-unibox permission.
func (s *SocialService) ListMessages(ctx context.Context, id string, params *ListOptions, opts ...RequestOption) (*Page[SocialMessage], error) {
	q := make(url.Values)
	params.apply(q)
	return listJSON[SocialMessage](ctx, s.client, socialConversationPath(id)+"/messages", q, opts...)
}

// SendMessage sends a reply from the conversation's account and answers 201.
//
// Scope: PermManageSocial; the member needs the access-unibox permission.
func (s *SocialService) SendMessage(ctx context.Context, id string, params *SocialSendMessageParams, opts ...RequestOption) (*SocialMessage, *Response, error) {
	if params == nil {
		return nil, nil, errors.New("warmbly: a message body or voice note is required")
	}
	return send[SocialMessage](ctx, s.client.post, socialConversationPath(id)+"/messages", params, opts)
}

// MarkConversationRead marks a conversation read at GraphKit and in Warmbly
// and answers 204.
//
// Scope: PermReadSocial; the member needs the access-unibox permission.
func (s *SocialService) MarkConversationRead(ctx context.Context, id string, opts ...RequestOption) (*Response, error) {
	return s.client.post(ctx, socialConversationPath(id)+"/read", nil, nil, opts...)
}

func socialConversationPath(id string) string {
	return "social/conversations/" + url.PathEscape(id)
}
