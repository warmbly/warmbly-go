package warmbly

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"time"
)

// UniboxService is the unified inbox: every connected mailbox's mail in one
// place, plus replying, composing, snoozing, conversation labels, scheduled
// sends, autosaved drafts and the AI drafting surfaces.
//
// List rows are previews: they carry a snippet, never the body. Read a single
// message with [UniboxService.Get] to receive its plain-text body and a
// sanitized HTML body.
type UniboxService service

// Canonical mail folders. Every message is filed in exactly one, derived from
// where the provider placed it at sync time. They are accepted by
// [UniboxListParams.Folder] and [UniboxService.MarkFolderSeen], and reported in
// [UniboxMessage.Folder] and [UniboxOverview.Folders].
const (
	FolderInbox   = "inbox"
	FolderSent    = "sent"
	FolderDrafts  = "drafts"
	FolderArchive = "archive"
	FolderSpam    = "spam"
	FolderTrash   = "trash"
)

// Message directions accepted by [UniboxListParams.Direction].
const (
	// DirectionSent matches messages sent from the workspace's own mailboxes.
	DirectionSent = "sent"
	// DirectionReceived matches everything else.
	DirectionReceived = "received"
)

// UniboxThread is one conversation in the unified inbox list. It is a preview
// row: Snippet is the only body text it carries.
type UniboxThread struct {
	ID       string   `json:"id"`
	EmailID  string   `json:"email_id"`
	ThreadID string   `json:"thread_id"`
	FromAddr []string `json:"from_addr"`
	ToAddr   []string `json:"to_addr"`
	Subject  string   `json:"subject"`
	Snippet  string   `json:"snippet"`
	// InternalDate is the provider's timestamp for the newest message.
	InternalDate time.Time `json:"internal_date"`
	Seen         bool      `json:"seen"`
	MessageCount int       `json:"message_count"`
	HasUnread    bool      `json:"has_unread"`
	// Labels are the conversation labels on the thread. They share the
	// category registry with contact tags.
	Labels []MiniCategory `json:"labels,omitempty"`
	// AIDraftSkipReason says why the inbox agent wrote no draft for the
	// message; nil when it did not skip it.
	AIDraftSkipReason *string `json:"ai_draft_skip_reason,omitempty"`
	// CampaignID is the campaign the conversation belongs to; nil when none of
	// its messages is or answers a campaign send.
	CampaignID *string `json:"campaign_id,omitempty"`
}

// UniboxMessage is a single message, as returned by [UniboxService.Get] and by
// the rows of [UniboxService.Thread].
//
// The two endpoints spell the envelope differently on the wire (the single
// read uses "from", "to" and "date"; thread rows use "from_addr", "to_addr" and
// "sent_date"). The SDK accepts both and exposes one shape. Bodies are only
// present on a single read; thread rows carry the snippet.
type UniboxMessage struct {
	ID      string `json:"id"`
	EmailID string `json:"email_id"`
	// Mailbox is the provider-side folder id.
	Mailbox int `json:"mailbox,omitempty"`
	// Folder is the canonical folder the message is filed in: one of the
	// Folder* constants. Empty on mail synced before folder tracking.
	Folder    string   `json:"folder,omitempty"`
	ThreadID  string   `json:"thread_id"`
	MessageID string   `json:"message_id,omitempty"`
	GmailID   string   `json:"gmail_id,omitempty"`
	ParentID  string   `json:"parent_id,omitempty"`
	UID       int      `json:"uid,omitempty"`
	ModSeq    int      `json:"mod_seq,omitempty"`
	Flags     []string `json:"flags,omitempty"`

	BCC       []string `json:"bcc,omitempty"`
	CC        []string `json:"cc,omitempty"`
	FromAddr  []string `json:"from_addr,omitempty"`
	InReplyTo []string `json:"in_reply_to,omitempty"`
	ReplyTo   []string `json:"reply_to,omitempty"`
	ToAddr    []string `json:"to_addr,omitempty"`

	Subject      string    `json:"subject"`
	Size         int       `json:"size,omitempty"`
	InternalDate time.Time `json:"internal_date"`
	SentDate     time.Time `json:"sent_date,omitempty"`
	Snippet      string    `json:"snippet,omitempty"`
	Seen         bool      `json:"seen"`

	// BodyPlain is the plain-text body. BodyHTML is sanitized for display:
	// scripts, event handlers and unsafe URL schemes are stripped before it
	// leaves the API.
	BodyPlain string `json:"body_plain,omitempty"`
	BodyHTML  string `json:"body_html,omitempty"`
	// BodyTruncated is true when the stored body could not be read, in which
	// case BodyPlain holds only the preview snippet. Show a notice rather than
	// presenting the partial text as the whole message.
	BodyTruncated bool `json:"body_truncated,omitempty"`
	// The fields below are set on [UniboxService.Thread] rows only.

	// AnswersMailboxID is the mailbox that sent the email this message
	// replies to, when the reply landed in a different, shared inbox.
	AnswersMailboxID *string `json:"answers_mailbox_id,omitempty"`
	// SentCopy is true for a message filed in Sent. It is for display: a
	// folder does not prove who wrote the message.
	SentCopy *bool `json:"sent_copy,omitempty"`
	// ReplyParentID is the stored message this one answers directly.
	ReplyParentID *string `json:"reply_parent_id,omitempty"`
	// ExcludeFromReply marks a draft or a filed forward, which is not part of
	// the reply chain.
	ExcludeFromReply bool `json:"exclude_from_reply,omitempty"`

	UpdatedAt time.Time `json:"updated_at,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

// UnmarshalJSON accepts both envelope spellings the API uses for a message; see
// the type comment.
func (m *UniboxMessage) UnmarshalJSON(data []byte) error {
	type plain UniboxMessage
	var aux struct {
		plain
		From    []string   `json:"from"`
		To      []string   `json:"to"`
		Date    *time.Time `json:"date"`
		ReplyTo []string   `json:"ReplyTo"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*m = UniboxMessage(aux.plain)
	if len(m.FromAddr) == 0 {
		m.FromAddr = aux.From
	}
	if len(m.ToAddr) == 0 {
		m.ToAddr = aux.To
	}
	if len(m.ReplyTo) == 0 {
		m.ReplyTo = aux.ReplyTo
	}
	if m.SentDate.IsZero() && aux.Date != nil {
		m.SentDate = *aux.Date
	}
	return nil
}

