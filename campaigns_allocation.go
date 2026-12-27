package warmbly

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Campaign priorities ([Campaign.Priority]).
const (
	CampaignPriorityHigh   = "high"
	CampaignPriorityNormal = "normal"
	CampaignPriorityLow    = "low"
)

// How campaigns share one sender's day ([Campaign.AllocationMode]).
const (
	// AllocationModeSmart is the default: due follow-ups first, then new leads
	// by priority.
	AllocationModeSmart = "smart"
	// AllocationModeWeighted shares by [Campaign.AllocationWeight].
	AllocationModeWeighted = "weighted"
	// AllocationModeReserved keeps [Campaign.ReservedSlots] per sender.
	AllocationModeReserved = "reserved"
)

// SenderAllocation is how a campaign competes for the mailboxes and social
// accounts it shares with others. Nil fields are left as they are, or at the
// server default on create.
type SenderAllocation struct {
	// Priority is one of the CampaignPriority* constants.
	Priority *string `json:"priority,omitempty"`
	// AllocationMode is one of the AllocationMode* constants.
	AllocationMode *string `json:"allocation_mode,omitempty"`
	// AllocationWeight is 1 to 100, or 0 to derive it from Priority.
	AllocationWeight *int `json:"allocation_weight,omitempty"`
	// ReservedSlots is 0 to 1000 per sender.
	ReservedSlots *int `json:"reserved_slots,omitempty"`
}

// ESPRuleAction is what a campaign does with leads on one recipient provider.
type ESPRuleAction string

// Provider rule actions ([ESPRule.Action]).
const (
	// ESPRuleDefault follows [Campaign.ESPMatchMode].
	ESPRuleDefault ESPRuleAction = "default"
	// ESPRuleAny lets every mailbox write to the lead.
	ESPRuleAny ESPRuleAction = "any"
	// ESPRulePrefer uses the selected senders first.
	ESPRulePrefer ESPRuleAction = "prefer"
	// ESPRuleOnly waits for one of the selected senders.
	ESPRuleOnly ESPRuleAction = "only"
	// ESPRuleNever keeps the selected senders away from the lead.
	ESPRuleNever ESPRuleAction = "never"
	// ESPRuleSkip leaves the lead out; it reports [LeadStatusSkipped].
	ESPRuleSkip ESPRuleAction = "skip"
)

// Provider groups an [ESPRules] key may name beside a mail host.
const (
	ESPFamilyGoogle    = "google"
	ESPFamilyMicrosoft = "microsoft"
	ESPFamilyOther     = "other"
)

// ESPRule is one recipient provider's rule.
type ESPRule struct {
	Action ESPRuleAction `json:"action"`
	// Senders are the sending providers [ESPRulePrefer], [ESPRuleOnly] and
	// [ESPRuleNever] apply to, in the vocabulary of the [ESPRules] keys.
	Senders []string `json:"senders,omitempty"`
	// Mailboxes are single mailbox ids added to Senders, at most 500.
	Mailboxes []string `json:"mailboxes,omitempty"`
	// DailyLimit caps the campaign's emails a day to the provider, 0 to 5000;
	// 0 is no cap. The day starts at midnight UTC.
	DailyLimit int `json:"daily_limit,omitempty"`
}

// ESPRules maps a recipient provider to its rule. A key is an ESPFamily*
// constant or a mail host such as "gmail", "google_workspace" or "yahoo"; a
// host's own rule replaces its group's. Leads with neither follow
// [Campaign.ESPMatchMode].
type ESPRules map[string]ESPRule

// ABStepAnalysis is the result of a split scoped to one step.
type ABStepAnalysis struct {
	StepID string           `json:"step_id"`
	Arms   []ABStepArmStats `json:"arms"`
	Winner *ABStepArmWinner `json:"winner,omitempty"`
	// Confidence is a qualitative reading, for example "high" or "low".
	Confidence string     `json:"confidence"`
	PValue     *float64   `json:"p_value,omitempty"`
	PromotedAt *time.Time `json:"promoted_at,omitempty"`
}

