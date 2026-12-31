package api_integrations

// ListResponse is the response for ListV1.
type ListResponse struct {
	TotalCount int                      `json:"totalCount"`
	Results    []ResourceApiIntegration `json:"results"`
}

// ResourceApiIntegration represents an API integration resource.
type ResourceApiIntegration struct {
	ID                         int      `json:"id"`
	AuthorizationScopes        []string `json:"authorizationScopes"`
	DisplayName                string   `json:"displayName"`
	Enabled                    bool     `json:"enabled"`
	AccessTokenLifetimeSeconds int      `json:"accessTokenLifetimeSeconds,omitempty"` // optional
	AppType                    string   `json:"appType"`
	ClientID                   string   `json:"clientId"`
}

// RequestApiIntegration represents the request body for creating/updating an API integration.
type RequestApiIntegration struct {
	AuthorizationScopes []string `json:"authorizationScopes"`
	DisplayName         string   `json:"displayName,omitempty"`
	// Nil leaves it out, which Jamf Pro documents as true.
	Enabled                    *bool  `json:"enabled,omitempty"`
	AccessTokenLifetimeSeconds int    `json:"accessTokenLifetimeSeconds,omitempty"`
	AppType                    string `json:"appType,omitempty"`
}

// ResourceClientCredentials represents API client credentials returned by RefreshClientCredentials.
type ResourceClientCredentials struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}
