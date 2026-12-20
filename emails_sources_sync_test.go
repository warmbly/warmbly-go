package warmbly

import (
	"context"
	"errors"
	"testing"
)

// Server 26f5d74: bulk mailbox update and Microsoft 365 consent links
// (internal/api/handler/email_bulk.go, mailbox_grants.go).
func TestEmailSourcesSyncRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()
	name := "Sales"

	runExactCases(t, &got, []exactCase{
		{"BulkUpdate", func() error {
			_, _, e := c.Emails.BulkUpdate(ctx, []string{"em_1", "em_2"}, &EmailUpdateParams{Name: &name})
			return e
		}, "POST", "/v1/emails/bulk/update", "", `{"email_ids":["em_1","em_2"],"changes":{"name":"Sales"}}`},
		{"BulkUpdate nil changes", func() error { _, _, e := c.Emails.BulkUpdate(ctx, []string{"em_1"}, nil); return e },
			"POST", "/v1/emails/bulk/update", "", `{"email_ids":["em_1"],"changes":{}}`},
		{"CheckCertificates", func() error { _, _, e := c.Emails.CheckCertificates(ctx, "em_1"); return e },
			"POST", "/v1/emails/onboarding/smtp-imap/em_1/certificates/check", "", ""},
		{"ConfirmCertificates", func() error {
			_, _, e := c.Emails.ConfirmCertificates(ctx, "em_1", &ConfirmCertificatesParams{SMTPPin: "ab", IMAPPin: "cd"})
			return e
		}, "POST", "/v1/emails/onboarding/smtp-imap/em_1/certificates/confirm", "", `{"smtp_pin":"ab","imap_pin":"cd"}`},
		{"CreateMicrosoftConsentLink", func() error { _, _, e := c.Emails.CreateMicrosoftConsentLink(ctx, "example.com"); return e },
			"POST", "/v1/emails/grants/microsoft/consent-links", "", `{"domain":"example.com"}`},
	})
}

func TestEmailSourcesSyncDecode(t *testing.T) {
	ctx := context.Background()

	// microsoftConsentLinkResponse: a link while consent is pending.
	c := emailFixtureClient(t, 200, `{"url":"https://login.microsoftonline.com/organizations/v2.0/adminconsent?state=s","expires_at":"2026-12-20T03:00:00Z","consented":false}`, nil)
	link, _, err := c.Emails.CreateMicrosoftConsentLink(ctx, "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if link.URL == nil || link.ExpiresAt == nil || link.Consented {
		t.Fatalf("pending link = %+v", link)
	}

	// The tenant already consented: url is null and expires_at absent.
	c = emailFixtureClient(t, 200, `{"url":null,"consented":true}`, nil)
	link, _, err = c.Emails.CreateMicrosoftConsentLink(ctx, "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if link.URL != nil || link.ExpiresAt != nil || !link.Consented {
		t.Fatalf("consented link = %+v", link)
	}

	// vendorconn.PreparedLink and models.VendorMailboxPage.
	c = emailFixtureClient(t, 200, `{"session_id":"mls_1","organization_id":"org_1","workspace_id":"ws_1","expires_at":"2026-12-20T03:00:00Z"}`, nil)
	prep, _, err := c.Emails.PrepareGraphKitVendorLink(ctx, "ws_1")
	if err != nil || prep.SessionID != "mls_1" || prep.WorkspaceID != "ws_1" || prep.ExpiresAt.IsZero() {
		t.Fatalf("prepared = %+v, %v", prep, err)
	}
	c = emailFixtureClient(t, 200, `{"data":[{"id":"m1","email":"a@x.com","name":"A","domain":"x.com","provider":"google","status":"active","connected":false,"import_id":"imp_1"},`+
		`{"id":"m2","email":"b@x.com","name":"B","domain":"x.com","provider":"google","status":"active","connected":true,"via_connection":true,"email_account_id":"em_2"}],"available_non_admin":12,"available_admin":1,"next_offset":50}`, nil)
	page, _, err := c.Emails.VendorMailboxPage(ctx, "vc_1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 2 || page.Data[0].ImportID == nil || !page.Data[1].ViaConnection || page.AvailableNonAdmin != 12 || page.AvailableAdmin != 1 || page.NextOffset != 50 {
		t.Fatalf("page = %+v", page)
	}

	// A GraphKit import that is already running answers its own code.
	c = emailFixtureClient(t, 409, `{"error":"conflict","code":"mailbox_import_in_progress","message":"A selected GraphKit mailbox already has an active import."}`, nil)
	_, _, err = c.Emails.ImportVendorMailboxes(ctx, "vc_1", &VendorImportParams{MailboxIDs: []string{"m1"}, NewOnly: true})
	var apiErr *Error
	if !errors.As(err, &apiErr) || !apiErr.HasCode(ErrCodeMailboxImportInProgress) || apiErr.StatusCode != 409 {
		t.Fatalf("err = %v", err)
	}
}
