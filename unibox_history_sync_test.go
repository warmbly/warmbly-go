package warmbly

import (
	"context"
	"testing"
	"time"
)

// Server 3810a99: quoted replies, reply history, forwards and reviewed draft
// approvals (internal/api/handler/unibox.go, ai_inbox_agent.go).
func TestUniboxHistorySyncRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()
	until := time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)

	runExactCases(t, &got, []exactCase{
		{"List by campaign", func() error { _, e := c.Unibox.List(ctx, &UniboxListParams{CampaignID: "c1"}); return e },
			"GET", "/v1/unibox", "campaign_id=c1", ""},
		{"Peek", func() error { _, _, e := c.Unibox.Peek(ctx, "m1"); return e },
			"GET", "/v1/unibox/m1", "mark_seen=false", ""},
		{"ReplyHistory", func() error { _, _, e := c.Unibox.ReplyHistory(ctx, "m1"); return e },
			"GET", "/v1/unibox/m1/reply-history", "", ""},
		{"Reply quoting", func() error {
			_, _, e := c.Unibox.Reply(ctx, &UniboxReplyParams{EmailAccountID: "a1", To: []string{"b@b.co"}, Subject: "Re: Hi", ThreadID: "t1", QuoteMessageID: "m1", QuoteHistoryIDs: []string{"m0"}})
			return e
		}, "POST", "/v1/unibox/reply", "", `{"email_account_id":"a1","to":["b@b.co"],"subject":"Re: Hi","thread_id":"t1","quote_message_id":"m1","quote_history_ids":["m0"]}`},
		{"Reply forwarding", func() error {
			_, _, e := c.Unibox.Reply(ctx, &UniboxReplyParams{EmailAccountID: "a1", To: []string{"b@b.co"}, Subject: "Fwd: Hi", ForwardMessageID: "m1"})
			return e
		}, "POST", "/v1/unibox/reply", "", `{"email_account_id":"a1","to":["b@b.co"],"subject":"Fwd: Hi","forward_message_id":"m1"}`},
		{"ApproveReviewedAgentDraft without a subject", func() error { _, _, e := c.Unibox.ApproveReviewedAgentDraft(ctx, "d1", "Thanks", ""); return e },
			"POST", "/v1/unibox/agent-drafts/d1/approve", "", `{"body":"Thanks","expected_subject":""}`},
		{"MarkThreadsSeen", func() error { _, e := c.Unibox.MarkThreadsSeen(ctx, []string{"t1"}, true); return e },
			"PATCH", "/v1/unibox/seen", "", `{"thread_ids":["t1"],"seen":true}`},
		{"SnoozeMany", func() error { _, _, e := c.Unibox.SnoozeMany(ctx, []string{"t1", "t2"}, until); return e },
			"POST", "/v1/unibox/snooze", "", `{"thread_ids":["t1","t2"],"snoozed_until":"2026-12-28T08:00:00Z"}`},
	})
}

func TestUniboxHistorySyncDecode(t *testing.T) {
	ctx := context.Background()

	c := emailFixtureClient(t, 200, `{"messages":[{"id":"m0","from":"Bo <b@b.co>","date":"2026-12-20T09:00:00Z","body_plain":"Hello"}],"notice":"limited"}`, nil)
	h, _, err := c.Unibox.ReplyHistory(ctx, "m1")
	if err != nil || h.Messages[0].BodyPlain != "Hello" || h.Notice != "limited" {
		t.Fatalf("ReplyHistory = %+v, %v", h, err)
	}

	// A thread row of models.EmailMessageStoreDataPreview.
	c = emailFixtureClient(t, 200, `{"data":[{"id":"m1","thread_id":"t1","from_addr":["b@b.co"],"to_addr":["a@acme.com"],"answers_mailbox_id":"a2","sent_copy":true,
		"message_id":"<x@b.co>","reply_parent_id":"m0","cc":["c@b.co"],"reply_to":["d@b.co"],"exclude_from_reply":true}],"pagination":{"has_more":false}}`, nil)
	page, err := c.Unibox.Thread(ctx, "t1", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if m := page.Data[0]; *m.AnswersMailboxID != "a2" || !*m.SentCopy || *m.ReplyParentID != "m0" || m.MessageID != "<x@b.co>" || m.CC[0] != "c@b.co" || m.ReplyTo[0] != "d@b.co" || !m.ExcludeFromReply {
		t.Errorf("thread row = %+v", m)
	}

	// CreateUniboxSnooze answers one conversation bare and several wrapped.
	c = emailFixtureClient(t, 200, `{"id":"z1","thread_id":"t1","snoozed_until":"2026-12-28T08:00:00Z"}`, nil)
	if s, _, err := c.Unibox.SnoozeMany(ctx, []string{"t1"}, time.Now()); err != nil || len(s) != 1 || s[0].ThreadID != "t1" {
		t.Errorf("SnoozeMany one = %+v, %v", s, err)
	}
	c = emailFixtureClient(t, 200, `{"data":[{"id":"z1","thread_id":"t1"},{"id":"z2","thread_id":"t2"}]}`, nil)
	if s, _, err := c.Unibox.SnoozeMany(ctx, []string{"t1", "t2"}, time.Now()); err != nil || len(s) != 2 {
		t.Errorf("SnoozeMany two = %+v, %v", s, err)
	}
}
