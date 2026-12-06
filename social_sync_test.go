package warmbly

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSocialRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()
	q := &SocialSearchQuery{Source: SocialSourceClassicPeople, Keywords: "cto",
		Filters: map[string][]SocialQueryValue{"geography": {{ID: "103644278"}}}}
	const qJSON = `{"source":"classic_people","keywords":"cto","filters":{"geography":[{"id":"103644278"}]}}`

	runExactCases(t, &got, []exactCase{
		{"Status", func() error { _, _, e := c.Social.Status(ctx); return e }, "GET", "/v1/social/status", "", ""},
		{"Channels", func() error { _, _, e := c.Social.Channels(ctx); return e }, "GET", "/v1/social/channels", "", ""},
		{"StartLink", func() error { _, _, e := c.Social.StartLink(ctx); return e }, "POST", "/v1/social/link", "", ""},
		{"CompleteLink", func() error { _, _, e := c.Social.CompleteLink(ctx, "sls_1"); return e }, "POST", "/v1/social/link/sls_1/complete", "", ""},
		{"Unlink", func() error { _, e := c.Social.Unlink(ctx); return e }, "DELETE", "/v1/social/link", "", ""},
		{"DeleteAudio", func() error { _, e := c.Social.DeleteAudio(ctx, "aud_1"); return e }, "DELETE", "/v1/social/audio/aud_1", "", ""},
		{"ConnectQuote", func() error {
			_, _, e := c.Social.ConnectQuote(ctx, &SocialConnectQuoteParams{AccountID: "acc_1"})
			return e
		}, "GET", "/v1/social/connect-quote", "account_id=acc_1", ""},
		{"ConnectQuote nil", func() error { _, _, e := c.Social.ConnectQuote(ctx, nil); return e }, "GET", "/v1/social/connect-quote", "", ""},
		{"CreateConnection", func() error {
			_, _, e := c.Social.CreateConnection(ctx, &SocialConnectParams{Channel: SocialWhatsApp, Timezone: "Europe/London", Accept: true, Acknowledged: true})
			return e
		}, "POST", "/v1/social/connections", "", `{"channel":"whatsapp","timezone":"Europe/London","accept":true,"acknowledged":true}`},
		{"CreateConnection reconnect", func() error {
			_, _, e := c.Social.CreateConnection(ctx, &SocialConnectParams{AccountID: String("acc_1"), Acknowledged: true})
			return e
		}, "POST", "/v1/social/connections", "", `{"account_id":"acc_1","acknowledged":true}`},
		{"GetConnection", func() error { _, _, e := c.Social.GetConnection(ctx, "scs_1"); return e }, "GET", "/v1/social/connections/scs_1", "", ""},
		{"SignIn password", func() error {
			_, _, e := c.Social.SignIn(ctx, "scs_1", &SocialSignInParams{Method: SocialAuthPassword, Username: "ada@acme.test", Password: "pw", Recruiter: true})
			return e
		}, "POST", "/v1/social/connections/scs_1/sign-in", "", `{"method":"password","username":"ada@acme.test","password":"pw","recruiter":true}`},
		{"SignIn cookie", func() error {
			_, _, e := c.Social.SignIn(ctx, "scs_1", &SocialSignInParams{Method: SocialAuthCookie, Cookies: map[string]string{"li_at": "AQE"}, Country: "GB"})
			return e
		}, "POST", "/v1/social/connections/scs_1/sign-in", "", `{"method":"cookie","cookies":{"li_at":"AQE"},"country":"GB"}`},
		{"SignIn pairing", func() error {
			_, _, e := c.Social.SignIn(ctx, "scs_1", &SocialSignInParams{Method: SocialAuthPairingCode, PhoneNumber: "+447700900123"})
			return e
		}, "POST", "/v1/social/connections/scs_1/sign-in", "", `{"method":"pairing_code","phone_number":"+447700900123"}`},
		{"Answer code", func() error {
			_, _, e := c.Social.Answer(ctx, "scs_1", &SocialCheckpointAnswer{Code: "123456"})
			return e
		}, "POST", "/v1/social/connections/scs_1/answer", "", `{"code":"123456"}`},
		{"Answer secret", func() error {
			_, _, e := c.Social.Answer(ctx, "scs_1", &SocialCheckpointAnswer{Choice: "PIN", Secret: "1234"})
			return e
		}, "POST", "/v1/social/connections/scs_1/answer", "", `{"choice":"PIN","secret":"1234"}`},
		{"ChooseMethod", func() error { _, _, e := c.Social.ChooseMethod(ctx, "scs_1", "sms"); return e }, "POST", "/v1/social/connections/scs_1/method", "", `{"challenge":"sms"}`},
		{"Resend", func() error { _, _, e := c.Social.Resend(ctx, "scs_1"); return e }, "POST", "/v1/social/connections/scs_1/resend", "", ""},
		{"CancelConnection", func() error { _, e := c.Social.CancelConnection(ctx, "scs_1"); return e }, "DELETE", "/v1/social/connections/scs_1", "", ""},
		{"ListAccounts", func() error {
			_, e := c.Social.ListAccounts(ctx, &ListOptions{Limit: 50, Cursor: "cur_1"})
			return e
		}, "GET", "/v1/social/accounts", "cursor=cur_1&limit=50", ""},
		{"ListAccounts nil", func() error { _, e := c.Social.ListAccounts(ctx, nil); return e }, "GET", "/v1/social/accounts", "", ""},
		{"GetAccount", func() error { _, _, e := c.Social.GetAccount(ctx, "acc_1"); return e }, "GET", "/v1/social/accounts/acc_1", "", ""},
		{"UpdateAccount", func() error {
			_, _, e := c.Social.UpdateAccount(ctx, "acc_1", &SocialAccountUpdateParams{
				Limits:       map[SocialActionType]int{SocialActionInvite: 20},
				WorkingHours: &SocialWorkingHours{Days: []int{1, 2, 3, 4, 5}, Start: "09:00", End: "17:00"},
				Timezone:     String("Europe/London"),
				Warmup:       &SocialWarmupParams{Enabled: true, Weeks: Int(4)},
			})
			return e
		}, "PATCH", "/v1/social/accounts/acc_1", "",
			`{"limits":{"invite":20},"working_hours":{"days":[1,2,3,4,5],"start":"09:00","end":"17:00"},"timezone":"Europe/London","warmup":{"enabled":true,"weeks":4}}`},
		{"UpdateAccount withdraw", func() error {
			_, _, e := c.Social.UpdateAccount(ctx, "acc_1", &SocialAccountUpdateParams{WithdrawInvitesAfterDays: Int(21)})
			return e
		}, "PATCH", "/v1/social/accounts/acc_1", "", `{"withdraw_invites_after_days":21}`},
		{"PauseAccount", func() error { _, _, e := c.Social.PauseAccount(ctx, "acc_1"); return e }, "POST", "/v1/social/accounts/acc_1/pause", "", ""},
		{"ResumeAccount", func() error { _, _, e := c.Social.ResumeAccount(ctx, "acc_1"); return e }, "POST", "/v1/social/accounts/acc_1/resume", "", ""},
		{"ResyncAccount", func() error { _, _, e := c.Social.ResyncAccount(ctx, "acc_1"); return e }, "POST", "/v1/social/accounts/acc_1/resync", "", ""},
		{"RemoveAccount", func() error { _, e := c.Social.RemoveAccount(ctx, "acc_1"); return e }, "DELETE", "/v1/social/accounts/acc_1", "", ""},
		{"SearchCatalog", func() error { _, _, e := c.Social.SearchCatalog(ctx); return e }, "GET", "/v1/social/search/catalog", "", ""},
		{"Search", func() error {
			_, _, e := c.Social.Search(ctx, &SocialSearchParams{AccountID: String("acc_1"), Query: q, Cursor: String("c2"), Limit: 25})
			return e
		}, "POST", "/v1/social/search", "", `{"account_id":"acc_1","query":` + qJSON + `,"cursor":"c2","limit":25}`},
		{"Typeahead", func() error {
			_, _, e := c.Social.Typeahead(ctx, &SocialTypeaheadParams{Source: SocialSourceSalesNavigatorLeads, Filter: "geography", Q: "lon", AccountID: "acc_1"})
			return e
		}, "GET", "/v1/social/search/typeahead", "account_id=acc_1&filter=geography&q=lon&source=sales_navigator_leads", ""},
		{"ParseURL", func() error {
			_, _, e := c.Social.ParseURL(ctx, "https://www.linkedin.com/search/results/people/?keywords=cto")
			return e
		}, "POST", "/v1/social/search/parse-url", "", `{"url":"https://www.linkedin.com/search/results/people/?keywords=cto"}`},
		{"BuildQuery", func() error {
			_, _, e := c.Social.BuildQuery(ctx, &SocialAIParams{Prompt: "CTOs in London", Source: SocialSourceClassicPeople, CurrentQuery: q})
			return e
		}, "POST", "/v1/social/search/ai", "", `{"prompt":"CTOs in London","source":"classic_people","current_query":` + qJSON + `}`},
		{"Import keys", func() error {
			_, _, e := c.Social.Import(ctx, &SocialImportParams{Query: q, Keys: []string{"k1", "k2"}, SegmentIDs: []string{"seg_1"}, SkipExisting: true})
			return e
		}, "POST", "/v1/social/search/import", "", `{"query":` + qJSON + `,"keys":["k1","k2"],"segment_ids":["seg_1"],"skip_existing":true}`},
		{"Import max find emails", func() error {
			_, _, e := c.Social.Import(ctx, &SocialImportParams{Query: q, Max: 100, AccountID: String("acc_1"), CampaignIDs: []string{"camp_1"}, FindEmails: true})
			return e
		}, "POST", "/v1/social/search/import", "", `{"query":` + qJSON + `,"max":100,"account_id":"acc_1","campaign_ids":["camp_1"],"find_emails":true}`},
		{"GetImport", func() error { _, _, e := c.Social.GetImport(ctx, "imp_1"); return e }, "GET", "/v1/social/imports/imp_1", "", ""},
		{"ContactActivity", func() error { _, _, e := c.Social.ContactActivity(ctx, "ct_1"); return e }, "GET", "/v1/social/contacts/ct_1/activity", "", ""},
		{"ListSavedSearches", func() error {
			_, e := c.Social.ListSavedSearches(ctx, &ListOptions{Limit: 10})
			return e
		}, "GET", "/v1/social/saved-searches", "limit=10", ""},
		{"CreateSavedSearch", func() error {
			_, _, e := c.Social.CreateSavedSearch(ctx, &SocialSavedSearchCreateParams{Name: "London CTOs", Query: q})
			return e
		}, "POST", "/v1/social/saved-searches", "", `{"name":"London CTOs","query":` + qJSON + `}`},
		{"UpdateSavedSearch", func() error {
			_, _, e := c.Social.UpdateSavedSearch(ctx, "ss_1", &SocialSavedSearchUpdateParams{Name: String("Renamed")})
			return e
		}, "PATCH", "/v1/social/saved-searches/ss_1", "", `{"name":"Renamed"}`},
		{"DeleteSavedSearch", func() error { _, e := c.Social.DeleteSavedSearch(ctx, "ss_1"); return e }, "DELETE", "/v1/social/saved-searches/ss_1", "", ""},
		{"Profile", func() error {
			_, _, e := c.Social.Profile(ctx, &SocialProfileParams{Identifier: "ada-lovelace", AccountID: "acc_1"})
			return e
		}, "GET", "/v1/social/profiles", "account_id=acc_1&identifier=ada-lovelace", ""},
		{"ListConversations", func() error {
			_, e := c.Social.ListConversations(ctx, &SocialConversationListParams{ListOptions: ListOptions{Limit: 20},
				AccountID: "acc_1", ContactID: "ct_1", Channel: SocialTelegram, Unread: true})
			return e
		}, "GET", "/v1/social/conversations", "account_id=acc_1&channel=telegram&contact_id=ct_1&limit=20&unread=true", ""},
		{"ListConversations nil", func() error { _, e := c.Social.ListConversations(ctx, nil); return e }, "GET", "/v1/social/conversations", "", ""},
		{"GetConversation", func() error { _, _, e := c.Social.GetConversation(ctx, "cv_1"); return e }, "GET", "/v1/social/conversations/cv_1", "", ""},
		{"ListMessages", func() error {
			_, e := c.Social.ListMessages(ctx, "cv_1", &ListOptions{Cursor: "cur_2"})
			return e
		}, "GET", "/v1/social/conversations/cv_1/messages", "cursor=cur_2", ""},
		{"SendMessage", func() error {
			_, _, e := c.Social.SendMessage(ctx, "cv_1", &SocialSendMessageParams{Body: "Thanks!"})
			return e
		}, "POST", "/v1/social/conversations/cv_1/messages", "", `{"body":"Thanks!"}`},
		{"SendMessage voice", func() error {
			_, _, e := c.Social.SendMessage(ctx, "cv_1", &SocialSendMessageParams{Voice: &SocialMessageVoice{Mode: SocialVoiceRecording, AudioID: "aud_1"}})
			return e
		}, "POST", "/v1/social/conversations/cv_1/messages", "", `{"voice":{"mode":"recording","audio_id":"aud_1"}}`},
		{"MarkConversationRead", func() error { _, e := c.Social.MarkConversationRead(ctx, "cv_1"); return e }, "POST", "/v1/social/conversations/cv_1/read", "", ""},
	})
}

