package warmbly

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

// Server 3810a99: the rest of the routes and bodies this sync adds.
func TestBacklogSyncRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()
	rev := time.Date(2026, 12, 18, 9, 30, 12, 418000000, time.UTC)
	all := &IntegrationContactSelection{All: true, Filters: &ContactSearchParams{Query: "acme"}, Exclude: []string{"k9"}}

	runExactCases(t, &got, []exactCase{
		{"Assistant.Approve", func() error {
			_, e := c.Assistant.Approve(ctx, "s1", "call_1", ApprovalApprove, func(*AgentEvent) bool { return true })
			return e
		}, "POST", "/v1/ai/sessions/s1/approve", "", `{"decision":"approve","tool_call_id":"call_1"}`},
		{"Skills.Builtins", func() error { _, _, e := c.Skills.Builtins(ctx); return e }, "GET", "/v1/ai/skills", "include_builtins=true", ""},
		{"Social.Capacity", func() error { _, _, e := c.Social.Capacity(ctx, "a1", "c1"); return e },
			"GET", "/v1/social/accounts/a1/capacity", "campaign_id=c1", ""},
		{"Social.ResumeInvites", func() error { _, _, e := c.Social.ResumeInvites(ctx, "a1"); return e },
			"POST", "/v1/social/accounts/a1/resume-invites", "", ""},
		{"Emails.ReapproveMicrosoftGrant", func() error { _, _, e := c.Emails.ReapproveMicrosoftGrant(ctx, "g1"); return e },
			"POST", "/v1/emails/grants/microsoft/start", "", `{"grant_id":"g1"}`},
		{"Emails.StartOAuthWith", func() error {
			_, _, e := c.Emails.StartOAuthWith(ctx, &MailboxOAuthStartParams{Provider: ProviderGmail, LoginHint: "a@b.co", WarmupDays: 31})
			return e
		}, "POST", "/v1/emails/onboarding/oauth/start", "", `{"provider":"gmail","login_hint":"a@b.co","warmup_days":31}`},
		{"Contacts.SaveImportDraftIf", func() error {
			_, _, e := c.Contacts.SaveImportDraftIf(ctx, "i1", &ContactImportParams{Dedup: ImportDedupUpdate}, rev)
			return e
		}, "PATCH", "/v1/contacts/imports/i1", "", `{"mapping":null,"dedup":"update","has_header":false,"expected_updated_at":"2026-12-18T09:30:12.418Z"}`},
		{"Contacts.StartImportIf", func() error { _, _, e := c.Contacts.StartImportIf(ctx, "i1", nil, rev); return e },
			"POST", "/v1/contacts/imports/i1/start", "", `{"mapping":null,"has_header":false,"expected_updated_at":"2026-12-18T09:30:12.418Z"}`},
		{"Segments.SetMembersOf", func() error { _, _, e := c.Segments.SetMembersOf(ctx, "g1", all, SegmentMemberInclude); return e },
			"POST", "/v1/segments/g1/members", "", `{"all":true,"filters":{"query":"acme"},"exclude":["k9"],"mode":"include"}`},
		{"Automations.DryRun guarded", func() error {
			_, _, e := c.Automations.DryRun(ctx, "x1", &AutomationTestParams{ExpectedUpdatedAt: &rev})
			return e
		}, "POST", "/v1/automations/x1/test", "", `{"expected_updated_at":"2026-12-18T09:30:12.418Z"}`},
		{"Organizations.Update reply rules", func() error {
			_, _, e := c.Organization.Update(ctx, &OrganizationUpdateParams{InboxReplyRules: &InboxReplyRules{Interested: "Great!"}, Timezone: String("")})
			return e
		}, "PATCH", "/v1/organization/current", "", `{"timezone":"","inbox_reply_rules":{"interested":"Great!"}}`},
	})
}

func TestAutonomySync(t *testing.T) {
	ctx := context.Background()
	var got recordedRequest
	c := emailFixtureClient(t, 200, `{"data":{"revision":4,"mode":"custom","paused":false,"actions":["replies"],"agents":{"remie":[]},"monthly_micros":5000000}}`, &got)
	p, _, err := c.Assistant.SetAutonomy(ctx, "o1", AgentPolicy{Revision: 3, Mode: AgentModeCustom, Actions: []string{AgentActionReplies}, MonthlyMicros: 5000000})
	if err != nil || p.Revision != 4 || p.Mode != AgentModeCustom || p.Agents["remie"] == nil {
		t.Fatalf("SetAutonomy = %+v, %v", p, err)
	}
	checkRequest(t, got, "PUT", "/v1/ai/autonomy", "", `{"org_id":"o1","policy":{"revision":3,"mode":"custom","paused":false,"actions":["replies"],"agents":null,"monthly_micros":5000000}}`)

	c = emailFixtureClient(t, 200, `{"data":{"org_id":"o1","policy":{"revision":0,"mode":"legacy","paused":false,"actions":null,"agents":null,"monthly_micros":0},
		"identities":[{"id":"key:k1","name":"CI"}],"recent":[{"id":"p1","request_id":"r1","agent":"remie","tool":"launch_campaign","state":"completed","reserved_micros":12,"created_at":"2026-12-20T09:00:00Z"}],"reserved_micros":12}}`, &got)
	a, _, err := c.Assistant.Autonomy(ctx)
	if err != nil || a.OrgID != "o1" || a.Policy.Mode != AgentModeLegacy || a.Identities[0].Name != "CI" || a.Recent[0].ReservedMicros != 12 || a.ReservedMicros != 12 {
		t.Fatalf("Autonomy = %+v, %v", a, err)
	}
	checkRequest(t, got, "GET", "/v1/ai/autonomy", "", "")
}

