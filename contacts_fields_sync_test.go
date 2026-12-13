package warmbly

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestContactCustomFieldsWithFilterTypes(t *testing.T) {
	var got recordedRequest
	c := emailFixtureClient(t, http.StatusOK, `{"data": ["industry", "title"], "filter_types": ["equal", "contains", "starts_with", "ends_with"]}`, &got)
	out, _, err := c.Contacts.CustomFieldsWithFilterTypes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.method != "GET" || got.path != "/v1/contacts/custom-fields" {
		t.Errorf("request = %+v", got)
	}
	if len(out.Keys) != 2 || len(out.FilterTypes) != 4 || out.FilterTypes[1] != FilterContains {
		t.Errorf("fields = %+v", out)
	}

	// The plain key list still decodes the same response.
	keys, _, err := c.Contacts.CustomFields(context.Background())
	if err != nil || len(keys) != 2 {
		t.Errorf("keys = %v, %v", keys, err)
	}

	// An older server sends no filter_types and may send null keys.
	c = emailFixtureClient(t, http.StatusOK, `{"data": null}`, nil)
	out, _, err = c.Contacts.CustomFieldsWithFilterTypes(context.Background())
	if err != nil || out.Keys == nil || len(out.Keys) != 0 || out.FilterTypes != nil {
		t.Errorf("old server = %+v, %v", out, err)
	}
}

func TestContactNegatedFilterEncodes(t *testing.T) {
	b, err := json.Marshal(ContactFieldFilter{Name: "industry", Value: "retail", Type: FilterNotEqual})
	if err != nil || string(b) != `{"name":"industry","value":"retail","type":"not_equal"}` {
		t.Errorf("filter = %s, %v", b, err)
	}
}

func TestEmailExternalWarmup(t *testing.T) {
	var e Email
	if err := json.Unmarshal([]byte(`{"id": "acc_1", "email": "ana@acme.io", "external_warmup": true}`), &e); err != nil || !e.ExternalWarmup {
		t.Errorf("email = %+v, %v", e, err)
	}
	b, err := json.Marshal(EmailUpdateParams{ExternalWarmup: Bool(true)})
	if err != nil || string(b) != `{"external_warmup":true}` {
		t.Errorf("update = %s, %v", b, err)
	}
}

func TestMailboxImportViewLayout(t *testing.T) {
	var got recordedRequest
	c := agentToolServer(t, http.StatusOK, `{"preferences": {"view": "mailbox_import", "columns": [],
		"layout": {"warmup": true, "warmup_start": 5, "warmup_max": 40}, "updated_at": "2026-12-13T02:00:00Z"}}`, &got)
	layout, _ := json.Marshal(MailboxImportViewLayout{Warmup: Bool(true), WarmupStart: Int(5), WarmupMax: Int(40)})
	prefs, _, err := c.Auth.SaveViewPreferences(context.Background(), ViewMailboxImport, &ViewPreferencesParams{Layout: layout})
	if err != nil {
		t.Fatal(err)
	}
	checkRequest(t, got, "PUT", "/v1/me/views/mailbox_import", "", `{"layout":{"warmup":true,"warmup_start":5,"warmup_max":40}}`)
	var back MailboxImportViewLayout
	if err := json.Unmarshal(prefs.Layout, &back); err != nil || back.WarmupMax == nil || *back.WarmupMax != 40 || back.WarmupIncrease != nil {
		t.Errorf("layout = %+v, %v", back, err)
	}
}
