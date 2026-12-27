package warmbly

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

// Server 3810a99: sender allocation, provider rules, guarded lead holds and
// external replies (internal/api/handler/sender_capacity.go, campaign_bulk.go,
// campaign_lead_hold.go, campaign_external_reply.go).
func TestCampaignAllocationSyncRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()
	since := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	hold := LeadHold{Since: since, Reason: "Away", Source: LeadHoldManual}
	noFiles := []string{}
	noRules := ESPRules{}

	runExactCases(t, &got, []exactCase{
		{"SenderCapacity all", func() error { _, _, e := c.Campaigns.SenderCapacity(ctx, nil); return e },
			"GET", "/v1/campaigns/sender-capacity", "", ""},
		{"SenderCapacity preview", func() error {
			_, _, e := c.Campaigns.SenderCapacity(ctx, &SenderCapacityParams{AccountID: "m1", CampaignID: "c1", SenderAllocation: SenderAllocation{
				Priority: String(CampaignPriorityHigh), AllocationMode: String(AllocationModeWeighted), AllocationWeight: Int(0), ReservedSlots: Int(5),
			}})
			return e
		}, "GET", "/v1/campaigns/sender-capacity", "account_id=m1&allocation_mode=weighted&allocation_weight=0&campaign_id=c1&priority=high&reserved_slots=5", ""},
		{"Create", func() error {
			_, _, e := c.Campaigns.Create(ctx, &CampaignCreateParams{
				Name:             "Q1",
				SenderAllocation: SenderAllocation{Priority: String(CampaignPriorityLow)},
				ExcludeContacted: Bool(true),
				MaxPerCompany:    Int(1),
				ESPRules:         &ESPRules{ESPFamilyMicrosoft: {Action: ESPRuleOnly, Senders: []string{ESPFamilyMicrosoft}, DailyLimit: 50}},
				Steps:            []StepInput{{Subject: "Hi", Variants: []ABVariantCreateParams{{Name: "B", Weight: Int(50)}}}},
			})
			return e
		}, "POST", "/v1/campaigns", "", `{"name":"Q1","priority":"low","exclude_contacted":true,"max_per_company":1,` +
			`"esp_rules":{"microsoft":{"action":"only","senders":["microsoft"],"daily_limit":50}},` +
			`"steps":[{"subject":"Hi","variants":[{"name":"B","weight":50}]}]}`},
		{"Update clears the rules", func() error {
			_, _, e := c.Campaigns.Update(ctx, "c1", &CampaignUpdateParams{ESPRules: &noRules, SenderAllocation: SenderAllocation{ReservedSlots: Int(0)}, ClearEndDate: true})
			return e
		}, "PATCH", "/v1/campaigns/c1", "", `{"reserved_slots":0,"esp_rules":{},"end_date":null}`},
		{"LinkInitialSegments", func() error { _, _, e := c.Campaigns.LinkInitialSegments(ctx, "c1", []string{"s1"}); return e },
			"PUT", "/v1/campaigns/c1/segments", "", `{"initial_segment_ids":["s1"]}`},
		{"SendTestEmail with no files expected", func() error {
			_, _, e := c.Campaigns.SendTestEmail(ctx, "c1", &TestEmailParams{AccountID: "m1", Recipient: "a@b.co", ExpectedAttachmentIDs: &noFiles})
			return e
		}, "POST", "/v1/campaigns/c1/test-email", "", `{"account_id":"m1","recipient":"a@b.co","expected_attachment_ids":[]}`},
		{"EffectiveLeadHold", func() error { _, _, e := c.Campaigns.EffectiveLeadHold(ctx, "c1", "k1"); return e },
			"GET", "/v1/campaigns/c1/leads/k1/hold", "effective=true", ""},
		{"PauseLead only if unheld", func() error {
			_, _, e := c.Campaigns.PauseLead(ctx, "c1", "k1", &CampaignLeadPauseParams{OnlyIfUnheld: true})
			return e
		}, "POST", "/v1/campaigns/c1/leads/k1/pause", "", `{"until":null,"only_if_unheld":true}`},
		{"ResumeLeadIfHeld", func() error { _, _, e := c.Campaigns.ResumeLeadIfHeld(ctx, "c1", "k1", hold); return e },
			"POST", "/v1/campaigns/c1/leads/k1/resume", "", `{"expected_hold":{"since":"2026-12-20T09:00:00Z","reason":"Away","source":"manual"}}`},
		{"BulkLeadHolds", func() error { _, _, e := c.Campaigns.BulkLeadHolds(ctx, "c1", []string{"k1", "k2"}); return e },
			"POST", "/v1/campaigns/c1/leads/bulk/holds", "", `{"contact_ids":["k1","k2"]}`},
		{"BulkPauseLeads expecting", func() error {
			_, _, e := c.Campaigns.BulkPauseLeads(ctx, "c1", &CampaignLeadBulkHoldParams{ExpectedHolds: []ExpectedLeadHold{{ContactID: "k1"}}})
			return e
		}, "POST", "/v1/campaigns/c1/leads/bulk/pause", "", `{"expected_holds":[{"contact_id":"k1","hold":null}]}`},
		{"BulkResumeLeadsWith", func() error {
			_, _, e := c.Campaigns.BulkResumeLeadsWith(ctx, "c1", &CampaignLeadBulkHoldParams{Reason: "ignored", ExpectedHolds: []ExpectedLeadHold{{ContactID: "k1", Hold: &hold}}})
			return e
		}, "POST", "/v1/campaigns/c1/leads/bulk/resume", "", `{"expected_holds":[{"contact_id":"k1","hold":{"since":"2026-12-20T09:00:00Z","reason":"Away","source":"manual"}}]}`},
		{"RecordExternalReply", func() error {
			_, _, e := c.Campaigns.RecordExternalReply(ctx, "c1", "k1", &ExternalReplyParams{Source: ExternalReplySMS, Note: "Call Friday", StopScope: ExternalReplyStopNone})
			return e
		}, "POST", "/v1/campaigns/c1/leads/k1/external-reply", "", `{"source":"sms","note":"Call Friday","stop_scope":"none"}`},
		{"BulkRecordExternalReplies", func() error {
			_, _, e := c.Campaigns.BulkRecordExternalReplies(ctx, "c1", []string{"k1"}, &ExternalReplyParams{Source: ExternalReplyPhone})
			return e
		}, "POST", "/v1/campaigns/c1/leads/bulk/external-reply", "", `{"source":"phone","contact_ids":["k1"]}`},
		{"UndoExternalReply", func() error { _, _, e := c.Campaigns.UndoExternalReply(ctx, "c1", "k1", "r1"); return e },
			"DELETE", "/v1/campaigns/c1/leads/k1/external-reply/r1", "", ""},
	})
}

