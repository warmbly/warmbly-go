package warmbly

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func TestCompanyEnrichRouting(t *testing.T) {
	var got recordedRequest
	c := routingClient(t, &got)
	ctx := context.Background()

	runExactCases(t, &got, []exactCase{
		{"Query", func() error {
			_, _, e := c.CompanyEnrich.Query(ctx, "conn_1", &CompanyEnrichQuery{
				Operation: CompanyEnrichEnrichCompany,
				Query:     map[string]any{"domain": "acme.com"},
			})
			return e
		}, "POST", "/v1/integrations/companyenrich/conn_1/query", "", `{"operation":"enrich_company","query":{"domain":"acme.com"}}`},
		{"Query body", func() error {
			_, _, e := c.CompanyEnrich.Query(ctx, "conn_1", &CompanyEnrichQuery{
				Operation: CompanyEnrichSearchPeople,
				Body:      map[string]any{"pageSize": 10},
			})
			return e
		}, "POST", "/v1/integrations/companyenrich/conn_1/query", "", `{"operation":"search_people","body":{"pageSize":10}}`},
		{"Query nil", func() error { _, _, e := c.CompanyEnrich.Query(ctx, "conn_1", nil); return e },
			"POST", "/v1/integrations/companyenrich/conn_1/query", "", `{"operation":""}`},
		{"EnrichContact", func() error {
			_, _, e := c.CompanyEnrich.EnrichContact(ctx, "conn_1", &CompanyEnrichContactParams{ContactID: "ct_1", Kind: CompanyEnrichKindPerson})
			return e
		}, "POST", "/v1/integrations/companyenrich/conn_1/enrich-contact", "", `{"contact_id":"ct_1","kind":"person","overwrite":false}`},
	})
}

func TestCompanyEnrichDecode(t *testing.T) {
	c := emailFixtureClient(t, http.StatusOK, `{"data": {"id": "9007199254740993", "name": "Acme", "domain": "acme.com"}, "credits_consumed": 1}`, nil)
	res, _, err := c.CompanyEnrich.Query(context.Background(), "conn_1", &CompanyEnrichQuery{Operation: CompanyEnrichGetCompany})
	if err != nil {
		t.Fatal(err)
	}
	var company struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(res.Data, &company); err != nil || company.ID != "9007199254740993" {
		t.Errorf("data = %s (%v)", res.Data, err)
	}
	if res.CreditsConsumed == nil || *res.CreditsConsumed != 1 {
		t.Errorf("credits = %v", res.CreditsConsumed)
	}

	c = emailFixtureClient(t, http.StatusOK, `{"data": {"name": "Ada"}, "contact": {"id": "ct_1", "email": "ada@acme.com",
		"first_name": "Ada", "custom_fields": {"title": "CTO"}}, "updated_fields": ["first_name", "custom_fields.title"]}`, nil)
	out, _, err := c.CompanyEnrich.EnrichContact(context.Background(), "conn_1", &CompanyEnrichContactParams{ContactID: "ct_1", Kind: CompanyEnrichKindPerson, Overwrite: true})
	if err != nil {
		t.Fatal(err)
	}
	if out.Contact == nil || out.Contact.ID != "ct_1" || len(out.UpdatedFields) != 2 || out.CreditsConsumed != nil || len(out.Data) == 0 {
		t.Errorf("result = %+v", out)
	}
}

func TestCompanyEnrichErrors(t *testing.T) {
	c := emailFixtureClient(t, http.StatusConflict, `{"error": "Conflict", "message": "The contact changed while it was being enriched.", "code": "companyenrich_contact_changed"}`, nil)
	_, _, err := c.CompanyEnrich.EnrichContact(context.Background(), "conn_1", &CompanyEnrichContactParams{ContactID: "ct_1", Kind: CompanyEnrichKindCompany})
	var apiErr *Error
	if !errors.As(err, &apiErr) || !apiErr.HasCode(ErrCodeCompanyEnrichContactChanged) || !errors.Is(err, ErrConflict) {
		t.Errorf("err = %v", err)
	}
}
