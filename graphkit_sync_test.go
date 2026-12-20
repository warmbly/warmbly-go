package warmbly

import (
	"context"
	"testing"
)

// Server 26f5d74: the workspace GraphKit connection and social-only links
// (internal/api/handler/graphkit_workspace.go).
func TestGraphKitSyncRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()

	runExactCases(t, &got, []exactCase{
		{"GraphKitConnection", func() error { _, _, e := c.Social.GraphKitConnection(ctx); return e },
			"GET", "/v1/graphkit/connection", "", ""},
		{"StartGraphKitLink", func() error { _, _, e := c.Social.StartGraphKitLink(ctx); return e },
			"POST", "/v1/graphkit/social-link", "", ""},
		{"CompleteGraphKitLink", func() error { _, _, e := c.Social.CompleteGraphKitLink(ctx, "ch_1", "code_1"); return e },
			"POST", "/v1/graphkit/social-link/complete", "", `{"challenge":"ch_1","code":"code_1"}`},
	})
}

func TestGraphKitSyncDecode(t *testing.T) {
	ctx := context.Background()
	// handler.graphKitConnection for a member who cannot connect.
	c := emailFixtureClient(t, 200, `{"connected":true,"connected_at":"2026-12-01T00:00:00Z","workspace_id":"ws_1","workspace_name":"Acme","tools":false,"social":true,`+
		`"mailboxes":true,"can_link_social":true,"can_link_mailboxes":true,"can_connect":false,"can_link_social_only":false,"social_only":false,"reason":"other_member"}`, nil)
	conn, _, err := c.Social.GraphKitConnection(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !conn.Connected || conn.ConnectedAt == nil || conn.WorkspaceName != "Acme" || conn.Tools || !conn.Social || conn.CanConnect || conn.Reason != GraphKitReasonOtherMember {
		t.Fatalf("conn = %+v", conn)
	}

	// An unknown reason still decodes.
	c = emailFixtureClient(t, 200, `{"connected":false,"tools":false,"social":false,"mailboxes":false,"can_link_social":false,"can_link_mailboxes":false,"can_connect":false,"can_link_social_only":false,"social_only":false,"reason":"something_new"}`, nil)
	if conn, _, err = c.Social.GraphKitConnection(ctx); err != nil || conn.Reason != "something_new" {
		t.Fatalf("conn = %+v, %v", conn, err)
	}

	// social.Status answered from the stored copy.
	c = emailFixtureClient(t, 200, `{"available":true,"mode":"linked","linked_workspace":null,"linked_at":null,"can_buy":false,"buy_blocked_reason":null,`+
		`"price":{"monthly_micros":0},"acknowledgement_version":"","accounts":0,"metered":false,"stale":true}`, nil)
	st, _, err := c.Social.CompleteGraphKitLink(ctx, "ch_1", "code_1")
	if err != nil || !st.Stale {
		t.Fatalf("status = %+v, %v", st, err)
	}
}
