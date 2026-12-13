package warmbly

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestStoreCloudflareRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()

	runExactCases(t, &got, []exactCase{
		{"LookupDomain", func() error { _, _, e := c.Store.LookupDomain(ctx, "acme.com"); return e },
			"GET", "/v1/store/domains/lookup", "domain=acme.com", ""},
		{"ConnectDomain cloudflare", func() error {
			_, _, e := c.Store.ConnectDomain(ctx, &StoreConnectDomainParams{Domain: "acme.com", Method: StoreConnectCloudflare, CloudflareAccountID: "cf_1"})
			return e
		}, "POST", "/v1/store/domains/connect", "", `{"domain":"acme.com","method":"cloudflare","cloudflare_account_id":"cf_1"}`},
		{"ConnectDomain nameservers", func() error {
			_, _, e := c.Store.ConnectDomain(ctx, &StoreConnectDomainParams{Domain: "acme.com"})
			return e
		}, "POST", "/v1/store/domains/connect", "", `{"domain":"acme.com"}`},
		{"ChangeConnection", func() error {
			_, _, e := c.Store.ChangeConnection(ctx, "d_1", &StoreChangeConnectionParams{Method: StoreConnectCloudflare, CloudflareAccountID: "cf_1"})
			return e
		}, "POST", "/v1/store/domains/d_1/connection", "", `{"method":"cloudflare","cloudflare_account_id":"cf_1"}`},
		{"ChangeConnection nameservers", func() error {
			_, _, e := c.Store.ChangeConnection(ctx, "d_1", &StoreChangeConnectionParams{Method: StoreConnectNameservers})
			return e
		}, "POST", "/v1/store/domains/d_1/connection", "", `{"method":"nameservers"}`},
		{"ListCloudflareAccounts", func() error { _, _, e := c.Store.ListCloudflareAccounts(ctx); return e },
			"GET", "/v1/store/cloudflare-accounts", "", ""},
		{"ConnectCloudflareAccount", func() error { _, _, e := c.Store.ConnectCloudflareAccount(ctx, "cf_tok"); return e },
			"POST", "/v1/store/cloudflare-accounts", "", `{"api_token":"cf_tok"}`},
		{"StartCloudflareSignIn", func() error {
			_, _, e := c.Store.StartCloudflareSignIn(ctx, "/app/emails/domains")
			return e
		}, "POST", "/v1/store/cloudflare-accounts/sign-in", "", `{"return_to":"/app/emails/domains"}`},
		{"DisconnectCloudflareAccount", func() error { _, e := c.Store.DisconnectCloudflareAccount(ctx, "cf_1"); return e },
			"DELETE", "/v1/store/cloudflare-accounts/cf_1", "", ""},
	})
}