// UniboxOverview is the inbox sidebar: totals across the workspace, and per
// folder, per mailbox and per label.
type UniboxOverview struct {
	Total         int `json:"total"`
	Unread        int `json:"unread"`
	Today         int `json:"today"`
	Week          int `json:"week"`
	Snoozed       int `json:"snoozed"`
	AwaitingReply int `json:"awaiting_reply"`
	// AwaitingAgentDraft counts threads with a pending inbox-agent draft
	// waiting for review; see [UniboxService.AgentDrafts].
	AwaitingAgentDraft int `json:"awaiting_agent_draft"`
	// ScheduledPending is how many sends are queued but not yet out, capped
	// for display at ScheduledPendingMax.
	ScheduledPending    int `json:"scheduled_pending"`
	ScheduledPendingMax int `json:"scheduled_pending_max,omitempty"`
	// SocialUnread counts social conversations with unread messages. It is
	// nil without the social add-on, or for a key without [PermReadSocial].
	SocialUnread *int64 `json:"social_unread,omitempty"`
	// Automated counts conversations no person wrote in, which the other
	// counts leave out.
	Automated       int `json:"automated"`
	AutomatedUnread int `json:"automated_unread"`
	// Drafts counts threads with a mailbox draft or a pending agent draft.
	Drafts int `json:"drafts"`

	// Folders always lists all six canonical folders, zero-filled, in sidebar
	// order.
	Folders    []UniboxFolderCount  `json:"folders,omitempty"`
	Mailboxes  []UniboxMailboxCount `json:"mailboxes,omitempty"`
	Tags       []UniboxLabelCount   `json:"tags,omitempty"`
	Categories []UniboxLabelCount   `json:"categories,omitempty"`

	GeneratedAt      time.Time `json:"generated_at,omitempty"`
	WindowTodayStart time.Time `json:"window_today_start,omitempty"`
	WindowWeekStart  time.Time `json:"window_week_start,omitempty"`
}

// UniboxFolderCount is one canonical folder's thread counts.
type UniboxFolderCount struct {
	// Folder is one of the Folder* constants.
	Folder string `json:"folder"`
	Unread int    `json:"unread"`
	Total  int    `json:"total"`
}

// UniboxMailboxCount is one mailbox's share of the inbox.
type UniboxMailboxCount struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Name   string `json:"name,omitempty"`
	Unread int    `json:"unread"`
	Total  int    `json:"total"`
}

// UniboxLabelCount is one tag's or label's share of the inbox.
type UniboxLabelCount struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Color  string `json:"color,omitempty"`
	Unread int    `json:"unread"`
	Total  int    `json:"total"`
}

// UniboxSnooze hides a thread until SnoozedUntil, at which point it returns to
// the inbox.
type UniboxSnooze struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	ThreadID     string    `json:"thread_id"`
	SnoozedUntil time.Time `json:"snoozed_until"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
	UpdatedAt    time.Time `json:"updated_at,omitempty"`
}

// ScheduledSend is a queued outbound message that has not left yet.
type ScheduledSend struct {
	TaskID       string    `json:"task_id"`
	ScheduledAt  time.Time `json:"scheduled_at"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
	AccountID    string    `json:"account_id"`
	AccountEmail string    `json:"account_email,omitempty"`
	AccountName  string    `json:"account_name,omitempty"`
	To           []string  `json:"to,omitempty"`
	CC           []string  `json:"cc,omitempty"`
	BCC          []string  `json:"bcc,omitempty"`
	Subject      string    `json:"subject"`
	Snippet      string    `json:"snippet,omitempty"`
	// ThreadID is the conversation the message will land in, when it was
	// queued as a reply.
	ThreadID string `json:"thread_id,omitempty"`
}