func TestBacklogSyncDecode(t *testing.T) {
	ctx := context.Background()

	// graphkit.SocialCapacity, which answers in camelCase.
	c := emailFixtureClient(t, 200, `{"accountId":"a1","timezone":"UTC","asOf":"2026-12-27T09:00:00Z","status":"active",
		"actions":[{"type":"invite","dailyLimit":20,"used":3,"remaining":17,"weeklyLimit":100,"weeklyUsed":40}],
		"campaigns":[{"campaignId":"c1","name":"Q1","allocationMode":"smart","action":"invite","expectedToday":9,"previousExpectedToday":4,"nextAt":null}],
		"queue":[{"campaignId":"c1","name":"Q1","action":"message","followUp":true,"at":"2026-12-27T10:00:00Z"}]}`, nil)
	s, _, err := c.Social.Capacity(ctx, "a1", "")
	if err != nil || s.AccountID != "a1" || s.Actions[0].WeeklyUsed != 40 || s.Campaigns[0].PreviousExpectedToday != 4 || s.Campaigns[0].NextAt != nil || !s.Queue[0].FollowUp {
		t.Fatalf("Capacity = %+v, %v", s, err)
	}

	// A search-wide update may answer without rows.
	var got recordedRequest
	c = emailFixtureClient(t, 200, `[]`, &got)
	if _, _, err := c.Contacts.BulkUpdate(ctx, &ContactBulkUpdateParams{
		All: true, Filters: &ContactSearchParams{Query: "acme"}, AddCampaigns: []string{"c1"}, SkipActiveInOtherCampaigns: true,
	}); err != nil {
		t.Fatal(err)
	}
	checkRequest(t, got, "PATCH", "/v1/contacts", "", `{"all":true,"filters":{"query":"acme"},"add_campaigns":["c1"],"skip_active_in_other_campaigns":true}`)

	// An API key gets no builtins key at all.
	c = emailFixtureClient(t, 200, `{"data":[]}`, nil)
	if b, _, err := c.Skills.Builtins(ctx); err != nil || len(b) != 0 {
		t.Errorf("Builtins = %+v, %v", b, err)
	}

	var ev AgentEvent
	if err := json.Unmarshal([]byte(`{"type":"approval_required","tool_call_id":"call_1","arguments":"{}","arguments_truncated":true,"always_allow_offered":true,
		"preview":{"from":"a@acme.com","to":["b@b.co"],"subject":"Hi","body":"Hello","quoted":"> Hey"},"balance_usd":4.5}`), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Preview == nil || ev.Preview.Quoted != "> Hey" || !ev.ArgumentsTruncated || !ev.AlwaysAllowOffered || *ev.BalanceUSD != 4.5 {
		t.Errorf("event = %+v", ev)
	}

	var counts CampaignLeadCounts
	if err := json.Unmarshal([]byte(`{"total":9,"paused":2,"skipped":1,"providers":{"gmail":4,"outlook":3,"other":1,"undetected":1}}`), &counts); err != nil {
		t.Fatal(err)
	}
	if counts.Paused != 2 || counts.Skipped != 1 || counts.Providers.Google != 4 || counts.Providers.Microsoft != 3 {
		t.Errorf("counts = %+v", counts)
	}

	var settings OutreachSettings
	if err := json.Unmarshal([]byte(`{"inbox_tagging":{"hold_on_not_now":true,"not_now_hold_days":30,"questions":[{"id":"q1","type":"yes_no","question":"Later?","label":"Later","action":{"type":"hold","hold_days":10}}]},
		"external_warmup":{"hide_warmbly_marked":true,"tags":["abc"]}}`), &settings); err != nil {
		t.Fatal(err)
	}
	if !settings.InboxTagging.HoldOnNotNow || settings.InboxTagging.Questions[0].Action.HoldDays != 10 || settings.ExternalWarmup.Tags[0] != "abc" {
		t.Errorf("settings = %+v", settings)
	}

	// SetCampaignSegments' answer.
	var linked CampaignSegmentsResult
	if err := json.Unmarshal([]byte(`{"data":[],"added":1,"withdrawn":4,"contacted":2}`), &linked); err != nil || linked.Withdrawn != 4 || linked.Contacted != 2 {
		t.Errorf("linked = %+v, %v", linked, err)
	}
	var twoFA TwoFAStatus
	if err := json.Unmarshal([]byte(`{"enabled":true,"confirmed_at":"2026-12-01T00:00:00Z","recovery_codes_remaining":7,"recovery_codes_total":10}`), &twoFA); err != nil || twoFA.RecoveryCodesRemaining != 7 || twoFA.ConfirmedAt == nil {
		t.Errorf("two-factor = %+v, %v", twoFA, err)
	}

	var life SendLifecycleState
	if err := json.Unmarshal([]byte(`{"state":"active","advisor_cap":0,"advisor_reason":"Spam placement"}`), &life); err != nil || life.AdvisorCap == nil || *life.AdvisorCap != 0 {
		t.Errorf("lifecycle = %+v, %v", life, err)
	}
}
