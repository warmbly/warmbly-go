package warmbly

import (
	"context"
	"time"
)

// SignupAcquisition is where a signup came from: the page it landed on, the
// site that referred it and its campaign tags.
type SignupAcquisition struct {
	LandingPath  string `json:"landing_path,omitempty"`
	ReferrerHost string `json:"referrer_host,omitempty"`
	UTMSource    string `json:"utm_source,omitempty"`
	UTMMedium    string `json:"utm_medium,omitempty"`
	UTMCampaign  string `json:"utm_campaign,omitempty"`
	UTMTerm      string `json:"utm_term,omitempty"`
	UTMContent   string `json:"utm_content,omitempty"`
}

// DeploymentBrand is what a deployment calls itself and where it points
// people.
type DeploymentBrand struct {
	Name         string `json:"name"`
	WebsiteURL   string `json:"website_url,omitempty"`
	WebsiteLabel string `json:"website_label,omitempty"`
	TermsURL     string `json:"terms_url,omitempty"`
	PrivacyURL   string `json:"privacy_url,omitempty"`
	SupportEmail string `json:"support_email,omitempty"`
}

// EmailSignInParams asks for a sign-in email.
type EmailSignInParams struct {
	Email string `json:"email"`
	// Turnstile is the captcha token, needed when [AuthConfig.Captcha] is on.
	Turnstile string `json:"turnstile,omitempty"`
	// Invite and Acquisition apply only if an account is created; see
	// [LoginParams].
	Invite      string             `json:"invite,omitempty"`
	Acquisition *SignupAcquisition `json:"acquisition,omitempty"`
}

// EmailSignIn is a sign-in email on its way.
type EmailSignIn struct {
	// ID names the attempt in the emailed link, so the browser that asked can
	// match the two.
	ID string `json:"id"`
	// Session is the handle for [AuthService.VerifyEmailSignIn]. Keep it on the
	// device that asked: the link's secret is worth nothing without it.
	Session   string    `json:"session"`
	ExpiresAt time.Time `json:"expires_at"`
}

// EmailSignInVerifyParams finishes an email sign-in with either the code or
// the link's secret.
type EmailSignInVerifyParams struct {
	// Session is [EmailSignIn.Session].
	Session string `json:"session"`
	// Code is the 6-digit code; Secret is the one in the link's fragment.
	Code   string `json:"code,omitempty"`
	Secret string `json:"secret,omitempty"`
	// Create opens an account when the address has none. Without it the call
	// fails with [ErrCodeNoAccount], and the same code or secret can be sent
	// again with Create set.
	Create bool `json:"create,omitempty"`
}

// EmailSignInResult is a completed email sign-in: tokens, or a two-factor
// challenge for [AuthService.VerifyTwoFA].
type EmailSignInResult struct {
	AuthStep
	// Created is true when an account was opened.
	Created bool `json:"created"`
}

// StartEmailSignIn emails a link and a 6-digit code that sign the address's
// owner in. It answers the same whether or not the address has an account, and
// needs no credentials. A deployment with [AuthConfig.EmailSignIn] off answers
// 403 [ErrCodeEmailSignInDisabled].
func (s *AuthService) StartEmailSignIn(ctx context.Context, params *EmailSignInParams, opts ...RequestOption) (*EmailSignIn, *Response, error) {
	return send[EmailSignIn](ctx, s.client.post, "auth/email/start", params, opts)
}

// VerifyEmailSignIn finishes [AuthService.StartEmailSignIn]. An attempt signs
// in once and lasts ten minutes. It needs no credentials.
func (s *AuthService) VerifyEmailSignIn(ctx context.Context, params *EmailSignInVerifyParams, opts ...RequestOption) (*EmailSignInResult, *Response, error) {
	return send[EmailSignInResult](ctx, s.client.post, "auth/email/verify", params, opts)
}

// AgentSignInParams starts a sign-in for an AI agent working for the person at
// Email. ClientName names the key, "AI agent" by default.
type AgentSignInParams struct {
	Email string `json:"email"`
	// CLIAuthStartParams.Scopes is what the approval link asks for. A key from
	// the emailed code holds only those in [PermAgentSignIn], which is also
	// the default.
	CLIAuthStartParams
}

// AgentSignIn is an open agent sign-in. The person finishes it either by
// reading the emailed code to the agent ([AuthService.VerifyAgentSignIn]) or by
// approving in the browser, as for [AuthService.StartCLIAuth].
type AgentSignIn struct {
	CLIAuthHandshake
	// Session goes with the emailed code. Keep it and DeviceCode private.
	Session   string    `json:"session"`
	ExpiresAt time.Time `json:"expires_at"`
}

// AgentSignInVerifyParams finishes an agent sign-in with the emailed code.
type AgentSignInVerifyParams struct {
	Session    string `json:"session"`
	DeviceCode string `json:"device_code"`
	// Code is the 6-digit code the person read out.
	Code string `json:"code"`
}

// AgentSignInResult carries the new account's API key in Token, shown once.
type AgentSignInResult struct {
	CLIAuthPoll
	// Created is true when an account was opened.
	Created bool `json:"created"`
}

// StartAgentSignIn emails a code to the person an AI agent works for and opens
// the browser approval that finishes the same sign-in. It needs no
// credentials, is refused with 429 [ErrCodeAgentSignInLimit] past its limits,
// and needs [AuthConfig.EmailSignIn].
func (s *AuthService) StartAgentSignIn(ctx context.Context, params *AgentSignInParams, opts ...RequestOption) (*AgentSignIn, *Response, error) {
	return send[AgentSignIn](ctx, s.client.post, "auth/agent/start", params, opts)
}

// VerifyAgentSignIn opens an account for an address that has none and returns
// its API key. An address that already has an account answers 409
// [ErrCodeAgentApprovalRequired]: its owner opens
// [CLIAuthHandshake.VerificationURIComplete] while the agent waits with
// [AuthService.WaitForCLIAuth]. A wrong code answers 400
// [ErrCodeAgentCodeInvalid] and can be tried again.
func (s *AuthService) VerifyAgentSignIn(ctx context.Context, params *AgentSignInVerifyParams, opts ...RequestOption) (*AgentSignInResult, *Response, error) {
	return send[AgentSignInResult](ctx, s.client.post, "auth/agent/verify", params, opts)
}