func TestSocialRequiredParams(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()
	for name, call := range map[string]func() error{
		"SignIn":            func() error { _, _, e := c.Social.SignIn(ctx, "scs_1", nil); return e },
		"Answer":            func() error { _, _, e := c.Social.Answer(ctx, "scs_1", nil); return e },
		"Search":            func() error { _, _, e := c.Social.Search(ctx, &SocialSearchParams{}); return e },
		"Import":            func() error { _, _, e := c.Social.Import(ctx, nil); return e },
		"BuildQuery":        func() error { _, _, e := c.Social.BuildQuery(ctx, nil); return e },
		"CreateSavedSearch": func() error { _, _, e := c.Social.CreateSavedSearch(ctx, nil); return e },
		"SendMessage":       func() error { _, _, e := c.Social.SendMessage(ctx, "cv_1", nil); return e },
	} {
		got = recordedRequest{}
		if err := call(); err == nil {
			t.Errorf("%s: want an error for missing parameters", name)
		}
		if got.method != "" {
			t.Errorf("%s: sent %s %s despite missing parameters", name, got.method, got.path)
		}
	}
}

func TestSocialNoContent(t *testing.T) {
	var methods []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method+" "+r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	c, err := New(WithAPIKey("wmbly_test"), WithBaseURL(srv.URL+"/v1/"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, call := range []func() (*Response, error){
		func() (*Response, error) { return c.Social.Unlink(ctx) },
		func() (*Response, error) { return c.Social.DeleteAudio(ctx, "aud_1") },
		func() (*Response, error) { return c.Social.CancelConnection(ctx, "scs_1") },
		func() (*Response, error) { return c.Social.RemoveAccount(ctx, "acc_1") },
		func() (*Response, error) { return c.Social.DeleteSavedSearch(ctx, "ss_1") },
		func() (*Response, error) { return c.Social.MarkConversationRead(ctx, "cv_1") },
	} {
		resp, err := call()
		if err != nil || resp.StatusCode != http.StatusNoContent {
			t.Fatalf("got %v %v", resp, err)
		}
	}
	if len(methods) != 6 {
		t.Errorf("requests = %v", methods)
	}
}

func TestSocialUploadAudio(t *testing.T) {
	var field, filename, partType, duration string
	var content []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/social/audio" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("ParseMultipartForm: %v", err)
		}
		duration = r.FormValue("duration_seconds")
		for name, files := range r.MultipartForm.File {
			field, filename, partType = name, files[0].Filename, files[0].Header.Get("Content-Type")
			f, _ := files[0].Open()
			content, _ = io.ReadAll(f)
			_ = f.Close()
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"aud_1","duration_seconds":42,"content_type":"audio/mpeg","created_at":"2026-12-01T10:00:00Z"}`))
	}))
	t.Cleanup(srv.Close)
	c, err := New(WithAPIKey("wmbly_test"), WithBaseURL(srv.URL+"/v1/"))
	if err != nil {
		t.Fatal(err)
	}
	a, resp, err := c.Social.UploadAudio(context.Background(), &FileUpload{Filename: "hello.mp3", Content: strings.NewReader("ID3DATA"), ContentType: "audio/mpeg"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if field != "file" || filename != "hello.mp3" || partType != "audio/mpeg" || string(content) != "ID3DATA" || duration != "42" {
		t.Errorf("upload field=%q filename=%q type=%q content=%q duration=%q", field, filename, partType, content, duration)
	}
	if resp.StatusCode != http.StatusCreated || a.ID != "aud_1" || a.DurationSeconds != 42 || a.ContentType != "audio/mpeg" || a.CreatedAt.IsZero() {
		t.Errorf("audio = %+v", a)
	}
}

//nolint:misspell // "licences" is the wire name
const socialAccountFixture = `{
	"id": "5b0c3a1e-8f7d-4c2b-9a61-0e2d3f4a5b6c",
	"channel": "linkedin",
	"status": "active",
	"status_reason": null,
	"display_name": "Ada Lovelace",
	"headline": "Engines",
	"avatar_url": "https://cdn.test/a.png",
	"profile_url": "https://www.linkedin.com/in/ada",
	"public_id": "ada",
	"licences": ["sales_navigator", "teams_plus"],
	"limits": {"invite": 20, "message": 50},
	"weekly_limits": {"invite": 100},
	"limit_ceilings": {"invite": 40, "message": 150},
	"weekly_limit_ceilings": {"invite": 200},
	"capabilities": {"voice_note": {"supported": false, "reason": "No voice sample."}, "invite": {"supported": true, "reason": null}},
	"voice": {"available": false},
	"working_hours": {"days": [1,2,3,4,5], "start": "09:00", "end": "17:00"},
	"timezone": "Europe/London",
	"warmup": {"enabled": true, "percent": 40, "ends_on": "2026-12-20"},
	"usage": [{"action": "invite", "today": 3, "daily_limit": 20, "week": 11, "weekly_limit": 100}],
	"inmail_credits": {"classic": null, "sales_navigator": 45, "recruiter": null},
	"pending_invites": 12,
	"acceptance_rate": 31.5,
	"withdraw_invites_after_days": null,
	"billing": {"mode": "store", "monthly_micros": 39000000, "paid_through": "2027-01-01T00:00:00Z", "unpaid_since": null},
	"connected_by": "9f2a0c1d-3b4e-4f5a-8b6c-7d8e9f0a1b2c",
	"connected_at": "2026-11-01T10:00:00Z",
	"updated_at": "2026-12-01T10:00:00Z"
}`

func TestSocialAccountDecode(t *testing.T) {
	var got recordedRequest
	c := recordingFixtureClient(t, &got, socialAccountFixture)
	a, _, err := c.Social.GetAccount(context.Background(), "5b0c3a1e-8f7d-4c2b-9a61-0e2d3f4a5b6c")
	if err != nil {
		t.Fatal(err)
	}
	if a.Channel != SocialLinkedIn || a.Status != SocialAccountActive || a.StatusReason != nil || a.PublicID != "ada" {
		t.Errorf("identity = %+v", a)
	}
	// An unknown license decodes unchanged.
	if len(a.Licenses) != 2 || a.Licenses[0] != SocialLicenseSalesNavigator || a.Licenses[1] != "teams_plus" {
		t.Errorf("licenses = %v", a.Licenses)
	}
	if a.Limits[SocialActionInvite] != 20 || a.LimitCeilings[SocialActionMessage] != 150 || a.WeeklyLimits[SocialActionInvite] != 100 {
		t.Errorf("limits = %v %v %v", a.Limits, a.LimitCeilings, a.WeeklyLimits)
	}
	if vn := a.Capabilities[SocialActionVoiceNote]; vn.Supported || vn.Reason == nil || *vn.Reason != "No voice sample." {
		t.Errorf("capabilities = %+v", a.Capabilities)
	}
	if a.WorkingHours == nil || len(a.WorkingHours.Days) != 5 || a.Warmup == nil || *a.Warmup.Percent != 40 || *a.Warmup.EndsOn != "2026-12-20" {
		t.Errorf("hours/warmup = %+v %+v", a.WorkingHours, a.Warmup)
	}
	if len(a.Usage) != 1 || a.Usage[0].Action != SocialActionInvite || *a.Usage[0].WeeklyLimit != 100 {
		t.Errorf("usage = %+v", a.Usage)
	}
	if a.InmailCredits == nil || a.InmailCredits.Classic != nil || *a.InmailCredits.SalesNavigator != 45 {
		t.Errorf("inmail = %+v", a.InmailCredits)
	}
	if *a.PendingInvites != 12 || *a.AcceptanceRate != 31.5 || a.WithdrawInvitesAfterDays != nil {
		t.Errorf("invites = %v %v %v", a.PendingInvites, a.AcceptanceRate, a.WithdrawInvitesAfterDays)
	}
	if a.Billing.Mode != SocialBillingStore || *a.Billing.MonthlyMicros != 39000000 || a.Billing.PaidThrough == nil || a.Billing.UnpaidSince != nil {
		t.Errorf("billing = %+v", a.Billing)
	}
	if a.ConnectedBy == nil || a.ConnectedAt == nil || a.UpdatedAt.IsZero() {
		t.Errorf("connected = %v %v %v", a.ConnectedBy, a.ConnectedAt, a.UpdatedAt)
	}
}

func TestSocialStatusAndChannelsDecode(t *testing.T) {
	var got recordedRequest
	c := recordingFixtureClient(t, &got, `{"available":true,"mode":"linked","linked_workspace":{"name":"Acme GK"},
		"linked_at":"2026-11-01T10:00:00Z","can_buy":false,"buy_blocked_reason":"partner_managed",
		"price":{"monthly_micros":39000000,"tier":"agency_pro"},"acknowledgement_version":"2026-10","accounts":3,"metered":true}`)
	st, _, err := c.Social.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !st.Available || st.Mode != SocialModeLinked || st.LinkedWorkspace == nil || st.LinkedWorkspace.Name != "Acme GK" || st.LinkedAt == nil ||
		st.CanBuy || st.BuyBlockedReason == nil || *st.BuyBlockedReason != SocialBuyBlockedPartnerManaged ||
		st.Price.Tier != SocialTierAgencyPro || st.Price.MonthlyMicros != 39000000 || st.AcknowledgementVersion != "2026-10" || st.Accounts != 3 || !st.Metered {
		t.Errorf("status = %+v", st)
	}

	c = recordingFixtureClient(t, &got, `{"channels":[
		{"channel":"linkedin","label":"LinkedIn","auth_methods":["password","cookie"],"cookie_names":{"required":["li_at"],"optional":["li_a"]},
		 "actions":["invite","message","inmail","voice_note"],"signals":["replied","connected","invite_pending","open_profile"],
		 "consent_required":false,"consent_bases":[],"message_max_chars":8000,"comment_max_chars":1250,"voice_note_max_seconds":60,
		 "voice_script_max_chars":840,"invite_note_max_chars":300,"inmail_subject_max_chars":200,"inmail_body_max_chars":1900,
		 "reactions":["like","celebrate"],"max_post_age_days":365},
		{"channel":"whatsapp","label":"WhatsApp","auth_methods":["qr","pairing_code"],"cookie_names":null,"actions":["message","voice_note"],
		 "signals":["replied"],"consent_required":true,"consent_bases":["opt_in","existing_conversation","imported_with_consent"],
		 "message_max_chars":4096,"comment_max_chars":0,"voice_note_max_seconds":300,"voice_script_max_chars":4200,"invite_note_max_chars":0,
		 "inmail_subject_max_chars":0,"inmail_body_max_chars":0,"reactions":[],"max_post_age_days":0}]}`)
	chans, _, err := c.Social.Channels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	checkRequest(t, got, "GET", "/v1/social/channels", "", "")
	if len(chans) != 2 {
		t.Fatalf("channels = %+v", chans)
	}
	li, wa := chans[0], chans[1]
	if li.Channel != SocialLinkedIn || li.CookieNames == nil || li.CookieNames.Required[0] != "li_at" || li.InmailSubjectMax != 200 ||
		li.InmailBodyMax != 1900 || li.Signals[3] != SocialSignalOpenProfile || li.Reactions[1] != SocialReactionCelebrate {
		t.Errorf("linkedin = %+v", li)
	}
	if wa.CookieNames != nil || !wa.ConsentRequired || wa.ConsentBases[0] != SocialConsentOptIn || wa.AuthMethods[1] != SocialAuthPairingCode {
		t.Errorf("whatsapp = %+v", wa)
	}
}

func TestSocialConnectionDecode(t *testing.T) {
	var got recordedRequest
	c := recordingFixtureClient(t, &got, `{"session":{"id":"scs_1","kind":"connect","channel":"facebook","method":null,"status":"checkpoint",
		"checkpoint":{"type":"encrypted_history","delivery":null,"choices":[{"id":"PIN","label":"PIN","attempts_remaining":3},"RECOVERY_CODE"],
		"attempts_remaining":null,"last_error":"Wrong PIN."},
		"can_resend":false,"account":null,"error":null,"expires_at":"2026-12-01T10:15:00Z","created_at":"2026-12-01T10:00:00Z"},
		"charged_micros":39000000}`)
	res, _, err := c.Social.CreateConnection(context.Background(), &SocialConnectParams{Channel: SocialFacebook, Accept: true, Acknowledged: true})
	if err != nil {
		t.Fatal(err)
	}
	s := res.Session
	if res.ChargedMicros != 39000000 || s == nil || s.ID != "scs_1" || s.Kind != SocialConnectKindConnect || s.Method != nil ||
		s.Status != SocialConnectCheckpoint || s.Status.Ended() || s.Account != nil || s.Error != nil || s.ExpiresAt.IsZero() {
		t.Fatalf("result = %+v %+v", res, s)
	}
	cp := s.Checkpoint
	if cp == nil || cp.Type != SocialCheckpointEncryptedHistory || cp.Delivery != nil || cp.LastError == nil || len(cp.Choices) != 2 ||
		*cp.Choices[0].AttemptsRemaining != 3 || cp.Choices[1].ID != "RECOVERY_CODE" {
		t.Errorf("checkpoint = %+v", cp)
	}

	c = recordingFixtureClient(t, &got, `{"id":"scs_1","kind":"reconnect","channel":"whatsapp","method":"qr","status":"failed",
		"checkpoint":{"type":"qr_code","delivery":null,"choices":[],"attempts_remaining":null,"last_error":null,"qr_code":"2@abc","expires_at":"2026-12-01T10:01:00Z"},
		"can_resend":false,"account":`+socialAccountFixture+`,"error":{"code":"sign_in_failed","message":"Refused.","retryable":true},
		"expires_at":"2026-12-01T10:15:00Z","created_at":"2026-12-01T10:00:00Z"}`)
	s, _, err = c.Social.GetConnection(context.Background(), "scs_1")
	if err != nil {
		t.Fatal(err)
	}
	if s.Method == nil || *s.Method != SocialAuthQR || !s.Status.Ended() || s.Checkpoint.QRCode == nil || *s.Checkpoint.QRCode != "2@abc" ||
		s.Account == nil || s.Account.DisplayName != "Ada Lovelace" || s.Error == nil || !s.Error.Retryable {
		t.Errorf("session = %+v", s)
	}
}

func TestSocialQuoteDecode(t *testing.T) {
	var got recordedRequest
	c := recordingFixtureClient(t, &got, `{"monthly_micros":39000000,"tier":"standard","due_now_micros":39000000,
		"payment":{"balance_micros":10000000,"from_balance_micros":10000000,"card_charge_micros":29000000,"balance_after_micros":0,
		"card":null,"needs_payment_method":true,"auto_reload":null},"free":false}`)
	qt, _, err := c.Social.ConnectQuote(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if qt.Free || qt.DueNowMicros != 39000000 || qt.Tier != SocialTierStandard || qt.Payment.CardChargeMicros != 29000000 || !qt.Payment.NeedsPaymentMethod {
		t.Errorf("quote = %+v", qt)
	}
}

func TestSocialSearchDecode(t *testing.T) {
	var got recordedRequest
	c := recordingFixtureClient(t, &got, `{"data":[{"key":"h1",
		"person":{"provider_id":"ACo1","public_id":"ada","full_name":"Ada Lovelace","first_name":"Ada","last_name":"Lovelace","headline":"CTO",
		 "location":"London","profile_url":"https://www.linkedin.com/in/ada","picture_url":"","network_distance":"2nd","premium":true,"open_profile":false,"can_inmail":true},
		"company":{"provider_id":"c1","name":"Acme","industry":"Software","headcount":{"min":51,"max":200},"location":"London","website":"acme.test","linkedin_url":"","logo_url":""},
		"insights":{"current_title":"CTO","current_company":"Acme","current_company_id":"c1","industry":"Software","shared_connections":4,
		 "recently_hired":false,"recently_promoted":true,"posted_recently":false,"viewed_your_profile":false,"follows_company":false,"past_colleague":false,"open_to_work":false},
		"reach":{"score":72,"level":"high","reasons":[{"code":"shared","label":"4 shared connections","weight":20}]},
		"warmbly":{"contact_id":"ct_1","campaigns":[{"id":"camp_1","name":"Q4","status":"running"}],"outreach":"messaged","company_contacts":3}}],
		"next_cursor":"c2","total":1234,"cap":1000,"end_reason":null,"account":{"id":"acc_1","display_name":"Ada"},
		"usage":{"used":10,"limit":100,"remaining":90,"resets_at":"2026-12-02T00:00:00Z"},"linkedin_url":"https://www.linkedin.com/search/results/people/?keywords=cto"}`)
	page, _, err := c.Social.Search(context.Background(), &SocialSearchParams{Query: &SocialSearchQuery{Source: SocialSourceClassicPeople}})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 || *page.NextCursor != "c2" || *page.Total != 1234 || page.Cap != 1000 || page.EndReason != nil ||
		page.Account.ID != "acc_1" || page.Usage.Remaining != 90 || page.LinkedInURL == nil {
		t.Fatalf("page = %+v", page)
	}
	h := page.Data[0]
	if h.Key != "h1" || h.Person.PublicID != "ada" || !h.Person.CanInmail || h.Company.Name != "Acme" || string(h.Company.Headcount) != `{"min":51,"max":200}` ||
		!h.Insights.RecentlyPromoted || h.Reach.Score != 72 || h.Reach.Reasons[0].Weight != 20 {
		t.Errorf("hit = %+v", h)
	}
	if h.Warmbly == nil || *h.Warmbly.ContactID != "ct_1" || h.Warmbly.Outreach != SocialOutreachMessaged || h.Warmbly.Campaigns[0].Status != "running" ||
		h.Warmbly.CompanyContacts != 3 {
		t.Errorf("marks = %+v", h.Warmbly)
	}

	//nolint:misspell // "licence" is the wire name
	c = recordingFixtureClient(t, &got, `{"data":[{"source":"sales_navigator_leads","label":"Sales Navigator leads","category":"people",
		"licence":"sales_navigator","cap":2500,"page_size":25,"groups":[{"key":"role","label":"Role","filters":[
		{"key":"current_title","label":"Current job title","kind":"typeahead","suggest":true,"free_text":true,"exclude":true,"licence":null},
		{"key":"seniority","label":"Seniority level","kind":"options","options":[{"id":"cxo","label":"CXO"}],"exclude":true,"licence":null}]}]}]}`)
	cat, _, err := c.Social.SearchCatalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cat) != 1 || cat[0].Source != SocialSourceSalesNavigatorLeads || *cat[0].License != SocialLicenseSalesNavigator || cat[0].PageSize != 25 ||
		cat[0].Groups[0].Filters[1].Options[0].ID != "cxo" || !cat[0].Groups[0].Filters[0].FreeText || cat[0].Groups[0].Filters[0].License != nil {
		t.Errorf("catalog = %+v", cat)
	}

	c = recordingFixtureClient(t, &got, `{"data":[{"id":"103644278","name":"London","label":"London"}]}`)
	items, _, err := c.Social.Typeahead(context.Background(), &SocialTypeaheadParams{Source: SocialSourceClassicPeople, Filter: "geography", Q: "lon"})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != "103644278" || items[0].Label != "London" {
		t.Errorf("typeahead = %+v", items)
	}
}

func TestSocialQueryKeepsUnknownKeys(t *testing.T) {
	var got recordedRequest
	c := recordingFixtureClient(t, &got, `{"query":{"source":"sales_navigator_leads","keywords":"cto","url":"https://www.linkedin.com/sales/search/people?x=1",
		"filters":{"seniority":[{"id":"cxo","exclude":true}]},"spotlight":{"changed_jobs":true}},"skipped":["savedSearchId"]}`)
	parsed, _, err := c.Social.ParseURL(context.Background(), "https://www.linkedin.com/sales/search/people?x=1")
	if err != nil {
		t.Fatal(err)
	}
	pq := parsed.Query
	if pq.Source != SocialSourceSalesNavigatorLeads || pq.Keywords != "cto" || pq.URL == nil || !pq.Filters["seniority"][0].Exclude ||
		string(parsed.Skipped) != `["savedSearchId"]` {
		t.Fatalf("parsed = %+v", parsed)
	}
	// Feeding the parsed query back sends the key this SDK does not name.
	_, _, err = c.Social.Search(context.Background(), &SocialSearchParams{Query: &pq})
	if err != nil {
		t.Fatal(err)
	}
	var sent struct {
		Query map[string]json.RawMessage `json:"query"`
	}
	if err := json.Unmarshal([]byte(got.body), &sent); err != nil {
		t.Fatal(err)
	}
	if string(sent.Query["spotlight"]) != `{"changed_jobs":true}` || string(sent.Query["source"]) != `"sales_navigator_leads"` {
		t.Errorf("sent query = %s", got.body)
	}
	if _, ok := sent.Query["skipped"]; ok {
		t.Errorf("sent query leaked a response key: %s", got.body)
	}
}

func TestSocialAIAndImportDecode(t *testing.T) {
	var got recordedRequest
	c := recordingFixtureClient(t, &got, `{"query":{"source":"classic_people","filters":{"current_title":[{"text":"CTO"}]}},"summary":"CTOs in London",
		"changes":[{"filter":"current_title","action":"add","values":[{"text":"CTO"}]}],"assumptions":["Current role only"],
		"unresolved":[{"text":"fintech"}],"suggestions":["Add seniority"],"cost_micros":2100}`)
	res, _, err := c.Social.BuildQuery(context.Background(), &SocialAIParams{Prompt: "CTOs in London"}, WithIdempotencyKey("ai-1"))
	if err != nil {
		t.Fatal(err)
	}
	checkRequest(t, got, "POST", "/v1/social/search/ai", "", `{"prompt":"CTOs in London"}`)
	if res.Query.Filters["current_title"][0].Text != "CTO" || res.Changes[0].Action != "add" || res.CostMicros != 2100 ||
		string(res.Unresolved) != `[{"text":"fintech"}]` || res.Suggestions[0] != "Add seniority" {
		t.Errorf("ai = %+v", res)
	}

	q := &SocialSearchQuery{Source: SocialSourceClassicPeople}
	c = recordingFixtureClient(t, &got, `{"created":3,"updated":1,"skipped":2,"no_email":2,"contact_ids":["ct_1","ct_2","ct_3","ct_4"]}`)
	ir, _, err := c.Social.Import(context.Background(), &SocialImportParams{Query: q, Max: 6})
	if err != nil {
		t.Fatal(err)
	}
	if ir.Created != 3 || ir.NoEmail != 2 || len(ir.ContactIDs) != 4 || ir.ImportID != "" {
		t.Errorf("import = %+v", ir)
	}
	c = recordingFixtureClient(t, &got, `{"import_id":"7c9e6679-7425-40de-944b-e07fc1f90ae7"}`)
	ir, _, err = c.Social.Import(context.Background(), &SocialImportParams{Query: q, Max: 6, FindEmails: true})
	if err != nil {
		t.Fatal(err)
	}
	if ir.ImportID != "7c9e6679-7425-40de-944b-e07fc1f90ae7" || ir.Created != 0 {
		t.Errorf("background import = %+v", ir)
	}

	c = recordingFixtureClient(t, &got, `{"id":"7c9e6679-7425-40de-944b-e07fc1f90ae7","status":"running","total":50,"processed":20,"created":10,
		"updated":2,"skipped":1,"no_email":7,"emails_found":12,"contact_ids":["ct_1"],"error":null,"created_at":"2026-12-01T10:00:00Z","updated_at":"2026-12-01T10:01:00Z"}`)
	im, _, err := c.Social.GetImport(context.Background(), "7c9e6679-7425-40de-944b-e07fc1f90ae7")
	if err != nil {
		t.Fatal(err)
	}
	if im.Status != SocialImportRunning || im.Total != 50 || im.EmailsFound != 12 || im.Error != nil || im.UpdatedAt.IsZero() {
		t.Errorf("import job = %+v", im)
	}
}

const socialConversationFixture = `{"id":"cv_1","account_id":"acc_1","channel":"linkedin","contact_id":null,
	"participant":{"provider_id":"ACo1","public_id":"ada","full_name":"Ada Lovelace","headline":"CTO","profile_url":"https://www.linkedin.com/in/ada","picture_url":""},
	"kind":"chat","unread_count":2,"last_message_at":"2026-12-01T09:00:00Z","last_message_preview":"Sounds good",
	"created_at":"2026-11-20T10:00:00Z","updated_at":"2026-12-01T09:00:00Z"}`

func TestSocialConversationsDecode(t *testing.T) {
	var got recordedRequest
	c := recordingFixtureClient(t, &got, `{"data":[`+socialConversationFixture+`],"pagination":{"next_cursor":"cur_2","has_more":true}}`)
	page, err := c.Social.ListConversations(context.Background(), &SocialConversationListParams{Unread: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 || !page.HasMore() || page.NextCursor() != "cur_2" {
		t.Fatalf("page = %+v", page)
	}
	cv := page.Data[0]
	if cv.Channel != SocialLinkedIn || cv.ContactID != nil || cv.Participant.FullName != "Ada Lovelace" || cv.UnreadCount != 2 ||
		cv.LastMessagePreview != "Sounds good" || cv.LastMessageAt == nil {
		t.Errorf("conversation = %+v", cv)
	}

	c = recordingFixtureClient(t, &got, `{"id":"m_1","conversation_id":"cv_1","channel":"linkedin","direction":"outbound","body":"Thanks!",
		"sent_at":"2026-12-01T10:00:00Z","status":"sent","kind":"message","sent_by":"u_1","created_at":"2026-12-01T10:00:00Z"}`)
	m, _, err := c.Social.SendMessage(context.Background(), "cv_1", &SocialSendMessageParams{Body: "Thanks!"})
	if err != nil {
		t.Fatal(err)
	}
	if m.Direction != SocialOutbound || m.Body != "Thanks!" || m.SentBy == nil || *m.SentBy != "u_1" || m.SentAt == nil {
		t.Errorf("message = %+v", m)
	}

	c = recordingFixtureClient(t, &got, `{"actions":[{"id":"sa_1","account_id":"acc_1","campaign_id":"camp_1","campaign_name":"Q4","contact_id":"ct_1",
		"step_id":"st_1","channel":"linkedin","type":"invite","status":"skipped","skip_reason":"already_connected","error_code":null,
		"queued_at":null,"completed_at":"2026-12-01T10:00:00Z","created_at":"2026-12-01T09:00:00Z","updated_at":"2026-12-01T10:00:00Z"}],
		"conversations":[`+socialConversationFixture+`]}`)
	act, _, err := c.Social.ContactActivity(context.Background(), "ct_1")
	if err != nil {
		t.Fatal(err)
	}
	if len(act.Actions) != 1 || len(act.Conversations) != 1 {
		t.Fatalf("activity = %+v", act)
	}
	a := act.Actions[0]
	if a.Type != SocialActionInvite || a.Status != SocialActionSkipped || *a.SkipReason != "already_connected" || *a.StepID != "st_1" ||
		a.CampaignName != "Q4" || a.QueuedAt != nil || a.CompletedAt == nil {
		t.Errorf("action = %+v", a)
	}

	c = recordingFixtureClient(t, &got, `{"data":[{"id":"ss_1","name":"London CTOs","query":{"source":"classic_people","keywords":"cto"},
		"created_by":null,"created_at":"2026-12-01T10:00:00Z","updated_at":"2026-12-01T10:00:00Z"}],"pagination":{"next_cursor":null,"has_more":false}}`)
	saved, err := c.Social.ListSavedSearches(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Data) != 1 || saved.HasMore() || saved.Data[0].Query.Keywords != "cto" || saved.Data[0].CreatedBy != nil {
		t.Errorf("saved = %+v", saved)
	}

	c = recordingFixtureClient(t, &got, `{"person":{"provider_id":"ACo1","public_id":"ada","full_name":"Ada Lovelace"},"summary":"Engines",
		"current_title":"CTO","current_company":"Acme","industry":"Software","follower_count":500,
		"relation":{"network_distance":"1st","invitation_pending":false,"is_following":true},
		"experience":[{"title":"CTO","company":"Acme","started_on":"2024-01","ended_on":null}]}`)
	p, _, err := c.Social.Profile(context.Background(), &SocialProfileParams{Identifier: "ada"})
	if err != nil {
		t.Fatal(err)
	}
	if p.Person.PublicID != "ada" || p.FollowerCount != 500 || !p.Relation.IsFollowing || p.Experience[0].EndedOn != nil {
		t.Errorf("profile = %+v", p)
	}
}

func TestSocialMirrorTypes(t *testing.T) {
	// A contact's identities and a campaign's social analytics as other
	// resources embed them.
	var cs ContactSocial
	if err := json.Unmarshal([]byte(`{"linkedin":{"handle":"ada","consent_basis":null},
		"whatsapp":{"handle":"+447700900123","consent_basis":"opt_in","consent_recorded_at":"2026-11-01T10:00:00Z"}}`), &cs); err != nil {
		t.Fatal(err)
	}
	if cs["linkedin"].ConsentBasis != nil || *cs["whatsapp"].ConsentBasis != SocialConsentOptIn || cs["whatsapp"].ConsentRecordedAt == nil {
		t.Errorf("contact social = %+v", cs)
	}
	basis := SocialConsentExistingConversation
	b, _ := json.Marshal(ContactSocialPatch{"telegram": {Handle: "@ada_l", ConsentBasis: &basis}, "instagram": nil})
	if string(b) != `{"instagram":null,"telegram":{"handle":"@ada_l","consent_basis":"existing_conversation"}}` {
		t.Errorf("patch = %s", b)
	}

	step := SocialStep{Channel: SocialLinkedIn, Action: SocialActionVoiceNote, IfMissing: SocialIfMissingStop,
		Voice: &SocialVoice{Mode: SocialVoiceWritten, Script: "Hi {{first_name}}", FallbackScript: "Hi there"}}
	b, _ = json.Marshal(step)
	if string(b) != `{"channel":"linkedin","action":"voice_note","voice":{"mode":"written","script":"Hi {{first_name}}","fallback_script":"Hi there"},"if_missing":"stop"}` {
		t.Errorf("step = %s", b)
	}
	step = SocialStep{Channel: SocialLinkedIn, Action: SocialActionInvite, Note: "Hi", Variants: []SocialVariant{{ID: "b", Weight: 50, Note: "Hello"}}, Winner: SocialBaseVariantID}
	b, _ = json.Marshal(step)
	if string(b) != `{"channel":"linkedin","action":"invite","note":"Hi","variants":[{"id":"b","weight":50,"note":"Hello"}],"winner":"a"}` {
		t.Errorf("variant step = %s", b)
	}

	var stats SocialCampaignStats
	if err := json.Unmarshal([]byte(`{"invites_sent":10,"invites_accepted":4,"acceptance_rate":40,"messages_sent":6,"inmails_sent":1,
		"voice_notes_sent":2,"replies":3,"by_channel":{"linkedin":{"actions_sent":19,"replies":3}}}`), &stats); err != nil {
		t.Fatal(err)
	}
	if stats.AcceptanceRate != 40 || stats.ByChannel[SocialLinkedIn].ActionsSent != 19 {
		t.Errorf("stats = %+v", stats)
	}
	if SocialConnectStatus("unknown_state").Ended() {
		t.Error("an unknown connect status reads as ended")
	}
}
