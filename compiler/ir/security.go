package ir

// SecurityScheme is a security scheme of an OpenAPI document.
type SecurityScheme struct {
	Name string
	// Type is "apiKey", "http", "oauth2", "openIdConnect" or "mutualTLS".
	Type        string
	Description string
	// Location is the "in" of OpenAPI, ParameterName its "name".
	Location      string
	ParameterName string
	Scheme        string
	BearerFormat  string
	// OpenIDConnectURL is the "openIdConnectUrl" of OpenAPI.
	OpenIDConnectURL string
	Flows            []OAuthFlow
}

// OAuthFlow is one flow of an OAuth 2 security scheme.
type OAuthFlow struct {
	// Flow is the key as written, such as "clientCredentials".
	Flow             string
	AuthorizationURL string
	TokenURL         string
	RefreshURL       string
	Scopes           []Scope
}

// Scope is one scope of an OAuth 2 flow.
type Scope struct {
	Name, Description string
}

// SecurityRequirement is one alternative of the security of a method. One
// with no schemes means no authentication.
type SecurityRequirement struct {
	Schemes []SchemeUse
}

// SchemeUse is a security scheme that a requirement needs, and its scopes.
type SchemeUse struct {
	Name   string
	Scopes []string
}
