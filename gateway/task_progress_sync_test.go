package gateway

import (
	"encoding/json"
	"testing"
)

func TestTaskProgressDeferredStatus(t *testing.T) {
	// The server publishes pubsub.TaskProgressEvent; deferred is a send held back before it left.
	raw := `{"event_type":"TASK_PROGRESS","timestamp":"2026-12-13T02:00:00Z","org_id":"o","campaign_id":"c","task_id":"t","status":"deferred",
		"contact_id":"ct","contact_email":"ada@acme.test","contact_name":"Ada","step_id":"s","step_name":"Intro","step_index":0,
		"progress":10,"total_contacts":5,"total_emails":10,"processed_count":1}`
	var ev TaskProgressEvent
	if err := (&Event{Type: EventTaskProgress, Raw: json.RawMessage(raw)}).Into(&ev); err != nil {
		t.Fatal(err)
	}
	if ev.Status != TaskStatusDeferred || ev.CampaignID != "c" || ev.TotalEmails != 10 {
		t.Errorf("event = %+v", ev)
	}
	// A status the SDK does not name still decodes.
	if err := (&Event{Type: EventTaskProgress, Raw: json.RawMessage(`{"event_type":"TASK_PROGRESS","status":"paused_by_window"}`)}).Into(&ev); err != nil || ev.Status != "paused_by_window" {
		t.Errorf("unknown status = %+v, %v", ev, err)
	}
}