// Read filters for [UniboxListParams.ReadState].
const (
	UniboxReadStateRead   = "read"
	UniboxReadStateUnread = "unread"
)

// Orders for [UniboxListParams.Sort].
const (
	UniboxSortNewest = "newest"
	UniboxSortOldest = "oldest"
)

// UniboxListParams filters and paginates the unified inbox.
type UniboxListParams struct {
	ListOptions
	// From and Subject are substring filters.
	From    string
	Subject string
	// Address matches conversations with one person in either direction: mail
	// they sent, and mail sent to them.
	Address string
	// Direction is [DirectionSent] or [DirectionReceived]. Empty returns both.
	Direction string
	// Folder narrows to one canonical folder (a Folder* constant). Empty
	// searches every folder except spam and trash; an unknown value is a 400.
	Folder string
	// Unseen set to true restricts to threads with unread messages, and set
	// to false to threads with none. ReadState, when set, wins.
	Unseen *bool
	// ReadState is [UniboxReadStateRead] or [UniboxReadStateUnread]; empty
	// applies no read filter beyond Unseen.
	ReadState string
	// Sort is [UniboxSortNewest] (the default) or [UniboxSortOldest].
	Sort string
	// WaitingOnMe restricts to conversations waiting on a reply from the
	// workspace. It works only on the Inbox or a mailbox view: combined with
	// another Folder, Direction, Subject, From, Address or AwaitingReply it
	// answers 400 [ErrCodeInvalidFilter]. An older
	// server ignores it; [UniboxService.ListWaitingOnMe] cannot be ignored.
	WaitingOnMe *bool
	// AwaitingReply restricts to threads whose latest message you sent.
	AwaitingReply *bool
	// AgentDrafts restricts to threads with a pending inbox-agent draft.
	AgentDrafts *bool
	// Uncategorized restricts to threads carrying no conversation labels.
	Uncategorized *bool
	// Snoozed set to true returns only snoozed threads. Leave it nil to
	// exclude snoozed threads, which is the default; the server ignores an
	// explicit false. Set SnoozedAny to include snoozed and unsnoozed threads
	// alike.
	Snoozed    *bool
	SnoozedAny bool
	// Since and Until bound the thread date.
	Since time.Time
	Until time.Time
	// EmailID restricts to one mailbox; EmailIDs matches any of several.
	EmailID  string
	EmailIDs []string
	// CategoryIDs matches threads carrying any of the given conversation
	// labels.
	CategoryIDs []string
	// CampaignID matches a campaign's sends, their replies and the messages
	// threaded with either. One outside the caller's grants is a 404.
	CampaignID string
}

func (p *UniboxListParams) values() url.Values {
	q := make(url.Values)
	if p == nil {
		return q
	}
	p.apply(q)
	setNonEmpty(q, "from", p.From)
	setNonEmpty(q, "subject", p.Subject)
	setNonEmpty(q, "address", p.Address)
	setNonEmpty(q, "direction", p.Direction)
	setNonEmpty(q, "folder", p.Folder)
	switch {
	case p.ReadState != "":
		q.Set("read_state", p.ReadState)
	case p.Unseen != nil && *p.Unseen:
		q.Set("unseen", "true")
	case p.Unseen != nil:
		q.Set("read_state", UniboxReadStateRead)
	}
	setNonEmpty(q, "sort", p.Sort)
	setBool(q, "waiting_on_me", p.WaitingOnMe)
	setBool(q, "awaiting_reply", p.AwaitingReply)
	setBool(q, "agent_drafts", p.AgentDrafts)
	setBool(q, "uncategorized", p.Uncategorized)
	if p.SnoozedAny {
		q.Set("snoozed", "any")
	} else {
		setBool(q, "snoozed", p.Snoozed)
	}
	setNonEmpty(q, "since", formatDay(p.Since))
	setNonEmpty(q, "until", formatDay(p.Until))
	setNonEmpty(q, "email_id", p.EmailID)
	setNonEmpty(q, "email_ids", strings.Join(p.EmailIDs, ","))
	setNonEmpty(q, "category_ids", strings.Join(p.CategoryIDs, ","))
	setNonEmpty(q, "campaign_id", p.CampaignID)
	return q
}

