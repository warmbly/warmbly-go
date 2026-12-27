package warmbly

import (
	"context"
	"errors"
	"testing"
)

// Server 3810a99: email and agent sign-in (internal/api/handler/auth.go,
// internal/app/auth/model.go).
func TestAuthEmailSyncRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()

	runExactCases(t, &got, []exactCase{
		{"StartEmailSignIn", func() error {
			_, _, e := c.Auth.StartEmailSignIn(ctx, &EmailSignInParams{Email: "a@b.co", Turnstile: "t", Acquisition: &SignupAcquisition{UTMSource: "ads"}})
			return e
		}, "POST", "/v1/auth/email/start", "", `{"email":"a@b.co","turnstile":"t","acquisition":{"utm_source":"ads"}}`},
		{"VerifyEmailSignIn", func() error {
			_, _, e := c.Auth.VerifyEmailSignIn(ctx, &EmailSignInVerifyParams{Session: "s", Code: "123456", Create: true})
			return e
		}, "POST", "/v1/auth/email/verify", "", `{"session":"s","code":"123456","create":true}`},
		{"StartAgentSignIn", func() error {
			_, _, e := c.Auth.StartAgentSignIn(ctx, &AgentSignInParams{Email: "a@b.co", CLIAuthStartParams: CLIAuthStartParams{ClientName: "Bot", Scopes: PermReadEmails}})
			return e
		}, "POST", "/v1/auth/agent/start", "", `{"email":"a@b.co","client_name":"Bot","scopes":1}`},
		{"VerifyAgentSignIn", func() error {
			_, _, e := c.Auth.VerifyAgentSignIn(ctx, &AgentSignInVerifyParams{Session: "s", DeviceCode: "d", Code: "123456"})
			return e
		}, "POST", "/v1/auth/agent/verify", "", `{"session":"s","device_code":"d","code":"123456"}`},
		{"ResetPasswordConfirmWith", func() error {
			_, e := c.Auth.ResetPasswordConfirmWith(ctx, &ResetPasswordConfirmParams{Session: "s", Password: "p", RevokeAPICredentials: true})
			return e
		}, "POST", "/v1/auth/reset-password/confirm", "", `{"session":"s","password":"p","revoke_api_credentials":true}`},
	})
}

func TestAuthEmailSyncDecode(t *testing.T) {
	ctx := context.Background()

	c := emailFixtureClient(t, 200, `{"code_required":false,"token":{"access_token":"at","refresh_token":"rt"},"created":true}`, nil)
	in, _, err := c.Auth.VerifyEmailSignIn(ctx, &EmailSignInVerifyParams{Session: "s", Secret: "x"})
	if err != nil || !in.Created || !in.Done() || in.Token == nil || in.Token.AccessToken != "at" {
		t.Fatalf("VerifyEmailSignIn = %+v, %v", in, err)
	}

	c = emailFixtureClient(t, 201, `{"session":"s","expires_at":"2026-12-27T12:10:00Z","device_code":"d","user_code":"K4TM-9RQD","verification_uri":"https://x/cli",
		"verification_uri_complete":"https://x/cli?code=K4TM-9RQD","expires_in":600,"interval":3}`, nil)
	st, _, err := c.Auth.StartAgentSignIn(ctx, &AgentSignInParams{Email: "a@b.co"})
	if err != nil || st.Session != "s" || st.DeviceCode != "d" || st.Interval != 3 || st.VerificationURIComplete == "" {
		t.Fatalf("StartAgentSignIn = %+v, %v", st, err)
	}

	c = emailFixtureClient(t, 200, `{"status":"approved","token":"wmbly_x","api_key_id":"k1","scope_names":["READ_EMAILS"],"organization_id":"o1","created":true}`, nil)
	key, _, err := c.Auth.VerifyAgentSignIn(ctx, &AgentSignInVerifyParams{Session: "s", DeviceCode: "d", Code: "1"})
	if err != nil || key.Token != "wmbly_x" || !key.Created || key.Status != CLIAuthApproved {
		t.Fatalf("VerifyAgentSignIn = %+v, %v", key, err)
	}

	c = emailFixtureClient(t, 404, `{"error":"Not Found","message":"No account uses this email address yet.","code":"no_account","request_id":"r"}`, nil)
	_, _, err = c.Auth.VerifyEmailSignIn(ctx, &EmailSignInVerifyParams{})
	var apiErr *Error
	if !errors.As(err, &apiErr) || !apiErr.HasCode(ErrCodeNoAccount) {
		t.Errorf("err = %v", err)
	}
}

// models.AgentSignInScopes.
func TestPermAgentSignIn(t *testing.T) {
	for _, p := range []uint64{PermSendCampaigns, PermWriteUnibox, PermManageReports, PermManageStore, PermManageSocial, PermGraphKit, PermManageTeam, PermAPIKeys} {
		if PermAgentSignIn&p != 0 {
			t.Errorf("PermAgentSignIn holds %d", p)
		}
	}
	if PermAgentSignIn&PermReadEmails == 0 || PermAgentSignIn&PermWriteCampaigns == 0 {
		t.Error("PermAgentSignIn leaves out an allowed scope")
	}
}