func TestCampaignAllocationSyncDecode(t *testing.T) {
	ctx := context.Background()

	// models.SenderCapacity as SenderCapacity writes it (bare).
	c := emailFixtureClient(t, 200, `{"senders":[{"account_id":"m1","email":"a@acme.com","daily_cap":50,"sent_today":10,"remaining":40,"warmup_sent":7,"reason":"",
		"campaigns":[{"campaign_id":"c1","name":"Q1","priority":"high","allocation_mode":"smart","allocation_weight":0,"reserved_slots":0,"sent_today":4,"expected_today":20,"previous_expected_today":12,"remaining":16,"follow_ups":3,"reason":"","next_at":"2026-12-27T10:00:00Z"}],
		"queue":[{"campaign_id":"c1","name":"Q1","action":"follow_up","at":"2026-12-27T10:00:00Z"}]}]}`, nil)
	capacity, _, err := c.Campaigns.SenderCapacity(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s := capacity.Senders[0]; s.DailyCap != 50 || s.WarmupSent != 7 || s.Campaigns[0].PreviousExpectedToday != 12 || s.Campaigns[0].NextAt == nil || s.Queue[0].Action != "follow_up" {
		t.Errorf("SenderCapacity = %+v", s)
	}

	// bulkLeadHoldReadResponse: not a lead, free, held.
	c = emailFixtureClient(t, 200, `{"campaign_id":"c1","results":[{"contact_id":"k1","lead":false},{"contact_id":"k2","lead":true},
		{"contact_id":"k3","lead":true,"hold":{"since":"2026-12-20T09:14:00.123456Z","source":"send_recovery"}}]}`, nil)
	holds, _, err := c.Campaigns.BulkLeadHolds(ctx, "c1", []string{"k1", "k2", "k3"})
	if err != nil {
		t.Fatal(err)
	}
	if r := holds.Results; r[0].Lead || !r[1].Lead || r[1].Hold != nil || r[2].Hold.Source != LeadHoldSendRecovery {
		t.Errorf("BulkLeadHolds = %+v", r)
	}
	// The start has to survive the round trip exactly, or the guard never matches.
	if b, _ := json.Marshal(ExpectedLeadHold{ContactID: "k3", Hold: holds.Results[2].Hold}); string(b) != `{"contact_id":"k3","hold":{"since":"2026-12-20T09:14:00.123456Z","source":"send_recovery"}}` {
		t.Errorf("expected hold = %s", b)
	}

	c = emailFixtureClient(t, 200, `{"changed":2}`, nil)
	if n, _, err := c.Campaigns.BulkRecordExternalReplies(ctx, "c1", []string{"k1", "k2"}, &ExternalReplyParams{Source: ExternalReplyEmail}); err != nil || n != 2 {
		t.Errorf("BulkRecordExternalReplies = %d, %v", n, err)
	}

	c = emailFixtureClient(t, 409, `{"error":"Conflict","message":"held","code":"lead_already_held","request_id":"r"}`, nil)
	_, _, err = c.Campaigns.PauseLead(ctx, "c1", "k1", &CampaignLeadPauseParams{OnlyIfUnheld: true})
	if e, ok := err.(*Error); !ok || !e.HasCode(ErrCodeLeadAlreadyHeld) { //nolint:errorlint // the client returns *Error unwrapped
		t.Errorf("PauseLead err = %v", err)
	}
}

func TestCampaignRulesDecode(t *testing.T) {
	var cam Campaign
	// Campaign fields of models.Campaign, with an action this release does not know.
	if err := json.Unmarshal([]byte(`{"id":"c1","priority":"normal","allocation_mode":"reserved","allocation_weight":0,"reserved_slots":4,"exclude_contacted":true,"max_per_company":1,
		"esp_rules":{"yahoo":{"action":"skip"},"other":{"action":"later","mailboxes":["m1"]}}}`), &cam); err != nil {
		t.Fatal(err)
	}
	if cam.ReservedSlots != 4 || !cam.ExcludeContacted || cam.MaxPerCompany != 1 || cam.ESPRules["yahoo"].Action != ESPRuleSkip || cam.ESPRules["other"].Action != "later" {
		t.Errorf("campaign = %+v", cam)
	}

	var an ABAnalysis
	if err := json.Unmarshal([]byte(`{"campaign_id":"c1","variants":[],"steps":[{"step_id":"s1","arms":[{"variant_id":null,"name":"Original","is_control":true,"delivered":120,"reply_rate":4.5}],
		"winner":{"variant_id":null,"is_control":true,"name":"Original"},"confidence":"high","p_value":0.03}]}`), &an); err != nil {
		t.Fatal(err)
	}
	if s := an.Steps[0]; s.Arms[0].VariantID != nil || s.Arms[0].Delivered != 120 || s.Winner == nil || s.PValue == nil {
		t.Errorf("analysis = %+v", an.Steps)
	}

	var lead ContactCampaignProgress
	if err := json.Unmarshal([]byte(`{"status":"skipped","sender":"a@acme.com","hold":{"since":"2026-12-20T09:00:00Z","source":"manual"},
		"cc":[{"contact_id":"k2","email":"b@b.co","status":"active"}],
		"external_reply":{"id":"r1","source":"sms","stop_scope":"campaign","recorded_by":"Ann","recorded_at":"2026-12-20T09:00:00Z"}}`), &lead); err != nil {
		t.Fatal(err)
	}
	if lead.Status != LeadStatusSkipped || lead.Sender == "" || lead.Hold == nil || len(lead.CC) != 1 || lead.ExternalReply.ID != "r1" {
		t.Errorf("lead = %+v", lead)
	}
}
