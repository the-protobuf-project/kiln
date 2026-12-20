// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

package irv1

// SecurityScheme is a security scheme of an OpenAPI document.
type SecurityScheme struct {
	Name string `json:"name"`
	// Type is "apiKey", "http", "oauth2", "openIdConnect" or "mutualTLS".
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
	// Location is the "in" of OpenAPI: where an API key is sent.
	Location string `json:"location,omitempty"`
	// ParameterName is the "name" of OpenAPI: the header, query or cookie of
	// an API key.
	ParameterName string `json:"parameter_name,omitempty"`
	Scheme        string `json:"scheme,omitempty"`
	BearerFormat  string `json:"bearer_format,omitempty"`
	// OpenIDConnectURL is the "openIdConnectUrl" of OpenAPI.
	OpenIDConnectURL string      `json:"open_id_connect_url,omitempty"`
	Flows            []OAuthFlow `json:"flows,omitempty"`
}

// OAuthFlow is one flow of an OAuth 2 security scheme.
type OAuthFlow struct {
	// Flow is the key as written, such as "clientCredentials".
	Flow             string  `json:"flow"`
	AuthorizationURL string  `json:"authorization_url,omitempty"`
	TokenURL         string  `json:"token_url,omitempty"`
	RefreshURL       string  `json:"refresh_url,omitempty"`
	Scopes           []Scope `json:"scopes,omitempty"`
}

// Scope is one scope of an OAuth 2 flow.
type Scope struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// SecurityRequirement is one alternative of the security of a method: all its
// schemes are needed together. One with no schemes means no authentication.
type SecurityRequirement struct {
	Schemes []SchemeUse `json:"schemes,omitempty"`
}

// SchemeUse is a security scheme that a requirement needs, and its scopes.
type SchemeUse struct {
	// Name is the name of the scheme, as in File.SecuritySchemes.
	Name   string   `json:"name"`
	Scopes []string `json:"scopes,omitempty"`
}
