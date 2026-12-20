package warmbly

import (
	"context"
	"testing"
	"time"
)

// Server 26f5d74: bulk campaign lifecycle, bulk lead holds and linked step
// appends (internal/api/handler/campaign_bulk.go, sequence.go).
func TestCampaignBulkSyncRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()
	until := time.Date(2026, 9, 21, 17, 0, 0, 0, time.UTC)
	subject := "Following up"

	runExactCases(t, &got, []exactCase{
		{"BulkStart", func() error {
			_, _, e := c.Campaigns.BulkStart(ctx, &CampaignBulkParams{CampaignIDs: []string{"c1", "c2"}, AcknowledgeListRisk: true})
			return e
		}, "POST", "/v1/campaigns/bulk/start", "", `{"campaign_ids":["c1","c2"],"acknowledge_list_risk":true}`},
		{"BulkStop", func() error {
			_, _, e := c.Campaigns.BulkStop(ctx, &CampaignBulkParams{CampaignIDs: []string{"c1"}})
			return e
		},
			"POST", "/v1/campaigns/bulk/stop", "", `{"campaign_ids":["c1"]}`},
		{"BulkDelete", func() error {
			_, _, e := c.Campaigns.BulkDelete(ctx, &CampaignBulkParams{CampaignIDs: []string{"c1"}})
			return e
		},
			"POST", "/v1/campaigns/bulk/delete", "", `{"campaign_ids":["c1"]}`},
		{"BulkPauseLeads", func() error {
			_, _, e := c.Campaigns.BulkPauseLeads(ctx, "c1", &CampaignLeadBulkHoldParams{ContactIDs: []string{"k1"}, Until: &until, Reason: "Conference week"})
			return e
		}, "POST", "/v1/campaigns/c1/leads/bulk/pause", "", `{"contact_ids":["k1"],"until":"2026-09-21T17:00:00Z","reason":"Conference week"}`},
		{"BulkResumeLeads", func() error { _, _, e := c.Campaigns.BulkResumeLeads(ctx, "c1", []string{"k1", "k2"}); return e },
			"POST", "/v1/campaigns/c1/leads/bulk/resume", "", `{"contact_ids":["k1","k2"]}`},
		{"AppendStep blank", func() error { _, _, e := c.Campaigns.AppendStep(ctx, "c1", nil); return e },
			"POST", "/v1/campaigns/c1/steps/append", "", ""},
		{"AppendStep body", func() error {
			_, _, e := c.Campaigns.AppendStep(ctx, "c1", &StepUpdateParams{Subject: &subject})
			return e
		}, "POST", "/v1/campaigns/c1/steps/append", "", `{"subject":"Following up"}`},
	})
}

func TestCampaignBulkSyncDecode(t *testing.T) {
	// handler.runBulkMailboxes result as BulkStartCampaigns writes it (bare).
	const resp = `{"succeeded":1,"failed":1,"results":[{"id":"c1","ok":true},{"id":"c2","ok":false,"code":"empty_step_body","message":"Step 1 has no body."}]}`
	var got recordedRequest
	c := emailFixtureClient(t, 200, resp, &got)
	r, _, err := c.Campaigns.BulkStart(context.Background(), &CampaignBulkParams{CampaignIDs: []string{"c1", "c2"}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Succeeded != 1 || r.Failed != 1 || len(r.Results) != 2 || !r.Results[0].OK || r.Results[1].Code != "empty_step_body" {
		t.Fatalf("BulkStart = %+v", r)
	}
}