// ABStepArmStats is one arm of a step's split. VariantID is nil for the step's
// own copy.
type ABStepArmStats struct {
	VariantID  *string `json:"variant_id"`
	Name       string  `json:"name"`
	IsControl  bool    `json:"is_control"`
	IsActive   bool    `json:"is_active"`
	Sent       int     `json:"sent"`
	Bounced    int     `json:"bounced"`
	Delivered  int     `json:"delivered"`
	Opened     int     `json:"opened"`
	Clicked    int     `json:"clicked"`
	Replied    int     `json:"replied"`
	OpenRate   float64 `json:"open_rate"`
	ClickRate  float64 `json:"click_rate"`
	ReplyRate  float64 `json:"reply_rate"`
	BounceRate float64 `json:"bounce_rate"`
}

// ABStepArmWinner names the winning arm. VariantID is nil when the step's own
// copy won.
type ABStepArmWinner struct {
	VariantID *string `json:"variant_id"`
	IsControl bool    `json:"is_control"`
	Name      string  `json:"name"`
}

// HTMLFinding is one problem a mail client would have with a body.
type HTMLFinding struct {
	Code string `json:"code"`
	// Severity is "error", "warning" or "info".
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// SenderCapacityParams picks the mailboxes [CampaignService.SenderCapacity]
// forecasts and, with a campaign, a change to try out.
type SenderCapacityParams struct {
	// AccountID is one mailbox and CampaignID a campaign's pool; both together
	// are one mailbox of that pool.
	AccountID  string
	CampaignID string
	// SenderAllocation previews the campaign with these settings, saving
	// nothing. Save them with [CampaignService.Update].
	SenderAllocation
}

func (p *SenderCapacityParams) values() url.Values {
	q := make(url.Values)
	if p == nil {
		return q
	}
	setNonEmpty(q, "account_id", p.AccountID)
	setNonEmpty(q, "campaign_id", p.CampaignID)
	if p.Priority != nil {
		q.Set("priority", *p.Priority)
	}
	if p.AllocationMode != nil {
		q.Set("allocation_mode", *p.AllocationMode)
	}
	if p.AllocationWeight != nil {
		q.Set("allocation_weight", strconv.Itoa(*p.AllocationWeight))
	}
	if p.ReservedSlots != nil {
		q.Set("reserved_slots", strconv.Itoa(*p.ReservedSlots))
	}
	return q
}

// SenderCapacity is how mailboxes split today between their campaigns.
type SenderCapacity struct {
	Senders []SenderDay `json:"senders"`
}

// SenderDay is one mailbox's day.
type SenderDay struct {
	AccountID string `json:"account_id"`
	Email     string `json:"email"`
	// DailyCap is the mailbox's own cold cap. SentToday includes sends still in
	// flight and placement sends charged to the cap; WarmupSent does not count.
	DailyCap   int `json:"daily_cap"`
	SentToday  int `json:"sent_today"`
	Remaining  int `json:"remaining"`
	WarmupSent int `json:"warmup_sent"`
	// Reason says in words why nothing more goes out; empty otherwise.
	Reason    string           `json:"reason"`
	Campaigns []SenderCampaign `json:"campaigns"`
	// Queue is the next estimated sends, at most ten.
	Queue []SenderAction `json:"queue"`
}

// SenderCampaign is one campaign's share of a mailbox's day.
type SenderCampaign struct {
	CampaignID       string `json:"campaign_id"`
	Name             string `json:"name"`
	Priority         string `json:"priority"`
	AllocationMode   string `json:"allocation_mode"`
	AllocationWeight int    `json:"allocation_weight"`
	ReservedSlots    int    `json:"reserved_slots"`
	SentToday        int    `json:"sent_today"`
	// ExpectedToday is the day's total with the previewed change and
	// PreviousExpectedToday the total without it.
	ExpectedToday         int        `json:"expected_today"`
	PreviousExpectedToday int        `json:"previous_expected_today"`
	Remaining             int        `json:"remaining"`
	FollowUps             int        `json:"follow_ups"`
	Reason                string     `json:"reason"`
	NextAt                *time.Time `json:"next_at,omitempty"`
}

// SenderAction is one estimated send in a mailbox's queue.
type SenderAction struct {
	CampaignID string `json:"campaign_id"`
	Name       string `json:"name"`
	// Action is "follow_up" or "new_lead".
	Action string    `json:"action"`
	At     time.Time `json:"at"`
}

// SenderCapacity forecasts how shared mailboxes split today between campaigns.
// With a campaign the forecast assumes it is running, so it previews a launch
// or a new allocation. Mailboxes and campaigns outside the caller's grants are
// left out. Needs the read_campaigns scope.
func (s *CampaignService) SenderCapacity(ctx context.Context, params *SenderCapacityParams, opts ...RequestOption) (*SenderCapacity, *Response, error) {
	return fetch[SenderCapacity](ctx, s.client, withQuery("campaigns/sender-capacity", params.values()), opts)
}

// EffectiveLeadHold reads the hold the scheduler enforces for one lead: an
// unconfirmed send ([LeadHoldSendRecovery]) first, then review, then the
// ordinary hold [CampaignService.LeadHold] reads. Needs the read_campaigns
// scope.
func (s *CampaignService) EffectiveLeadHold(ctx context.Context, id, contactID string, opts ...RequestOption) (*CampaignLeadHold, *Response, error) {
	return fetch[CampaignLeadHold](ctx, s.client, leadPath(id, contactID, "/hold?effective=true"), opts)
}

// ResumeLeadIfHeld lifts a lead's hold only while it is exactly the expected
// one, as a read returned it. A hold that has already lapsed is a success that
// changes nothing. A different live hold answers 409 [ErrCodeLeadHoldChanged],
// and a review or an unconfirmed send 409 [ErrCodeLeadHoldNotResumable]. An
// older server ignores the check. Needs the write_campaigns scope.
func (s *CampaignService) ResumeLeadIfHeld(ctx context.Context, id, contactID string, expected LeadHold, opts ...RequestOption) (*CampaignLeadHold, *Response, error) {
	body := struct {
		ExpectedHold LeadHold `json:"expected_hold"`
	}{ExpectedHold: expected}
	return send[CampaignLeadHold](ctx, s.client.post, leadPath(id, contactID, "/resume"), body, opts)
}

// ExpectedLeadHold is one lead's reviewed effective hold, for
// [CampaignLeadBulkHoldParams.ExpectedHolds].
type ExpectedLeadHold struct {
	ContactID string `json:"contact_id"`
	// Hold is nil for a lead that was free, which is sent as an explicit null.
	Hold *LeadHold `json:"hold"`
}

// CampaignLeadHolds is the answer of [CampaignService.BulkLeadHolds].
type CampaignLeadHolds struct {
	CampaignID string               `json:"campaign_id"`
	Results    []CampaignLeadHoldAt `json:"results"`
}

// CampaignLeadHoldAt is one contact's effective hold.
type CampaignLeadHoldAt struct {
	ContactID string `json:"contact_id"`
	// Lead is false for a contact that is not a lead of the campaign.
	Lead bool `json:"lead"`
	// Hold is nil when the lead is free.
	Hold *LeadHold `json:"hold,omitempty"`
}

// BulkLeadHolds reads the effective hold of up to 500 leads of one campaign,
// writing nothing. Turn the results into
// [CampaignLeadBulkHoldParams.ExpectedHolds] to change exactly what was read.
// Needs the read_campaigns scope.
func (s *CampaignService) BulkLeadHolds(ctx context.Context, id string, contactIDs []string, opts ...RequestOption) (*CampaignLeadHolds, *Response, error) {
	body := struct {
		ContactIDs []string `json:"contact_ids"`
	}{ContactIDs: contactIDs}
	return send[CampaignLeadHolds](ctx, s.client.post, "campaigns/"+url.PathEscape(id)+"/leads/bulk/holds", body, opts)
}

// Where a lead answered, in [ExternalReplyParams.Source].
const (
	ExternalReplyEmail    = "email"
	ExternalReplyPhone    = "phone"
	ExternalReplySMS      = "sms"
	ExternalReplyLinkedIn = "linkedin"
	ExternalReplyWhatsApp = "whatsapp"
	ExternalReplyInPerson = "in_person"
	ExternalReplyOther    = "other"
)

// What recording an external reply pauses, in [ExternalReplyParams.StopScope].
const (
	// ExternalReplyStopCampaign pauses the lead in this campaign (the default).
	ExternalReplyStopCampaign = "campaign"
	// ExternalReplyStopAllActive also pauses the contact in every other active
	// campaign. A restricted member cannot use it.
	ExternalReplyStopAllActive = "all_active"
	// ExternalReplyStopNone leaves scheduling alone.
	ExternalReplyStopNone = "none"
)

// ExternalReply is a reply a member recorded by hand because it arrived
// outside the campaign's mailboxes.
type ExternalReply struct {
	// ID is what [CampaignService.UndoExternalReply] takes.
	ID string `json:"id"`
	// Source is one of the ExternalReply* source constants.
	Source string `json:"source"`
	Note   string `json:"note,omitempty"`
	// StopScope is one of the ExternalReplyStop* constants.
	StopScope string `json:"stop_scope"`
	// RecordedBy is the member who recorded it.
	RecordedBy string    `json:"recorded_by"`
	RecordedAt time.Time `json:"recorded_at"`
}

// ExternalReplyParams records a reply that arrived elsewhere.
type ExternalReplyParams struct {
	// Source is required: one of the ExternalReply* source constants.
	Source string `json:"source"`
	// Note shows on the contact's timeline, at most 500 characters.
	Note string `json:"note,omitempty"`
	// StopScope is one of the ExternalReplyStop* constants; empty is
	// [ExternalReplyStopCampaign].
	StopScope string `json:"stop_scope,omitempty"`
}

// RecordExternalReply credits a lead's campaign with a reply that arrived
// outside its mailboxes, and pauses the lead by default. It returns how many
// records changed: 0 when the lead already has one. The recorded reply shows
// as [ContactCampaignState.ExternalReply]. Needs the write_campaigns scope.
func (s *CampaignService) RecordExternalReply(ctx context.Context, id, contactID string, params *ExternalReplyParams, opts ...RequestOption) (int, *Response, error) {
	if params == nil {
		params = &ExternalReplyParams{}
	}
	return s.changeExternalReplies(ctx, http.MethodPost, leadPath(id, contactID, "/external-reply"), params, opts)
}

// BulkRecordExternalReplies is [CampaignService.RecordExternalReply] for up to
// 500 leads, skipping those already marked. One contact that is not a lead of
// the campaign fails the whole call. Needs the write_campaigns and
// bulk_campaigns scopes.
func (s *CampaignService) BulkRecordExternalReplies(ctx context.Context, id string, contactIDs []string, params *ExternalReplyParams, opts ...RequestOption) (int, *Response, error) {
	body := struct {
		ExternalReplyParams
		ContactIDs []string `json:"contact_ids"`
	}{ContactIDs: contactIDs}
	if params != nil {
		body.ExternalReplyParams = *params
	}
	return s.changeExternalReplies(ctx, http.MethodPost, "campaigns/"+url.PathEscape(id)+"/leads/bulk/external-reply", body, opts)
}

// UndoExternalReply removes a recorded reply ([ExternalReply.ID]) and releases
// only the pauses it still owns. It returns how many records changed, so a
// repeat returns 0. Needs the write_campaigns scope.
func (s *CampaignService) UndoExternalReply(ctx context.Context, id, contactID, replyID string, opts ...RequestOption) (int, *Response, error) {
	return s.changeExternalReplies(ctx, http.MethodDelete, leadPath(id, contactID, "/external-reply/"+url.PathEscape(replyID)), nil, opts)
}

func (s *CampaignService) changeExternalReplies(ctx context.Context, method, path string, body any, opts []RequestOption) (int, *Response, error) {
	var out struct {
		Changed int `json:"changed"`
	}
	resp, err := s.client.call(ctx, method, path, body, &out, opts)
	if err != nil {
		return 0, resp, err
	}
	return out.Changed, resp, nil
}