func TestStoreCloudflareDecode(t *testing.T) {
	ctx := context.Background()

	c := emailFixtureClient(t, http.StatusOK, `{"domain": "acme.com", "nameservers": ["ada.ns.cloudflare.com", "bob.ns.cloudflare.com"],
		"dns_provider": {"id": "cloudflare", "name": "Cloudflare", "connect": "cloudflare", "help_url": null},
		"recommended_method": "cloudflare", "existing_id": null}`, nil)
	l, _, err := c.Store.LookupDomain(ctx, "acme.com")
	if err != nil {
		t.Fatal(err)
	}
	if l.RecommendedMethod != StoreConnectCloudflare || l.DNSProvider == nil || l.DNSProvider.Connect == nil ||
		*l.DNSProvider.Connect != "cloudflare" || l.DNSProvider.HelpURL != nil || l.ExistingID != nil || len(l.Nameservers) != 2 {
		t.Errorf("lookup = %+v", l)
	}

	c = emailFixtureClient(t, http.StatusOK, `{"data": [{"id": "cf_1", "kind": "token", "account_name": "Acme", "status": "active",
		"created_at": "2026-12-01T10:00:00Z"}]}`, nil)
	list, _, err := c.Store.ListCloudflareAccounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].AccountName != "Acme" || list[0].CreatedAt.IsZero() {
		t.Errorf("accounts = %+v", list)
	}

	var got recordedRequest
	c = emailFixtureClient(t, http.StatusCreated, `{"id": "cf_2", "kind": "token", "account_name": "Acme", "status": "active",
		"created_at": "2026-12-01T10:00:00Z"}`, &got)
	a, resp, err := c.Store.ConnectCloudflareAccount(ctx, "cf_tok")
	if err != nil || resp.StatusCode != http.StatusCreated || a.ID != "cf_2" {
		t.Errorf("connect = %+v, %v", a, err)
	}

	c = emailFixtureClient(t, http.StatusOK, `{"authorize_url": "https://dash.cloudflare.test/oauth?x=1"}`, nil)
	s, _, err := c.Store.StartCloudflareSignIn(ctx, "")
	if err != nil || s.AuthorizeURL == "" {
		t.Errorf("sign-in = %+v, %v", s, err)
	}

	c = emailFixtureClient(t, http.StatusNoContent, ``, nil)
	if resp, err := c.Store.DisconnectCloudflareAccount(ctx, "cf_1"); err != nil || resp.StatusCode != http.StatusNoContent {
		t.Errorf("disconnect = %v", err)
	}

	c = emailFixtureClient(t, http.StatusConflict, `{"error": "Conflict", "message": "A domain is still connected through this Cloudflare account.", "code": "cloudflare_in_use"}`, nil)
	_, err = c.Store.DisconnectCloudflareAccount(ctx, "cf_1")
	var apiErr *Error
	if !errors.As(err, &apiErr) || !apiErr.HasCode(ErrCodeCloudflareInUse) {
		t.Errorf("err = %v", err)
	}
}

func TestStoreDomainConnectionDecode(t *testing.T) {
	var conn StoreDomainConnection
	in := `{"method": "manual", "status": "pending", "expires_at": null, "checked_at": "2026-12-10T09:00:00Z", "current_nameservers": [],
		"dns_provider": {"id": "godaddy", "name": "GoDaddy", "connect": null, "help_url": "https://godaddy.test/help"},
		"records_check": {"status": "missing", "missing": 2, "checked_at": "2026-12-10T09:00:00Z"}}`
	if err := jsonUnmarshalStrict(in, &conn); err != nil {
		t.Fatal(err)
	}
	if conn.DNSProvider == nil || conn.DNSProvider.Connect != nil || conn.RecordsCheck == nil || conn.RecordsCheck.Missing != 2 {
		t.Errorf("connection = %+v", conn)
	}
	// A method the SDK does not know still decodes.
	if err := jsonUnmarshalStrict(`{"method": "route53", "status": "active", "current_nameservers": [], "dns_provider": null, "records_check": null}`, &conn); err != nil || conn.Method != "route53" {
		t.Errorf("unknown method: %v %+v", err, conn)
	}

	var si StoreSignIn
	if err := jsonUnmarshalStrict(`{"email": "ada@acme.com", "username": "ada@acme.com", "password": "p", "login_url": "https://mail.google.com",
		"admin_console_url": null, "app_password": "abcd efgh", "imap": {"host": "imap.gmail.com", "port": 993, "security": "ssl"},
		"smtp": {"host": "smtp.gmail.com", "port": 587, "security": "starttls"}, "totp_secret": "JBSW", "totp_code": "123456",
		"totp_expires_at": "2026-12-10T09:00:30Z"}`, &si); err != nil {
		t.Fatal(err)
	}
	if si.AppPassword == "" || si.IMAP == nil || si.IMAP.Port != 993 || si.SMTP == nil || si.TOTPCode == nil || si.TOTPExpiresAt == nil {
		t.Errorf("sign-in = %+v", si)
	}
}

// jsonUnmarshalStrict decodes in into v, refusing keys v does not name, so a
// fixture shaped like the server's struct proves every field is mapped.
func jsonUnmarshalStrict(in string, v any) error {
	d := json.NewDecoder(strings.NewReader(in))
	d.DisallowUnknownFields()
	return d.Decode(v)
}
