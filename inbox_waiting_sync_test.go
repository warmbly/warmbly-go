package warmbly

import (
	"context"
	"strings"
	"testing"
)

// Server 26f5d74: the Unibox waiting filter, sort and read state, agent drafts
// per thread, strict thread labels and the contact email peek
// (internal/api/handler/unibox.go, ai_inbox_agent.go, contact_detail.go).
func TestInboxWaitingSyncRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()
	yes, no := true, false

	runExactCases(t, &got, []exactCase{
		{"List oldest unread", func() error {
			_, e := c.Unibox.List(ctx, &UniboxListParams{Sort: UniboxSortOldest, ReadState: UniboxReadStateUnread})
			return e
		}, "GET", "/v1/unibox", "read_state=unread&sort=oldest", ""},
		{"List Unseen true keeps the legacy key", func() error { _, e := c.Unibox.List(ctx, &UniboxListParams{Unseen: &yes}); return e },
			"GET", "/v1/unibox", "unseen=true", ""},
		{"List Unseen false asks for read threads", func() error { _, e := c.Unibox.List(ctx, &UniboxListParams{Unseen: &no}); return e },
			"GET", "/v1/unibox", "read_state=read", ""},
		{"List waiting filter", func() error { _, e := c.Unibox.List(ctx, &UniboxListParams{WaitingOnMe: &yes}); return e },
			"GET", "/v1/unibox", "waiting_on_me=true", ""},
		{"ListWaitingOnMe", func() error {
			_, e := c.Unibox.ListWaitingOnMe(ctx, &UniboxListParams{WaitingOnMe: &no, EmailID: "em_1"})
			return e
		}, "GET", "/v1/unibox/waiting-on-me", "email_id=em_1", ""},
		{"ThreadAgentDrafts", func() error { _, _, e := c.Unibox.ThreadAgentDrafts(ctx, "t1"); return e },
			"GET", "/v1/unibox/agent-drafts", "thread_id=t1", ""},
		{"SetThreadLabels nil clears", func() error { _, _, e := c.Unibox.SetThreadLabels(ctx, "t1", nil); return e },
			"PUT", "/v1/unibox/thread/labels", "", `{"thread_id":"t1","category_ids":[]}`},
		{"Contact Email", func() error { _, _, e := c.Contacts.Email(ctx, "k1", "task_1"); return e },
			"GET", "/v1/contacts/k1/emails/task_1", "", ""},
	})
}

func TestInboxWaitingSyncDecode(t *testing.T) {
	ctx := context.Background()
	// models.EmailMessageStoreDataPreview with an agent skip reason.
	c := emailFixtureClient(t, 200, `{"data":[{"id":"m1","email_id":"em_1","thread_id":"t1","from_addr":["a@x.com"],"to_addr":["b@y.com"],"subject":"Hi","snippet":"..",`+
		`"internal_date":"2026-12-19T10:00:00Z","seen":false,"message_count":2,"has_unread":true,"ai_draft_skip_reason":"out_of_office"}],"pagination":{"has_more":false}}`, nil)
	page, err := c.Unibox.ListWaitingOnMe(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 || page.Data[0].AIDraftSkipReason == nil || *page.Data[0].AIDraftSkipReason != "out_of_office" {
		t.Fatalf("page = %+v", page.Data)
	}

	// models.EmailMessage as GET /contacts/:id/emails/:task_id writes it (bare).
	c = emailFixtureClient(t, 200, `{"id":"m1","email_id":"em_1","folder":"sent","thread_id":"t1","from":["a@x.com"],"to":["b@y.com"],"subject":"Intro",`+
		`"date":"2026-12-19T10:00:00Z","internal_date":"2026-12-19T10:00:00Z","body_plain":"Hello","body_html":"<p>Hello</p>","body_truncated":false}`, nil)
	msg, _, err := c.Contacts.Email(ctx, "k1", "task_1")
	if err != nil {
		t.Fatal(err)
	}
	if msg.ID != "m1" || msg.Subject != "Intro" || !strings.Contains(msg.BodyHTML, "Hello") {
		t.Fatalf("msg = %+v", msg)
	}
}
