package warmbly

import (
	"context"
	"time"
)

// Agent policy modes ([AgentPolicy.Mode]).
const (
	// AgentModeLegacy keeps the permissions agents had before policies: the
	// assistant asks first, and connected tools follow their own scopes.
	AgentModeLegacy = "legacy"
	// AgentModeAssistant asks before every consequential action.
	AgentModeAssistant = "assistant"
	// AgentModeCustom runs only [AgentPolicy.Actions] without asking.
	AgentModeCustom = "custom"
	// AgentModeAutonomous runs every action without asking.
	AgentModeAutonomous = "autonomous"
)

// Action groups an [AgentPolicy] allows.
const (
	AgentActionContacts     = "contacts"
	AgentActionRecords      = "records"
	AgentActionCampaigns    = "campaigns"
	AgentActionLaunch       = "launch"
	AgentActionReplies      = "replies"
	AgentActionCompose      = "compose"
	AgentActionWarmup       = "warmup"
	AgentActionPlacement    = "placement"
	AgentActionAutomations  = "automations"
	AgentActionOptimization = "optimization"
	AgentActionPurchase     = "purchase"
	AgentActionGraphKit     = "graphkit"
)

// What calling a tool would do, in [AgentTool.Execution].
const (
	AgentExecutionAutomatic = "automatic"
	AgentExecutionApproval  = "approval"
	AgentExecutionPaused    = "paused"
	AgentExecutionBlocked   = "blocked"
)

// AgentPolicy is what the workspace's AI agents may do without asking. It is a
// ceiling: it never adds a role permission or an OAuth scope.
type AgentPolicy struct {
	// Revision is the stored version. Send back the one read; a policy saved
	// since answers 409.
	Revision int64 `json:"revision"`
	// Mode is one of the AgentMode* constants.
	Mode string `json:"mode"`
	// Paused stops every automatic action.
	Paused bool `json:"paused"`
	// Actions are the AgentAction* groups [AgentModeCustom] allows.
	Actions []string `json:"actions"`
	// Agents narrows single agents to fewer actions, keyed by
	// [AgentIdentity.ID]; an empty list allows an agent nothing.
	Agents map[string][]string `json:"agents"`
	// MonthlyMicros caps what agents may spend in a month, in millionths of a
	// dollar.
	MonthlyMicros int64 `json:"monthly_micros"`
}

// AgentIdentity is an agent [AgentPolicy.Agents] can narrow: a built-in one
// such as "remie", or "oauth:", "key:" or "agency:" with an id.
type AgentIdentity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// AgentOperation is one recent agent action that reserved budget.
type AgentOperation struct {
	ID        string `json:"id"`
	RequestID string `json:"request_id"`
	Agent     string `json:"agent"`
	Tool      string `json:"tool"`
	State     string `json:"state"`
	// ReservedMicros is what it holds of the monthly budget.
	ReservedMicros int64      `json:"reserved_micros"`
	CreatedAt      time.Time  `json:"created_at"`
	FinishedAt     *time.Time `json:"finished_at,omitempty"`
}

// AgentAutonomy is the workspace's agent policy with its recent use.
type AgentAutonomy struct {
	OrgID      string           `json:"org_id"`
	Policy     AgentPolicy      `json:"policy"`
	Identities []AgentIdentity  `json:"identities"`
	Recent     []AgentOperation `json:"recent"`
	// ReservedMicros is what agents have used of this month's budget.
	ReservedMicros int64 `json:"reserved_micros"`
}

// Autonomy reads what the workspace's AI agents may do without asking.
// Session-only; needs the manage-settings organization permission.
func (s *AssistantService) Autonomy(ctx context.Context, opts ...RequestOption) (*AgentAutonomy, *Response, error) {
	var out struct {
		Data AgentAutonomy `json:"data"`
	}
	resp, err := s.client.get(ctx, "ai/autonomy", &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out.Data, resp, nil
}

// SetAutonomy replaces the policy and returns it as stored. orgID must be the
// current workspace ([AgentAutonomy.OrgID]), and policy.Revision the revision
// it was read at. Session-only; needs the manage-settings organization
// permission.
func (s *AssistantService) SetAutonomy(ctx context.Context, orgID string, policy AgentPolicy, opts ...RequestOption) (*AgentPolicy, *Response, error) {
	body := struct {
		OrgID  string      `json:"org_id"`
		Policy AgentPolicy `json:"policy"`
	}{OrgID: orgID, Policy: policy}
	var out struct {
		Data AgentPolicy `json:"data"`
	}
	resp, err := s.client.put(ctx, "ai/autonomy", body, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out.Data, resp, nil
}
