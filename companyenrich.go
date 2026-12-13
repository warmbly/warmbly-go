package warmbly

import (
	"context"
	"encoding/json"
	"net/url"
)

// CompanyEnrichService runs research through a connected CompanyEnrich
// account: company and people lookups and searches on CompanyEnrich, and
// enrichment of an existing contact's profile.
//
// Connect CompanyEnrich first with [IntegrationService.Connect] and
// [ProviderCompanyEnrich], passing the API key as config.api_key. Every
// method takes the connection id, spends that account's credits, and answers
// 503 on an instance without CompanyEnrich.
//
// Every method takes the INTEGRATIONS scope ([PermIntegrations]) and the
// use-integrations member permission. Enriching a contact also takes
// [PermWriteContacts] and the manage-contacts permission.
type CompanyEnrichService service

// CompanyEnrich operations for [CompanyEnrichQuery.Operation]. Each maps to
// one fixed CompanyEnrich endpoint; the set may grow.
const (
	CompanyEnrichEnrichCompany           = "enrich_company"
	CompanyEnrichEnrichCompanyProperties = "enrich_company_properties"
	CompanyEnrichEnrichCompaniesBatch    = "enrich_companies_batch"
	CompanyEnrichWorkforce               = "workforce"
	CompanyEnrichSearchCompanies         = "search_companies"
	CompanyEnrichCountCompanies          = "count_companies"
	CompanyEnrichGetCompany              = "get_company"
	CompanyEnrichSimilarCompanies        = "similar_companies"
	CompanyEnrichCountSimilar            = "count_similar"
	CompanyEnrichLookupPerson            = "lookup_person"
	CompanyEnrichGetPerson               = "get_person"
	CompanyEnrichSearchPeople            = "search_people"
)

// Profile kinds for [CompanyEnrichContactParams.Kind].
const (
	CompanyEnrichKindPerson  = "person"
	CompanyEnrichKindCompany = "company"
)

// Error codes carried in [Error.Code] by CompanyEnrich calls.
const (
	ErrCodeCompanyEnrichInvalidInput    = "companyenrich_invalid_input"    // 400
	ErrCodeCompanyEnrichNotFound        = "companyenrich_not_found"        // 404
	ErrCodeCompanyEnrichContactChanged  = "companyenrich_contact_changed"  // 409
	ErrCodeCompanyEnrichNotConnected    = "companyenrich_not_connected"    // 422
	ErrCodeCompanyEnrichKeyRejected     = "companyenrich_key_rejected"     // 422
	ErrCodeCompanyEnrichForbidden       = "companyenrich_forbidden"        // 422
	ErrCodeCompanyEnrichCreditsRequired = "companyenrich_credits_required" // 422
	ErrCodeCompanyEnrichRequestRejected = "companyenrich_request_rejected" // 422
	ErrCodeCompanyEnrichInvalidResponse = "companyenrich_invalid_response" // 422
	ErrCodeCompanyEnrichSaveFailed      = "companyenrich_save_failed"      // 422
	ErrCodeCompanyEnrichRateLimited     = "companyenrich_rate_limited"     // 429
	ErrCodeCompanyEnrichUnavailable     = "companyenrich_unavailable"      // 503
)

// CompanyEnrichQuery is one CompanyEnrich request. Body and Query use
// CompanyEnrich's own field names and are passed through as given. The server
// refuses any other top-level key, and a request over 256 KiB.
type CompanyEnrichQuery struct {
	// Operation is one of the CompanyEnrich* operation constants.
	Operation string         `json:"operation"`
	Body      map[string]any `json:"body,omitempty"`
	Query     map[string]any `json:"query,omitempty"`
}

// CompanyEnrichResult is CompanyEnrich's complete answer. Large integers
// arrive as strings so identifiers keep every digit.
type CompanyEnrichResult struct {
	// Data is the provider payload, undecoded.
	Data json.RawMessage `json:"data"`
	// CreditsConsumed is nil when CompanyEnrich did not say.
	CreditsConsumed *float64 `json:"credits_consumed,omitempty"`
}

// CompanyEnrichContactParams enriches one existing contact. The lookup always
// uses the contact's own address or company, never anything in the request.
type CompanyEnrichContactParams struct {
	ContactID string `json:"contact_id"`
	// Kind is [CompanyEnrichKindPerson] or [CompanyEnrichKindCompany].
	Kind string `json:"kind"`
	// Overwrite replaces fields that already hold a value; otherwise only
	// empty fields are filled.
	Overwrite bool `json:"overwrite"`
}

// CompanyEnrichContactResult is the provider answer, the contact as saved,
// and exactly which profile fields changed. Addresses, consent, verification
// and campaign enrollment are never changed.
type CompanyEnrichContactResult struct {
	CompanyEnrichResult
	Contact       *Contact `json:"contact"`
	UpdatedFields []string `json:"updated_fields"`
}

func companyEnrichPath(id, op string) string {
	return "integrations/companyenrich/" + url.PathEscape(id) + "/" + op
}

// Query runs one CompanyEnrich operation through the connection's key and
// returns the provider's answer.
//
// Scope: PermIntegrations; the member needs the use-integrations permission.
func (s *CompanyEnrichService) Query(ctx context.Context, connectionID string, query *CompanyEnrichQuery, opts ...RequestOption) (*CompanyEnrichResult, *Response, error) {
	if query == nil {
		query = &CompanyEnrichQuery{}
	}
	return send[CompanyEnrichResult](ctx, s.client.post, companyEnrichPath(connectionID, "query"), query, opts)
}

// EnrichContact looks a contact up on CompanyEnrich and saves the profile
// fields it finds (name, company and custom fields). A contact edited while
// the lookup ran fails with [ErrCodeCompanyEnrichContactChanged].
//
// Scope: PermIntegrations and PermWriteContacts; the member needs the
// use-integrations and manage-contacts permissions.
func (s *CompanyEnrichService) EnrichContact(ctx context.Context, connectionID string, params *CompanyEnrichContactParams, opts ...RequestOption) (*CompanyEnrichContactResult, *Response, error) {
	if params == nil {
		params = &CompanyEnrichContactParams{}
	}
	return send[CompanyEnrichContactResult](ctx, s.client.post, companyEnrichPath(connectionID, "enrich-contact"), params, opts)
}
