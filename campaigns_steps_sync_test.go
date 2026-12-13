package warmbly

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func TestCampaignReorderStepsRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()

	runExactCases(t, &got, []exactCase{
		{"ReorderSteps", func() error {
			_, _, e := c.Campaigns.ReorderSteps(ctx, "cmp_1", []string{"st_2", "st_1", "st_3"})
			return e
		}, "PATCH", "/v1/campaigns/cmp_1/steps/reorder", "", `{"step_ids":["st_2","st_1","st_3"]}`},
		{"ReorderSteps nil", func() error { _, _, e := c.Campaigns.ReorderSteps(ctx, "cmp_1", nil); return e },
			"PATCH", "/v1/campaigns/cmp_1/steps/reorder", "", `{"step_ids":[]}`},
		{"Create stop_on_company_reply", func() error {
			_, _, e := c.Campaigns.Create(ctx, &CampaignCreateParams{Name: "Q1", StopOnCompanyReply: Bool(true)})
			return e
		}, "POST", "/v1/campaigns", "", `{"name":"Q1","stop_on_company_reply":true}`},
		{"Update stop_on_company_reply", func() error {
			_, _, e := c.Campaigns.Update(ctx, "cmp_1", &CampaignUpdateParams{StopOnCompanyReply: Bool(false)})
			return e
		}, "PATCH", "/v1/campaigns/cmp_1", "", `{"stop_on_company_reply":false}`},
	})
}

func TestCampaignReorderStepsDecode(t *testing.T) {
	c := emailFixtureClient(t, http.StatusOK, `{"id": "st_2", "campaign_id": "cmp_1", "position": 1, "subject": "Hi", "body": "<p>Hi</p>", "wait_after": 0}`, nil)
	step, _, err := c.Campaigns.ReorderSteps(context.Background(), "cmp_1", []string{"st_2", "st_1"})
	if err != nil || step.ID != "st_2" {
		t.Errorf("step = %+v, %v", step, err)
	}

	for _, tc := range []struct {
		status int
		code   string
	}{
		{http.StatusBadRequest, ErrCodeInvalidStepOrder},
		{http.StatusBadRequest, ErrCodeStepOrderNoSubject},
		{http.StatusConflict, ErrCodeStepOrderBranched},
		{http.StatusConflict, ErrCodeStepOrderStarted},
		{http.StatusConflict, ErrCodeStepOrderCampaignActive},
	} {
		c := emailFixtureClient(t, tc.status, `{"error": "x", "message": "refused", "code": "`+tc.code+`"}`, nil)
		_, _, err := c.Campaigns.ReorderSteps(context.Background(), "cmp_1", []string{"st_1"})
		var apiErr *Error
		if !errors.As(err, &apiErr) || !apiErr.HasCode(tc.code) || apiErr.StatusCode != tc.status {
			t.Errorf("%s: err = %v", tc.code, err)
		}
	}
}

func TestCampaignStepOrderLockedDecode(t *testing.T) {
	var cmp Campaign
	if err := json.Unmarshal([]byte(`{"id": "cmp_1", "name": "Q1", "status": "paused", "stop_on_company_reply": true, "step_order_locked": true}`), &cmp); err != nil {
		t.Fatal(err)
	}
	if !cmp.StopOnCompanyReply || cmp.StepOrderLocked == nil || !*cmp.StepOrderLocked {
		t.Errorf("campaign = %+v", cmp)
	}
	cmp = Campaign{}
	if err := json.Unmarshal([]byte(`{"id": "cmp_2", "name": "Q2", "status": "draft"}`), &cmp); err != nil || cmp.StepOrderLocked != nil {
		t.Errorf("list row = %+v, %v", cmp, err)
	}
}