// UniboxReplyParams sends a reply from a mailbox into an existing thread.
type UniboxReplyParams struct {
	EmailAccountID string   `json:"email_account_id"`
	To             []string `json:"to"`
	CC             []string `json:"cc,omitempty"`
	BCC            []string `json:"bcc,omitempty"`
	Subject        string   `json:"subject"`
	BodyHTML       string   `json:"body_html,omitempty"`
	BodyPlain      string   `json:"body_plain,omitempty"`
	// InReplyTo holds the Message-IDs being replied to, and ThreadID keeps the
	// message in the provider's conversation. When InReplyTo is empty and
	// ThreadID is set, the server fills InReplyTo with the thread's latest
	// Message-ID so the reply nests in the recipient's client too.
	InReplyTo []string `json:"in_reply_to,omitempty"`
	ThreadID  string   `json:"thread_id,omitempty"`
	// SendMode is [SendModeInstant] (the default), [SendModeSmart] or
	// [SendModeScheduled].
	SendMode    string     `json:"send_mode,omitempty"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// ForwardMessageID forwards that stored message under the body and the
	// signature instead of replying. It discloses the message, so it also
	// needs the read_unibox scope and access to the message's mailbox.
	ForwardMessageID string `json:"forward_message_id,omitempty"`
	// QuoteMessageID quotes that stored message under the reply, the way mail
	// clients do, with the same extra access as a forward. Without it the
	// reply carries only the body sent here. Ignored on a forward.
	QuoteMessageID string `json:"quote_message_id,omitempty"`
	// QuoteHistoryIDs adds the earlier messages
	// [UniboxService.ReplyHistory] returned, in that order (at most 11). It
	// needs QuoteMessageID and ThreadID; a chain that changed since is a 400.
	QuoteHistoryIDs []string `json:"quote_history_ids,omitempty"`
}

// UniboxComposeParams sends a brand-new outbound email. Unlike a reply it is
// checked against the workspace suppression list before being queued: a
// suppressed recipient anywhere in To, CC or BCC fails the whole call with a
// 400.
type UniboxComposeParams struct {
	// EmailAccountID picks the sending mailbox. Leave it empty (or set it to
	// "auto") to let the server choose the best mailbox for the first
	// recipient; see [UniboxService.ComposeCandidates].
	EmailAccountID string `json:"email_account_id,omitempty"`
	// FromTagID scopes an automatic pick to mailboxes carrying that tag. It is
	// ignored when EmailAccountID names a mailbox.
	FromTagID string   `json:"from_tag_id,omitempty"`
	To        []string `json:"to"`
	CC        []string `json:"cc,omitempty"`
	BCC       []string `json:"bcc,omitempty"`
	Subject   string   `json:"subject"`
	BodyHTML  string   `json:"body_html,omitempty"`
	BodyPlain string   `json:"body_plain,omitempty"`
	// SendMode is [SendModeInstant] (the default), [SendModeSmart] or
	// [SendModeScheduled].
	SendMode    string     `json:"send_mode,omitempty"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// ComposeResult is returned when a composed message has been accepted for
// delivery. Beyond the queued send it reports which mailbox was used, which
// matters when the server picked it.
type ComposeResult struct {
	SendResult
	// AccountID and AccountEmail identify the sending mailbox.
	AccountID    string `json:"account_id"`
	AccountEmail string `json:"account_email"`
	// Auto is true when the server chose the mailbox, in which case
	// PickedReason explains the choice in words.
	Auto         bool   `json:"auto"`
	PickedReason string `json:"picked_reason,omitempty"`
}

// ComposeCandidates is the compose mailbox picker: every active mailbox scored
// against the recipient, the automatic recommendation and why, plus what is
// known about the address.
type ComposeCandidates struct {
	Accounts []ComposeCandidate `json:"accounts"`
	// RecommendedAccountID is what automatic selection would pick.
	RecommendedAccountID *string `json:"recommended_account_id"`
	RecommendedReason    string  `json:"recommended_reason"`
	// Contact is the resolved contact for the address, when there is one.
	Contact *Contact `json:"contact"`
	// Suppression is non-nil when the address is suppressed workspace-wide, in
	// which case a compose to it will be rejected.
	Suppression *ComposeSuppression `json:"suppression"`
}

// ComposeSuppression explains why an address cannot be mailed.
type ComposeSuppression struct {
	Reason string `json:"reason"`
}

// ComposeCandidate is one mailbox scored as a sender for a recipient.
type ComposeCandidate struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Provider string `json:"provider"`
	// AuthState is the sending domain's SPF/DKIM/DMARC verdict.
	AuthState    string `json:"auth_state"`
	WarmupActive bool   `json:"warmup_active"`
	DailyLimit   int    `json:"daily_limit"`
	SentToday    int    `json:"sent_today"`
	// RemainingToday is how much of the daily allowance is left.
	RemainingToday int `json:"remaining_today"`
	// HistoryMessages counts prior traffic between this mailbox and the
	// recipient, which is the strongest affinity signal.
	HistoryMessages int        `json:"history_messages"`
	LastContactAt   *time.Time `json:"last_contact_at,omitempty"`
	// Score ranks the candidate; Reasons explains the ranking in words.
	Score       int      `json:"score"`
	Reasons     []string `json:"reasons"`
	Recommended bool     `json:"recommended"`
}

