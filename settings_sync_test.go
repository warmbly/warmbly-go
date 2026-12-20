package warmbly

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// Server 26f5d74: outreach settings merge, send preferences, reviewed OAuth
// consent, managed placement, store renewal prices and other shape changes.
func TestSettingsSyncRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()
	on := true
	gap := 15

	runExactCases(t, &got, []exactCase{
		{"Outreach Merge", func() error {
			_, e := c.Outreach.Merge(ctx, map[string]any{"reply_intent": map[string]any{"hold_on_out_of_office": true}})
			return e
		}, "PATCH", "/v1/outreach/settings/merge", "", `{"settings":{"reply_intent":{"hold_on_out_of_office":true}}}`},
		{"SetSendPreferences", func() error {
			_, _, e := c.Auth.SetSendPreferences(ctx, &SendPreferences{UndoSendSeconds: 10, DraftOnEmptyReply: &on})
			return e
		}, "PUT", "/v1/auth/me/send-preferences", "", `{"undo_send_seconds":10,"draft_on_empty_reply":true}`},
		{"SetSendPreferences keeps the shortcut", func() error {
			_, _, e := c.Auth.SetSendPreferences(ctx, &SendPreferences{UndoSendSeconds: 10})
			return e
		}, "PUT", "/v1/auth/me/send-preferences", "", `{"undo_send_seconds":10}`},
		{"Authorize flat", func() error {
			_, _, e := c.OAuthApps.Authorize(ctx, &AuthorizeParams{ResponseType: "code", ClientID: "wmcid_1", RedirectURI: "https://app.example/cb", Scope: "read_campaigns", State: "s"})
			return e
		}, "POST", "/v1/oauth/authorize", "", `{"response_type":"code","client_id":"wmcid_1","redirect_uri":"https://app.example/cb","scope":"read_campaigns","state":"s"}`},
		{"Authorize reviewed", func() error {
			_, _, e := c.OAuthApps.Authorize(ctx, &AuthorizeParams{ResponseType: "code", ClientID: "wmcid_1", RedirectURI: "https://app.example/cb", Scope: "read_campaigns", State: "s",
				OrganizationID: "org_1", Issuer: "https://api.warmbly.com"})
			return e
		}, "POST", "/v1/oauth/authorize", "", `{"organization_id":"org_1","issuer":"https://api.warmbly.com","consent":{"response_type":"code","client_id":"wmcid_1","redirect_uri":"https://app.example/cb","scope":"read_campaigns","state":"s"}}`},
		{"CreateTest managed", func() error {
			_, _, e := c.Placement.CreateTest(ctx, &PlacementTestParams{SenderAccountID: "em_1", Panel: PlacementPanelManaged, Pace: PlacementPaceSpaced, GapMinutes: &gap})
			return e
		}, "POST", "/v1/placement/tests", "", `{"sender_account_id":"em_1","panel":"managed","pace":"spaced","gap_minutes":15}`},
	})
}

