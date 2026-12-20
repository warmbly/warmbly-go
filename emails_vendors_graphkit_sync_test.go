package warmbly

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestMailboxVendorGraphKitRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()

	runExactCases(t, &got, []exactCase{
		{"StartGraphKitVendorLink", func() error { _, _, e := c.Emails.StartGraphKitVendorLink(ctx); return e },
			"POST", "/v1/emails/vendors/graphkit/link", "", ""},
		{"CompleteGraphKitVendorLink", func() error {
			_, _, e := c.Emails.CompleteGraphKitVendorLink(ctx, &VendorLinkCompleteParams{SessionID: "ls_1"})
			return e
		},
			"POST", "/v1/emails/vendors/graphkit/link/complete", "", `{"session_id":"ls_1"}`},
		{"CompleteGraphKitVendorLink account", func() error {
			_, _, e := c.Emails.CompleteGraphKitVendorLink(ctx, &VendorLinkCompleteParams{SessionID: "ls_1", MailboxLinkAccount: "vc_2"})
			return e
		}, "POST", "/v1/emails/vendors/graphkit/link/complete", "", `{"session_id":"ls_1","mailbox_link_account":"vc_2"}`},
		{"PrepareGraphKitVendorLink", func() error { _, _, e := c.Emails.PrepareGraphKitVendorLink(ctx, "ws_1"); return e },
			"POST", "/v1/emails/vendors/graphkit/link/prepare", "", `{"workspace_id":"ws_1"}`},
		{"StartGraphKitVendorAccount new", func() error { _, _, e := c.Emails.StartGraphKitVendorAccount(ctx, ""); return e },
			"POST", "/v1/emails/vendors/graphkit/link/account", "", ""},
		{"StartGraphKitVendorAccount renew", func() error { _, _, e := c.Emails.StartGraphKitVendorAccount(ctx, "vc_2"); return e },
			"POST", "/v1/emails/vendors/graphkit/link/account", "connection_id=vc_2", ""},
		{"VendorMailboxPage default", func() error { _, _, e := c.Emails.VendorMailboxPage(ctx, "vc_1", nil); return e },
			"GET", "/v1/emails/vendors/vc_1/mailboxes", "limit=50&offset=0", ""},
		{"VendorMailboxPage active", func() error {
			_, _, e := c.Emails.VendorMailboxPage(ctx, "vc_1", &VendorMailboxPageParams{Offset: 100, Limit: 500, ActiveOnly: true})
			return e
		}, "GET", "/v1/emails/vendors/vc_1/mailboxes", "limit=500&offset=100&status=active", ""},
		{"ImportVendorMailboxes all non-admin", func() error {
			_, _, e := c.Emails.ImportVendorMailboxes(ctx, "vc_1", &VendorImportParams{AllNonAdmin: true})
			return e
		}, "POST", "/v1/emails/vendors/vc_1/import", "", `{"all_non_admin":true,"options":{"settings":{}}}`},
		{"SetVendorAutoAdd on", func() error { _, _, e := c.Emails.SetVendorAutoAdd(ctx, "vc_1", true); return e },
			"PUT", "/v1/emails/vendors/vc_1/auto-add", "", `{"enabled":true}`},
		{"SetVendorAutoAdd off", func() error { _, _, e := c.Emails.SetVendorAutoAdd(ctx, "vc_1", false); return e },
			"PUT", "/v1/emails/vendors/vc_1/auto-add", "", `{"enabled":false}`},
	})
}

func TestMailboxVendorGraphKitDecode(t *testing.T) {
	ctx := context.Background()

	c := emailFixtureClient(t, http.StatusOK, `{"url": "https://app.graphkit.test/link/ls_1", "expires_at": "2026-12-13T03:00:00Z"}`, nil)
	ls, _, err := c.Emails.StartGraphKitVendorLink(ctx)
	if err != nil || ls.URL == "" || ls.ExpiresAt.IsZero() {
		t.Errorf("link = %+v, %v", ls, err)
	}

	c = emailFixtureClient(t, http.StatusOK, `{"id": "vc_9", "vendor": "graphkit", "label": "Acme Outreach", "status": "active",
		"created_at": "2026-12-13T02:00:00Z", "mailboxes": 0, "auto_add": true}`, nil)
	conn, _, err := c.Emails.SetVendorAutoAdd(ctx, "vc_9", true)
	if err != nil || conn.Vendor != MailboxVendorGraphKit || !conn.AutoAdd {
		t.Errorf("conn = %+v, %v", conn, err)
	}

	c = emailFixtureClient(t, http.StatusOK, `{"data": [{"id": "graphkit", "label": "GraphKit", "website": "https://graphkit.test",
		"key_help_url": "", "fields": [], "signs_in": false, "link": true}]}`, nil)
	cat, _, err := c.Emails.VendorCatalog(ctx)
	if err != nil || len(cat) != 1 || !cat[0].Link {
		t.Errorf("catalog = %+v, %v", cat, err)
	}

	c = emailFixtureClient(t, http.StatusOK, `{"data": [{"id": "mb_1", "email": "admin@acme.io", "name": "Admin", "domain": "acme.io",
		"provider": "google", "status": "active", "admin": true, "authorizing": true, "connected": false}]}`, nil)
	boxes, _, err := c.Emails.VendorMailboxes(ctx, "vc_9")
	if err != nil || len(boxes) != 1 || !boxes[0].Admin || !boxes[0].Authorizing {
		t.Errorf("mailboxes = %+v, %v", boxes, err)
	}

	c = emailFixtureClient(t, http.StatusForbidden, `{"error": "Forbidden", "message": "an API key or OAuth token imports vendor mailboxes without shared_password",
		"code": "mailbox_vendor_import_credential_requires_session"}`, nil)
	_, _, err = c.Emails.ImportVendorMailboxes(ctx, "vc_1", &VendorImportParams{All: true, Options: MailboxImportOptions{SharedPassword: "x"}})
	var apiErr *Error
	if !errors.As(err, &apiErr) || !apiErr.HasCode(ErrCodeMailboxVendorImportCredentialRequiresSession) {
		t.Errorf("err = %v", err)
	}
}

func TestMailboxImportRowsWithoutFields(t *testing.T) {
	c := emailFixtureClient(t, http.StatusOK, `{"data": [{"line": 2, "email": "ana@acme.io", "status": "failed", "code": "auth_failed",
		"cause": "credentials", "message": "The password was refused.", "retryable": true, "fields": null,
		"updated_at": "2026-12-13T02:00:00Z"}], "pagination": {"next_cursor": "", "has_more": false}}`, nil)
	page, err := c.Emails.ImportRows(context.Background(), "imp_1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 || page.Data[0].Fields != nil || !page.Data[0].Retryable {
		t.Errorf("rows = %+v", page.Data)
	}
}