// ComposeDraft is an autosaved compose draft. Ids are client-generated, which
// makes the upsert idempotent under debounced autosave.
type ComposeDraft struct {
	ID             string   `json:"id"`
	EmailAccountID *string  `json:"email_account_id,omitempty"`
	To             []string `json:"to"`
	CC             []string `json:"cc"`
	BCC            []string `json:"bcc"`
	Subject        string   `json:"subject"`
	Body           string   `json:"body"`
	// BodyHTML is the formatted body, when the draft has one.
	BodyHTML  string    `json:"body_html"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedAt time.Time `json:"created_at"`
}

// ComposeDraftParams is the body of an autosave. The server rejects a draft
// over 100,000 body bytes, 1,000 subject bytes or 100 recipients per field.
type ComposeDraftParams struct {
	// EmailAccountID is the chosen mailbox; empty or "auto" stores none.
	EmailAccountID string   `json:"email_account_id,omitempty"`
	To             []string `json:"to,omitempty"`
	CC             []string `json:"cc,omitempty"`
	BCC            []string `json:"bcc,omitempty"`
	Subject        string   `json:"subject,omitempty"`
	Body           string   `json:"body,omitempty"`
	// BodyHTML is the formatted body, when the draft has one.
	BodyHTML string `json:"body_html,omitempty"`
}

// AIDraft is a generated draft. It is never sent by the call that produced it.
type AIDraft struct {
	// Text is the drafted message. It is empty when the model asked a
	// clarifying Question instead.
	Text string `json:"text,omitempty"`
	// Question is a single clarifying question, returned when the request gave
	// the model too little to work with.
	Question string `json:"question,omitempty"`
	// CreditsCharged is what this draft cost; CreditsRemaining is the balance
	// afterwards.
	CreditsCharged   int    `json:"credits_charged"`
	CreditsRemaining int    `json:"credits_remaining"`
	TokensUsed       int    `json:"tokens_used"`
	Model            string `json:"model"`
	// Grounding reports what context the draft was written against. It is only
	// returned by [UniboxService.DraftCompose].
	Grounding *AIDraftGrounding `json:"grounding,omitempty"`
}

// AIDraftGrounding reports which context sources fed a compose draft.
type AIDraftGrounding struct {
	// Contact is true when a contact record was found for the recipient.
	Contact bool `json:"contact"`
	// History is how many prior messages with the address were included. The
	// model reads their stored text, not just the preview lines.
	History int `json:"history"`
	// VoiceProfile is true when the workspace voice profile was applied.
	VoiceProfile bool `json:"voice_profile"`
}

// Inbox-agent draft states returned in [AgentDraft.Status].
const (
	AgentDraftPending   = "pending"
	AgentDraftApproved  = "approved"
	AgentDraftDiscarded = "discarded"
)

// AgentDraft is a reply the inbox agent suggested for an inbound human reply.
// It waits for approval unless [AgentDraft.AutomaticReply] is set.
type AgentDraft struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organization_id"`
	EmailAccountID string `json:"email_account_id"`
	// OwnerUserID is the mailbox owner; an approved send goes out as them.
	OwnerUserID string `json:"owner_user_id"`
	ThreadID    string `json:"thread_id"`
	// SourceMessageID is the inbound message being replied to.
	SourceMessageID *string `json:"source_message_id,omitempty"`
	ContactID       *string `json:"contact_id,omitempty"`
	CampaignID      *string `json:"campaign_id,omitempty"`

	ToAddr  string `json:"to_addr"`
	Subject string `json:"subject"`
	// InReplyTo is the Message-ID referenced on send.
	InReplyTo string `json:"in_reply_to"`
	Body      string `json:"body"`
	// AutomaticReply is "interested", "details" or "meeting" when one of the
	// workspace's [InboxReplyRules] will send the draft by itself, after at
	// least 30 seconds. Discard it before then to stop it.
	AutomaticReply string `json:"automatic_reply,omitempty"`
	// IntentClass is how the agent read the inbound reply, and Confidence how
	// sure it was.
	IntentClass string  `json:"intent_class"`
	Confidence  float64 `json:"confidence"`
	Model       string  `json:"model"`
	// Status is one of the AgentDraft* constants.
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// List returns a page of inbox threads, newest first. Rows are previews; see
// [UniboxService.Get] for bodies.
func (s *UniboxService) List(ctx context.Context, params *UniboxListParams, opts ...RequestOption) (*Page[UniboxThread], error) {
	return listJSON[UniboxThread](ctx, s.client, "unibox", params.values(), opts...)
}

// ListWaitingOnMe is [UniboxService.List] restricted to conversations waiting
// on a reply from the workspace, on a route an older server answers with 404
// instead of ignoring the filter. The same filter limits as
// [UniboxListParams.WaitingOnMe] apply. Needs the read_unibox scope.
func (s *UniboxService) ListWaitingOnMe(ctx context.Context, params *UniboxListParams, opts ...RequestOption) (*Page[UniboxThread], error) {
	q := params.values()
	q.Del("waiting_on_me")
	return listJSON[UniboxThread](ctx, s.client, "unibox/waiting-on-me", q, opts...)
}

// UnseenCount returns how many unread messages there are, across the workspace
// or in a single mailbox when emailID is set.
func (s *UniboxService) UnseenCount(ctx context.Context, emailID string, opts ...RequestOption) (int, *Response, error) {
	q := make(url.Values)
	setNonEmpty(q, "email_id", emailID)
	var out struct {
		Count int `json:"count"`
	}
	resp, err := s.client.get(ctx, withQuery("unibox/count", q), &out, opts...)
	if err != nil {
		return 0, resp, err
	}
	return out.Count, resp, nil
}

// Overview returns the inbox sidebar counts.
func (s *UniboxService) Overview(ctx context.Context, opts ...RequestOption) (*UniboxOverview, *Response, error) {
	return fetch[UniboxOverview](ctx, s.client, "unibox/overview", opts)
}

// Thread returns a page of the messages in one conversation, oldest first.
// Pass an empty emailID to search every mailbox. Rows carry the snippet, not
// the body.
func (s *UniboxService) Thread(ctx context.Context, threadID, emailID string, params *ListOptions, opts ...RequestOption) (*Page[UniboxMessage], error) {
	q := make(url.Values)
	params.apply(q)
	q.Set("thread_id", threadID)
	setNonEmpty(q, "email_id", emailID)
	return listJSON[UniboxMessage](ctx, s.client, "unibox/thread", q, opts...)
}

// Get returns a single message by id, including its plain-text body and a
// sanitized HTML body. Check [UniboxMessage.BodyTruncated] before treating
// BodyPlain as the whole message.
func (s *UniboxService) Get(ctx context.Context, id string, opts ...RequestOption) (*UniboxMessage, *Response, error) {
	return fetch[UniboxMessage](ctx, s.client, "unibox/"+url.PathEscape(id), opts)
}

// ThreadLabels returns the conversation labels on a thread.
func (s *UniboxService) ThreadLabels(ctx context.Context, threadID string, opts ...RequestOption) ([]MiniCategory, *Response, error) {
	q := url.Values{"thread_id": {threadID}}
	return fetchData[MiniCategory](ctx, s.client, withQuery("unibox/thread/labels", q), opts)
}

// SetThreadLabels replaces a thread's conversation labels wholesale, which
// makes it idempotent. Labels are contact categories; manage them with
// [GroupService]. A nil or empty categoryIDs clears the labels.
func (s *UniboxService) SetThreadLabels(ctx context.Context, threadID string, categoryIDs []string, opts ...RequestOption) ([]MiniCategory, *Response, error) {
	if categoryIDs == nil {
		// The server requires the list; null is refused.
		categoryIDs = []string{}
	}
	body := struct {
		ThreadID    string   `json:"thread_id"`
		CategoryIDs []string `json:"category_ids"`
	}{ThreadID: threadID, CategoryIDs: categoryIDs}
	return sendData[MiniCategory](ctx, s.client.put, "unibox/thread/labels", body, opts)
}

// MarkSeen marks up to 500 messages read or unread by id. To sweep a whole
// folder use [UniboxService.MarkFolderSeen].
func (s *UniboxService) MarkSeen(ctx context.Context, emailIDs []string, seen bool, opts ...RequestOption) (*Response, error) {
	body := struct {
		EmailIDs []string `json:"email_ids"`
		Seen     bool     `json:"seen"`
	}{EmailIDs: emailIDs, Seen: seen}
	return s.client.patch(ctx, "unibox/seen", body, nil, opts...)
}

// MarkThreadsSeen marks up to 500 whole conversations read or unread. Each
// entry is a thread id, or a message id for mail that never got one. Needs the
// write_unibox scope.
func (s *UniboxService) MarkThreadsSeen(ctx context.Context, threadIDs []string, seen bool, opts ...RequestOption) (*Response, error) {
	body := struct {
		ThreadIDs []string `json:"thread_ids"`
		Seen      bool     `json:"seen"`
	}{ThreadIDs: threadIDs, Seen: seen}
	return s.client.patch(ctx, "unibox/seen", body, nil, opts...)
}

// MarkFolderSeen marks every message in one canonical folder (a Folder*
// constant) read or unread, workspace-wide. A folder sweep and an id list are
// different requests: the server rejects a body that carries both, which is
// why this is a separate method from [UniboxService.MarkSeen].
func (s *UniboxService) MarkFolderSeen(ctx context.Context, folder string, seen bool, opts ...RequestOption) (*Response, error) {
	body := struct {
		Folder string `json:"folder"`
		Seen   bool   `json:"seen"`
	}{Folder: folder, Seen: seen}
	return s.client.patch(ctx, "unibox/seen", body, nil, opts...)
}

// Reply sends a reply into an existing thread.
func (s *UniboxService) Reply(ctx context.Context, params *UniboxReplyParams, opts ...RequestOption) (*SendResult, *Response, error) {
	return send[SendResult](ctx, s.client.post, "unibox/reply", params, opts)
}

// Compose sends a brand-new outbound email and reports which mailbox sent it.
func (s *UniboxService) Compose(ctx context.Context, params *UniboxComposeParams, opts ...RequestOption) (*ComposeResult, *Response, error) {
	return send[ComposeResult](ctx, s.client.post, "unibox/compose", params, opts)
}

// ComposeCandidates scores the workspace's mailboxes as senders for one
// recipient, so a picker can explain the automatic choice.
func (s *UniboxService) ComposeCandidates(ctx context.Context, to string, opts ...RequestOption) (*ComposeCandidates, *Response, error) {
	q := make(url.Values)
	setNonEmpty(q, "to", to)
	return fetch[ComposeCandidates](ctx, s.client, withQuery("unibox/compose/candidates", q), opts)
}

// DraftCompose writes a new email grounded in the contact record, prior
// correspondence and the workspace voice profile. It spends AI credits and
// never sends. When the request gives it too little to work with it returns a
// clarifying [AIDraft.Question] instead of a draft.
func (s *UniboxService) DraftCompose(ctx context.Context, to, subject, instruction string, opts ...RequestOption) (*AIDraft, *Response, error) {
	body := struct {
		To          string `json:"to,omitempty"`
		Subject     string `json:"subject,omitempty"`
		Instruction string `json:"instruction,omitempty"`
	}{To: to, Subject: subject, Instruction: instruction}
	return send[AIDraft](ctx, s.client.post, "unibox/compose/draft", body, opts)
}

// DraftReply writes a reply grounded in the thread's stored message text. It
// spends AI credits and never sends.
func (s *UniboxService) DraftReply(ctx context.Context, threadID, instruction string, opts ...RequestOption) (*AIDraft, *Response, error) {
	body := struct {
		ThreadID    string `json:"thread_id"`
		Instruction string `json:"instruction,omitempty"`
	}{ThreadID: threadID, Instruction: instruction}
	return send[AIDraft](ctx, s.client.post, "unibox/reply/draft", body, opts)
}

// --- autosaved compose drafts ---

// Drafts returns the caller's autosaved compose drafts.
func (s *UniboxService) Drafts(ctx context.Context, opts ...RequestOption) ([]ComposeDraft, *Response, error) {
	return fetchData[ComposeDraft](ctx, s.client, "unibox/drafts", opts)
}

// SaveDraft creates or replaces an autosaved compose draft. The id is
// client-generated, so repeating the call with the same id is an update rather
// than a new draft.
func (s *UniboxService) SaveDraft(ctx context.Context, id string, params *ComposeDraftParams, opts ...RequestOption) (*Response, error) {
	return s.client.put(ctx, "unibox/drafts/"+url.PathEscape(id), params, nil, opts...)
}

// DeleteDraft discards an autosaved compose draft.
func (s *UniboxService) DeleteDraft(ctx context.Context, id string, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, "unibox/drafts/"+url.PathEscape(id), opts...)
}