func TestSettingsSyncDecode(t *testing.T) {
	ctx := context.Background()

	var got recordedRequest
	c := emailFixtureClient(t, 200, `{"undo_send_seconds":10,"draft_on_empty_reply":true}`, &got)
	prefs, _, err := c.Auth.SetSendPreferences(ctx, &SendPreferences{UndoSendSeconds: 10})
	if err != nil || prefs.DraftOnEmptyReply == nil || !*prefs.DraftOnEmptyReply {
		t.Fatalf("prefs = %+v, %v", prefs, err)
	}

	// The overview with the managed panel for one sender.
	got = recordedRequest{}
	c = emailFixtureClient(t, 200, `{"data":{"panels":[],"usage":{"used":1,"limit":null,"price_per_test_usd":0,"balance_usd":null,"credits_per_test":0,"credit_balance":null,`+
		`"period_start":"2026-12-01T00:00:00Z","period_end":"2027-01-01T00:00:00Z"},"workspace_seeds":0,"seeds_per_test":20,"spacing_seconds":60,`+
		`"managed":{"panel":"managed","available":true,"seeds":8,"families":[]},"managed_enabled":true}}`, &got)
	ov, _, err := c.Placement.OverviewForSender(ctx, "em_1")
	if err != nil {
		t.Fatal(err)
	}
	checkRequest(t, got, "GET", "/v1/placement/overview", "sender_account_id=em_1", "")
	if !ov.ManagedEnabled || ov.Managed == nil || ov.Managed.Panel != PlacementPanelManaged {
		t.Fatalf("overview = %+v", ov)
	}

	// Consent details carry the reviewed workspace and issuer.
	var ci ConsentInfo
	mustUnmarshal(t, `{"client_id":"wmcid_1","name":"App","scopes":["READ_CAMPAIGNS"],"withheld_scopes":[],"state":"s","issuer":"https://api.warmbly.com","organization_id":"org_1","requires_all_scopes":true}`, &ci)
	if ci.Issuer != "https://api.warmbly.com" || ci.OrganizationID != "org_1" || !ci.RequiresAllScopes {
		t.Fatalf("consent = %+v", ci)
	}

	// Store renewal prices and subdomains.
	var sm StoreMailbox
	mustUnmarshal(t, `{"id":"sm_1","email":"a@x.com","domain_id":"d1","provider":"google","status":"failed","first_name":"A","last_name":"B","is_admin":false,"paused":false,`+
		`"monthly_micros":5000000,"after_first_year_monthly_micros":7000000,"paid_through":"2027-01-01T00:00:00Z","cancels_at":null,"email_account_id":null,`+
		`"connect_state":"none","action_required":null,"action_reason":null,"failure_reason":"domain_in_use","photo":"none","created_at":"2026-12-01T00:00:00Z"}`, &sm)
	if sm.AfterFirstYearMonthlyMicros != 7000000 || sm.FailureReason == nil || *sm.FailureReason != StoreFailureDomainInUse {
		t.Fatalf("mailbox = %+v", sm)
	}
	var sd StoreDomain
	mustUnmarshal(t, `{"id":"d2","name":"mail.x.com","status":"active","source":"purchased","parent_domain":"x.com","connection":{"method":"subdomain"}}`, &sd)
	if sd.ParentDomain == nil || *sd.ParentDomain != "x.com" || sd.Connection == nil || sd.Connection.Method != StoreConnectSubdomain {
		t.Fatalf("domain = %+v", sd)
	}
	var so StoreOrder
	mustUnmarshal(t, `{"id":"o1","status":"completed","mailbox_count":3,"recurring_monthly_micros":15000000,"after_first_year_increase_micros":2000000}`, &so)
	if so.MailboxCount != 3 || so.RecurringMonthlyMicros != 15000000 || so.AfterFirstYearIncreaseMicros != 2000000 {
		t.Fatalf("order = %+v", so)
	}

	// Billing auto reload, agency and warmup first conversations.
	var ar AutoReloadState
	mustUnmarshal(t, `{"enabled":false,"store_managed":true,"minimum_usd":10,"threshold_usd":5,"amount_usd":0,"monthly_limit_usd":100,"reloaded_this_month_usd":0}`, &ar)
	if !ar.StoreManaged || ar.MinimumUSD != 10 {
		t.Fatalf("auto reload = %+v", ar)
	}
	var ag Agency
	mustUnmarshal(t, `{"id":"ag_1","name":"A","owner_user_id":"u1","can_add_clients":true,"status":"active","cancel_at_period_end":false,"created_at":"2026-12-01T00:00:00Z","updated_at":"2026-12-01T00:00:00Z"}`, &ag)
	if !ag.CanAddClients {
		t.Fatal("agency can_add_clients")
	}
	var wp WarmupPlacementReport
	mustUnmarshal(t, `{"summary":{},"rate":{},"daily":[],"providers":[],"first_conversations":[{"group":"google","sent":8,"inbox":4,"tabs":1,"spam":1,"other":1,"unobserved":1}]}`, &wp)
	if len(wp.FirstConversations) != 1 || wp.FirstConversations[0].Group != "google" || wp.FirstConversations[0].Unobserved != 1 {
		t.Fatalf("first conversations = %+v", wp.FirstConversations)
	}

	// Organization AI language, inbox agent scope and self-clearing labels.
	var org Organization
	mustUnmarshal(t, `{"id":"org_1","name":"Acme","ai_language":"fr","inbox_agent_enabled":true,"inbox_agent_all_replies":true}`, &org)
	if org.AILanguage != "fr" || !org.InboxAgentAllReplies {
		t.Fatalf("org = %+v", org)
	}
	fr := ""
	b, _ := json.Marshal(OrganizationUpdateParams{AILanguage: &fr})
	if string(b) != `{"ai_language":""}` {
		t.Fatalf("org update = %s", b)
	}
	clear := true
	b, _ = json.Marshal(GroupCreateParams{Title: "Needs reply", ClearOnReply: &clear})
	if string(b) != `{"title":"Needs reply","clear_on_reply":true}` {
		t.Fatalf("group create = %s", b)
	}

	// Webhooks: a GraphKit-managed endpoint and the thread.archived payload.
	var wh Webhook
	mustUnmarshal(t, `{"id":"wh_1","organization_id":"org_1","url":"https://hooks.graphkit.com/w","description":"","event_types":["thread.archived"],"enabled":true,"consecutive_failures":0,"managed_by":"graphkit","created_at":"2026-12-01T00:00:00Z","updated_at":"2026-12-01T00:00:00Z"}`, &wh)
	if wh.ManagedBy != "graphkit" || wh.EventTypes[0] != EventThreadArchived {
		t.Fatalf("webhook = %+v", wh)
	}
	var ta ThreadArchivedPayload
	mustUnmarshal(t, `{"thread_id":"t1","email_account_id":"em_1","folder":"archive"}`, &ta)
	if ta.ThreadID != "t1" || ta.Folder != FolderArchive {
		t.Fatalf("thread archived = %+v", ta)
	}

	// The outreach update still sends every modeled reply intent field.
	b, _ = json.Marshal(ReplyIntentSettings{HoldOnOutOfOffice: true, OutOfOfficeHoldDays: 7, CRMTaskIntents: []string{}})
	if !strings.Contains(string(b), `"crm_task_intents":[]`) || !strings.Contains(string(b), `"hold_on_out_of_office":true`) || !strings.Contains(string(b), `"out_of_office_hold_days":7`) {
		t.Fatalf("reply intent = %s", b)
	}
}
