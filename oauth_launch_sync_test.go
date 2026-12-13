package warmbly

import (
	"context"
	"net/http"
	"net/url"
	"testing"
)

func TestOAuthLaunchRevokes(t *testing.T) {
	var got recordedRequest
	c := agentToolServer(t, http.StatusOK, `{"launch_campaigns": false}`, &got)

	if _, err := c.OAuthApps.RevokeAuthorizedAppLaunch(context.Background(), "app_1"); err != nil {
		t.Fatalf("RevokeAuthorizedAppLaunch: %v", err)
	}
	checkRequest(t, got, "DELETE", "/v1/oauth/authorized-apps/app_1/launch", "", "")

	if _, err := c.OAuthApps.RevokeWorkspaceAuthorizationLaunch(context.Background(), "app_1", "usr_1"); err != nil {
		t.Fatalf("RevokeWorkspaceAuthorizationLaunch: %v", err)
	}
	checkRequest(t, got, "DELETE", "/v1/oauth/workspace-authorizations/app_1/members/usr_1/launch", "", "")
}

func TestOAuthLaunchFieldsDecode(t *testing.T) {
	ctx := context.Background()

	c := agentToolServer(t, http.StatusOK, `{"authorized_apps": [{"application_id": "app_1", "name": "Agent", "scopes": 6,
		"authorized_at": "2026-12-01T10:00:00Z", "self_registered": true, "launch_campaigns": true}]}`, nil)
	apps, _, err := c.OAuthApps.AuthorizedApps(ctx)
	if err != nil || len(apps) != 1 || !apps[0].SelfRegistered || !apps[0].LaunchCampaigns {
		t.Errorf("apps = %+v, %v", apps, err)
	}

	c = agentToolServer(t, http.StatusOK, `{"authorizations": [{"application_id": "app_1", "name": "Agent", "user_id": "usr_1",
		"user_email": "sam@acme.test", "user_name": "Sam", "scopes": 6, "authorized_at": "2026-12-01T10:00:00Z", "launch_campaigns": true}]}`, nil)
	auths, _, err := c.OAuthApps.WorkspaceAuthorizations(ctx)
	if err != nil || len(auths) != 1 || !auths[0].LaunchCampaigns {
		t.Errorf("authorizations = %+v, %v", auths, err)
	}

	c = agentToolServer(t, http.StatusOK, `{"client_id": "cl_1", "name": "Agent", "description": "", "logo_url": "", "website_url": "",
		"redirect_uri": "http://127.0.0.1:8080/cb", "scopes": ["read_campaigns"], "withheld_scopes": ["api_keys"], "state": "s",
		"organization_name": "Acme", "verified": false, "self_registered": true, "launch_campaigns": {"allowed": true, "default": false}}`, nil)
	info, _, err := c.OAuthApps.AuthorizeDetails(ctx, url.Values{"client_id": {"cl_1"}})
	if err != nil {
		t.Fatal(err)
	}
	if info.OrganizationName != "Acme" || len(info.WithheldScopes) != 1 || !info.SelfRegistered || info.LaunchCampaigns == nil ||
		!info.LaunchCampaigns.Allowed || info.LaunchCampaigns.Default {
		t.Errorf("consent = %+v", info)
	}

	var got recordedRequest
	c = agentToolServer(t, http.StatusOK, `{"redirect_url": "http://127.0.0.1:8080/cb?code=c"}`, &got)
	_, _, err = c.OAuthApps.Authorize(ctx, &AuthorizeParams{ResponseType: "code", ClientID: "cl_1", RedirectURI: "http://127.0.0.1:8080/cb",
		Scope: "read_campaigns", State: "s", LaunchCampaigns: Bool(false)})
	if err != nil {
		t.Fatal(err)
	}
	checkRequest(t, got, "POST", "/v1/oauth/authorize", "",
		`{"response_type":"code","client_id":"cl_1","redirect_uri":"http://127.0.0.1:8080/cb","scope":"read_campaigns","state":"s","launch_campaigns":false}`)
}