// Peek is [UniboxService.Get] without marking the message read. An older
// server marks it read anyway. Needs the read_unibox scope.
func (s *UniboxService) Peek(ctx context.Context, id string, opts ...RequestOption) (*UniboxMessage, *Response, error) {
	return fetch[UniboxMessage](ctx, s.client, "unibox/"+url.PathEscape(id)+"?mark_seen=false", opts)
}

// ReplyHistory is the earlier part of a conversation a quoted message does not
// already carry in its own body.
type ReplyHistory struct {
	// Messages run from the nearest parent back. Pass their ids, in this
	// order, as [UniboxReplyParams.QuoteHistoryIDs].
	Messages []ReplyHistoryMessage `json:"messages"`
	// Notice says why the history is incomplete, for example "unavailable";
	// empty when it is whole.
	Notice string `json:"notice,omitempty"`
}

// ReplyHistoryMessage is one earlier message.
type ReplyHistoryMessage struct {
	ID        string    `json:"id"`
	From      string    `json:"from"`
	Date      time.Time `json:"date"`
	BodyPlain string    `json:"body_plain"`
}

// ReplyHistory previews the earlier messages a reply quoting id could add,
// without marking anything read. Needs the read_unibox scope.
func (s *UniboxService) ReplyHistory(ctx context.Context, id string, opts ...RequestOption) (*ReplyHistory, *Response, error) {
	return fetch[ReplyHistory](ctx, s.client, "unibox/"+url.PathEscape(id)+"/reply-history", opts)
}

