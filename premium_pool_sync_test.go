package warmbly

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// TestPremiumPoolSync covers the Premium pool routes, the mailbox preference
// and the campaign social accounts against the server's handlers.
func TestPremiumPoolSync(t *testing.T) {
	ctx := context.Background()
	// models.PremiumPoolStatus as the handler writes it (bare, no envelope).
	status := `{"available":true,"purchasable":true,"size":500,"included":250,"effective":500,"admitted":120,"qualifying":140,"yearly":false,"share_cap":5000,` +
		`"sizes":[{"mailboxes":250,"monthly_cents":14900,"yearly_cents":149000,"charge_cents":0,"included":true},{"mailboxes":500,"monthly_cents":29000,"yearly_cents":290000,"charge_cents":14100,"included":false}],` +
		`"block":10000,"block_cents":149000,"swept_at":"2026-12-02T10:15:00Z"}`

	var got recordedRequest
	c := emailFixtureClient(t, 200, status, &got)
	pool, _, err := c.Billing.PremiumPool(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.method != "GET" || got.path != "/v1/subscription/premium-pool" || got.rawQuery != "catalog=2" {
		t.Fatalf("PremiumPool request = %+v", got)
	}
	if !pool.Available || !pool.Purchasable || pool.Size != 500 || pool.Included != 250 || pool.Effective != 500 || pool.Admitted != 120 ||
		pool.Qualifying != 140 || pool.ShareCap != 5000 || len(pool.Sizes) != 2 || !pool.Sizes[0].Included || pool.Sizes[1].ChargeCents != 14100 ||
		pool.Block != 10000 || pool.BlockCents != 149000 || pool.SweptAt == nil {
		t.Fatalf("pool = %+v", pool)
	}

	got = recordedRequest{}
	c = emailFixtureClient(t, 200, status, &got)
	if _, _, err := c.Billing.SetPremiumPool(ctx, &PremiumPoolSetParams{}); err != nil {
		t.Fatal(err)
	}
	// size is bound as *int with binding:"required": a zero size must still be sent.
	if got.method != "PUT" || got.path != "/v1/subscription/premium-pool" || got.rawQuery != "catalog=2" || strings.TrimSpace(got.body) != `{"size":0}` {
		t.Fatalf("SetPremiumPool request = %+v", got)
	}

	// Choosing Unlimited confirms the charge the buyer was shown.
	unlimited := `{"available":true,"purchasable":true,"size":2147483647,"included":250,"effective":2147483647,"unlimited":true,"current_charge_cents":35000,` +
		`"admitted":120,"qualifying":140,"yearly":false,"share_cap":0,"sizes":[{"mailboxes":250,"unlimited":false,"monthly_cents":14900,"yearly_cents":149000,"charge_cents":0,"business_discount":false,"included":true},` +
		`{"mailboxes":2147483647,"unlimited":true,"monthly_cents":50000,"yearly_cents":500000,"charge_cents":35000,"business_discount":true,"included":false}],"block":10000,"block_cents":149000}`
	got = recordedRequest{}
	c = emailFixtureClient(t, 200, unlimited, &got)
	charge := int64(35000)
	pool, _, err = c.Billing.SetPremiumPool(ctx, &PremiumPoolSetParams{Size: PremiumPoolUnlimited, ExpectedChargeCents: &charge})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(got.body) != `{"size":2147483647,"expected_charge_cents":35000}` {
		t.Fatalf("SetPremiumPool body = %s", got.body)
	}
	if !pool.Unlimited || pool.CurrentChargeCents != 35000 || !pool.Sizes[1].Unlimited || !pool.Sizes[1].BusinessDiscount || pool.Sizes[1].Mailboxes != PremiumPoolUnlimited {
		t.Fatalf("unlimited pool = %+v", pool)
	}

	got = recordedRequest{}
	c = emailFixtureClient(t, 200, `{"amount_due_cents":14100,"proration_cents":7050,"currency":"usd","next_billing_date":"2027-01-01T00:00:00Z"}`, &got)
	pv, _, err := c.Billing.PreviewPremiumPool(ctx, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if got.method != "GET" || got.path != "/v1/subscription/premium-pool/preview" || got.rawQuery != "size=1000" {
		t.Fatalf("PreviewPremiumPool request = %+v", got)
	}
	if pv.AmountDueCents != 14100 || pv.ProrationCents != 7050 || pv.Currency != "usd" || pv.NextBillingDate.IsZero() {
		t.Fatalf("preview = %+v", pv)
	}

	got = recordedRequest{}
	c = emailFixtureClient(t, 200, `{"id":"em_1","premium_pool_preference":"never"}`, &got)
	pref, _, err := c.Emails.SetPremiumPoolPreference(ctx, "em_1", PremiumPoolPreferenceNever)
	if err != nil {
		t.Fatal(err)
	}
	if got.method != "PATCH" || got.path != "/v1/emails/em_1/premium-pool" || strings.TrimSpace(got.body) != `{"preference":"never"}` || pref != "never" {
		t.Fatalf("SetPremiumPoolPreference request = %+v, %q", got, pref)
	}

	// A refusal decodes into a coded error.
	c = emailFixtureClient(t, 409, `{"code":"premium_pool_unavailable","message":"The Premium pool is not offered on this instance."}`, nil)
	_, _, err = c.Billing.PremiumPool(ctx)
	var apiErr *Error
	if !errors.As(err, &apiErr) || !apiErr.HasCode(ErrCodePremiumPoolUnavailable) {
		t.Fatalf("err = %v", err)
	}
}

func TestCampaignSocialAccountsSync(t *testing.T) {
	ctx := context.Background()
	var got recordedRequest
	c := emailFixtureClient(t, 200, `{"account_ids":["sa_1","sa_2"]}`, &got)
	ids, _, err := c.Campaigns.SocialAccounts(ctx, "camp_1")
	if err != nil || len(ids) != 2 || ids[1] != "sa_2" {
		t.Fatalf("%v %v", ids, err)
	}
	if got.method != "GET" || got.path != "/v1/campaigns/camp_1/social-accounts" || got.body != "" {
		t.Fatalf("SocialAccounts request = %+v", got)
	}

	got = recordedRequest{}
	c = emailFixtureClient(t, 200, `{"account_ids":[]}`, &got)
	ids, _, err = c.Campaigns.SetSocialAccounts(ctx, "camp_1", nil)
	if err != nil || ids == nil || len(ids) != 0 {
		t.Fatalf("%v %v", ids, err)
	}
	// account_ids is required; nil is sent as [] to clear the set.
	if got.method != "PUT" || got.path != "/v1/campaigns/camp_1/social-accounts" || strings.TrimSpace(got.body) != `{"account_ids":[]}` {
		t.Fatalf("SetSocialAccounts request = %+v", got)
	}
}

func TestDecemberShapesSync(t *testing.T) {
	// Email: the Premium pool and warmup volume fields from models.Email.
	var e Email
	mustUnmarshal(t, `{"id":"em_1","warmup_pool_type":"premium","warmup_tier":"premium","premium_pool_admitted_at":"2026-12-02T10:15:00Z","premium_pool_preference":"auto","warmup_volume_mode":"auto"}`, &e)
	if e.WarmupTier != WarmupTierPremium || e.PremiumPoolAdmittedAt == nil || e.PremiumPoolPreference != PremiumPoolPreferenceAuto || e.WarmupVolumeMode != WarmupVolumeAuto {
		t.Fatalf("email = %+v", e)
	}
	// Unknown enum values still decode.
	mustUnmarshal(t, `{"warmup_tier":"platinum","warmup_volume_mode":"adaptive"}`, &e)
	if e.WarmupTier != "platinum" || e.WarmupVolumeMode != "adaptive" {
		t.Fatalf("email = %+v", e)
	}
	mode := WarmupVolumeManual
	b, _ := json.Marshal(EmailUpdateParams{WarmupVolumeMode: &mode})
	if string(b) != `{"warmup_volume_mode":"manual"}` {
		t.Fatalf("update body = %s", b)
	}

	var sub Subscription
	mustUnmarshal(t, `{"id":"s","premium_pool_size":1000,"plan":{"id":"p","premium_pool_included":250}}`, &sub)
	if sub.PremiumPoolSize != 1000 || sub.Plan == nil || sub.Plan.PremiumPoolIncluded != 250 {
		t.Fatalf("subscription = %+v", sub)
	}

	var st StoreStatus
	mustUnmarshal(t, `{"enabled":true,"sales_paused":true,"mailbox_orders_paused":true}`, &st)
	if !st.SalesPaused || !st.MailboxOrdersPaused {
		t.Fatalf("store status = %+v", st)
	}
	var nb StoreNextBundle
	mustUnmarshal(t, `{"charge_on":"2027-01-01T00:00:00Z","mailboxes":3,"social_seats":2,"amount_micros":1000}`, &nb)
	if nb.SocialSeats != 2 || nb.Mailboxes != 3 {
		t.Fatalf("next bundle = %+v", nb)
	}

	var ov UniboxOverview
	mustUnmarshal(t, `{"total":1,"social_unread":4}`, &ov)
	if ov.SocialUnread == nil || *ov.SocialUnread != 4 {
		t.Fatalf("overview = %+v", ov)
	}
	mustUnmarshal(t, `{"total":1}`, &ov)

	// GET /campaigns/:id embeds the campaign and adds its social fields.
	var camp Campaign
	mustUnmarshal(t, `{"id":"camp_1","name":"Q1","social_account_ids":["sa_1"],"social_missing_handle_count":3}`, &camp)
	if len(camp.SocialAccountIDs) != 1 || camp.SocialMissingHandleCount == nil || *camp.SocialMissingHandleCount != 3 {
		t.Fatalf("campaign = %+v", camp)
	}

	// A social step seeded on create carries kind and action.
	b, _ = json.Marshal(StepInput{Kind: StepKindAction, Action: json.RawMessage(`{"type":"social","social":{"channel":"linkedin","action":"invite"}}`)})
	if string(b) != `{"kind":"action","action":{"type":"social","social":{"channel":"linkedin","action":"invite"}}}` {
		t.Fatalf("step input = %s", b)
	}

	// Server bits and presets (docs/content/docs/api/permissions.mdx).
	if PermReadSocial != 1<<34 || PermManageSocial != 1<<35 {
		t.Fatalf("social bits = %d, %d", PermReadSocial, PermManageSocial)
	}
	// The server's presets now carry the team, GraphKit and CONNECT_EMAILS
	// scopes, so they equal the SDK's.
	if PermReadOnly != 21475524639|1<<36 || PermFullAccess != 65548582911|1<<24|1<<36|1<<37|1<<38 {
		t.Fatalf("presets = %d, %d", PermReadOnly, PermFullAccess)
	}
	if AuditEntitySocialAccount != "social_account" || AuditEntitySocialLink != "social_link" || AuditEntityLinkedInSavedSearch != "linkedin_saved_search" {
		t.Fatal("social audit entities")
	}
}

func mustUnmarshal(t *testing.T, raw string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(raw), v); err != nil {
		t.Fatalf("unmarshal %s: %v", raw, err)
	}
}

func TestContactSocialSync(t *testing.T) {
	// models.Contact.Social and the create/update patch maps.
	var ct Contact
	mustUnmarshal(t, `{"id":"c","social":{"linkedin":{"handle":"dana-reyes","consent_basis":null},"whatsapp":{"handle":"+447700900123","consent_basis":"opt_in"}}}`, &ct)
	if ct.Social["linkedin"].Handle != "dana-reyes" || ct.Social["linkedin"].ConsentBasis != nil ||
		ct.Social["whatsapp"].ConsentBasis == nil || *ct.Social["whatsapp"].ConsentBasis != SocialConsentOptIn {
		t.Fatalf("contact social = %+v", ct.Social)
	}
	b, _ := json.Marshal(ContactUpdateParams{Social: ContactSocialPatch{"linkedin": nil}})
	if string(b) != `{"social":{"linkedin":null}}` {
		t.Fatalf("update body = %s", b)
	}
	b, _ = json.Marshal(ContactUpdateParams{})
	if strings.Contains(string(b), "social") {
		t.Fatalf("empty update sends social: %s", b)
	}
	if ImportTargetSocial(SocialLinkedIn) != "social.linkedin" || ImportTargetSocialConsent(SocialWhatsApp) != "social.whatsapp.consent" {
		t.Fatal("social import targets")
	}

	var a CampaignAnalytics
	mustUnmarshal(t, `{"campaign_id":"c","social":{"invites_sent":10,"invites_accepted":4,"acceptance_rate":0.4,"messages_sent":3,"inmails_sent":1,"voice_notes_sent":0,"replies":2,"by_channel":{"linkedin":{"actions_sent":14,"replies":2}}}}`, &a)
	if a.Social == nil || a.Social.InvitesSent != 10 || a.Social.Replies != 2 || len(a.Social.ByChannel) != 1 {
		t.Fatalf("analytics social = %+v", a.Social)
	}
}
