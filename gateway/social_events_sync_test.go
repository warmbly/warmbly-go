package gateway

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSocialEventsDecode(t *testing.T) {
	// The server publishes pubsub.SocialEvent: a BaseEvent plus org_id and optional ids, status and direction.
	raw := `{"event_type":"SOCIAL_ACTION_UPDATED","user_id":"00000000-0000-0000-0000-000000000000","timestamp":"2026-12-04T10:00:00Z","org_id":"o","channel":"linkedin","account_id":"a","campaign_id":"c","contact_id":"ct","action_type":"invite","status":"sent","seq":3}`
	var se SocialEvent
	if err := (&Event{Type: EventSocialActionUpdated, Raw: json.RawMessage(raw)}).Into(&se); err != nil {
		t.Fatal(err)
	}
	if se.OrgID != "o" || se.Channel != "linkedin" || se.AccountID != "a" || se.CampaignID != "c" || se.ContactID != "ct" ||
		se.ActionType != "invite" || se.Status != "sent" || se.Seq != 3 || se.EventType != EventSocialActionUpdated {
		t.Fatalf("social event = %+v", se)
	}
	var msg SocialEvent
	if err := (&Event{Type: EventSocialMessage, Raw: json.RawMessage(`{"event_type":"SOCIAL_MESSAGE","org_id":"o","channel":"whatsapp","account_id":"a","conversation_id":"cv","direction":"inbound","status":"delivered"}`)}).Into(&msg); err != nil ||
		msg.ConversationID != "cv" || msg.Direction != "inbound" {
		t.Fatalf("message event = %+v, %v", msg, err)
	}
	var imp SocialEvent
	if err := (&Event{Type: EventSocialImportUpdated, Raw: json.RawMessage(`{"event_type":"SOCIAL_IMPORT_UPDATED","org_id":"o","import_id":"i","status":"running"}`)}).Into(&imp); err != nil || imp.ImportID != "i" || imp.Status != "running" {
		t.Fatalf("import event = %+v, %v", imp, err)
	}
	var conn SocialEvent
	if err := (&Event{Type: EventSocialConnectionUpdated, Raw: json.RawMessage(`{"event_type":"SOCIAL_CONNECTION_UPDATED","org_id":"o","session_id":"s","status":"checkpoint"}`)}).Into(&conn); err != nil || conn.SessionID != "s" {
		t.Fatalf("connection event = %+v, %v", conn, err)
	}

	names := map[EventName]string{
		EventSocialAccountUpdated:    "SOCIAL_ACCOUNT_UPDATED",
		EventSocialConnectionUpdated: "SOCIAL_CONNECTION_UPDATED",
		EventSocialLinkUpdated:       "SOCIAL_LINK_UPDATED",
		EventSocialMessage:           "SOCIAL_MESSAGE",
		EventSocialImportUpdated:     "SOCIAL_IMPORT_UPDATED",
		EventSocialActionUpdated:     "SOCIAL_ACTION_UPDATED",
	}
	for name, want := range names {
		if name != want {
			t.Errorf("wire name %q, want %q", name, want)
		}
		if !strings.Contains(name, IntentSocial) {
			t.Errorf("%s not covered by IntentSocial", name)
		}
	}
	if IntentSocial != "SOCIAL_" {
		t.Fatalf("IntentSocial = %q", IntentSocial)
	}
	for _, name := range []EventName{EventCampaignUpdated, EventEmailSent, EventAccountConnected, EventStoreOrderUpdated, EventCRMSynced, EventContactImportProgress} {
		if strings.Contains(name, IntentSocial) {
			t.Errorf("IntentSocial also matches %s", name)
		}
	}
	// Documented overlaps of the substring match.
	if !strings.Contains(EventSocialAccountUpdated, IntentAccount) || !strings.Contains(EventSocialImportUpdated, IntentImport) {
		t.Error("the documented ACCOUNT and IMPORT overlaps no longer hold")
	}
}