// --- inbox-agent drafts ---

// AgentDrafts returns the workspace's pending inbox-agent drafts, newest
// first. The agent only runs when the workspace has opted in via
// [Organization.InboxAgentEnabled].
func (s *UniboxService) AgentDrafts(ctx context.Context, opts ...RequestOption) ([]AgentDraft, *Response, error) {
	return fetchData[AgentDraft](ctx, s.client, "unibox/agent-drafts", opts)
}

// ThreadAgentDrafts returns every pending inbox-agent draft in one
// conversation, with no 100-draft cap. Needs the read_unibox scope.
func (s *UniboxService) ThreadAgentDrafts(ctx context.Context, threadID string, opts ...RequestOption) ([]AgentDraft, *Response, error) {
	q := url.Values{"thread_id": {threadID}}
	return fetchData[AgentDraft](ctx, s.client, withQuery("unibox/agent-drafts", q), opts)
}

// ApproveAgentDraft sends an agent draft through the normal reply path,
// optionally replacing its body first. Approval is claimed before the send, so
// two concurrent approvals can never double-send; the loser gets a 409. If the
// send itself fails the draft returns to pending so it can be retried, unless
// the saved send could not be canceled: then the draft stays claimed and the
// call answers 409 [ErrCodeDraftSendUncertain]. Check Scheduled and Sent
// before replying again. A restricted member needs access to every mailbox in
// the conversation.
func (s *UniboxService) ApproveAgentDraft(ctx context.Context, id, body string, opts ...RequestOption) (*SendResult, *Response, error) {
	req := struct {
		Body string `json:"body,omitempty"`
	}{Body: body}
	return send[SendResult](ctx, s.client.post, "unibox/agent-drafts/"+url.PathEscape(id)+"/approve", req, opts)
}

// ApproveReviewedAgentDraft is [UniboxService.ApproveAgentDraft] that sends the
// reviewed body only while the draft still has the reviewed subject. A draft
// that changed since answers 409 [ErrCodeDraftChanged] with nothing sent. The
// body is required. An older server ignores the check.
func (s *UniboxService) ApproveReviewedAgentDraft(ctx context.Context, id, body, subject string, opts ...RequestOption) (*SendResult, *Response, error) {
	req := struct {
		Body            string `json:"body"`
		ExpectedSubject string `json:"expected_subject"`
	}{Body: body, ExpectedSubject: subject}
	return send[SendResult](ctx, s.client.post, "unibox/agent-drafts/"+url.PathEscape(id)+"/approve", req, opts)
}

// DiscardAgentDraft throws an agent draft away unsent.
func (s *UniboxService) DiscardAgentDraft(ctx context.Context, id string, opts ...RequestOption) (*Response, error) {
	return s.client.post(ctx, "unibox/agent-drafts/"+url.PathEscape(id)+"/discard", nil, nil, opts...)
}

// --- snoozes ---

// Snoozes returns the caller's active snoozes.
func (s *UniboxService) Snoozes(ctx context.Context, opts ...RequestOption) ([]UniboxSnooze, *Response, error) {
	return fetchData[UniboxSnooze](ctx, s.client, "unibox/snoozes", opts)
}

// Snooze hides a thread until the given time. Snoozing an already snoozed
// thread moves its wake-up time.
func (s *UniboxService) Snooze(ctx context.Context, threadID string, until time.Time, opts ...RequestOption) (*UniboxSnooze, *Response, error) {
	body := struct {
		ThreadID     string    `json:"thread_id"`
		SnoozedUntil time.Time `json:"snoozed_until"`
	}{ThreadID: threadID, SnoozedUntil: until}
	return send[UniboxSnooze](ctx, s.client.post, "unibox/snooze", body, opts)
}

// SnoozeMany hides several conversations until the given time and returns
// their snoozes.
func (s *UniboxService) SnoozeMany(ctx context.Context, threadIDs []string, until time.Time, opts ...RequestOption) ([]UniboxSnooze, *Response, error) {
	body := struct {
		ThreadIDs    []string  `json:"thread_ids"`
		SnoozedUntil time.Time `json:"snoozed_until"`
	}{ThreadIDs: threadIDs, SnoozedUntil: until}
	// One conversation answers with the bare snooze, several with a list.
	var out struct {
		Data []UniboxSnooze `json:"data"`
		UniboxSnooze
	}
	resp, err := s.client.post(ctx, "unibox/snooze", body, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	if out.Data == nil && out.ID != "" {
		return []UniboxSnooze{out.UniboxSnooze}, resp, nil
	}
	return out.Data, resp, nil
}

// Unsnooze returns a snoozed thread to the inbox immediately. It is
// idempotent: unsnoozing a thread that is not snoozed still succeeds.
func (s *UniboxService) Unsnooze(ctx context.Context, threadID string, opts ...RequestOption) (*Response, error) {
	q := url.Values{"thread_id": {threadID}}
	return s.client.delete(ctx, withQuery("unibox/snooze", q), opts...)
}

// --- scheduled sends ---

// Scheduled returns queued sends that have not left yet. Pass a threadID to
// narrow it to one conversation.
func (s *UniboxService) Scheduled(ctx context.Context, threadID string, opts ...RequestOption) ([]ScheduledSend, *Response, error) {
	q := make(url.Values)
	setNonEmpty(q, "thread_id", threadID)
	return fetchData[ScheduledSend](ctx, s.client, withQuery("unibox/scheduled", q), opts)
}

// CancelScheduled cancels a queued send. The cancellation is recorded
// immediately and the task short-circuits when its turn comes.
func (s *UniboxService) CancelScheduled(ctx context.Context, taskID string, opts ...RequestOption) (*Response, error) {
	return s.client.delete(ctx, "unibox/scheduled/"+url.PathEscape(taskID), opts...)
}
