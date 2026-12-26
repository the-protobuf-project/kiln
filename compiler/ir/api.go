package ir

// Service is a service.
type Service struct {
	Node
	// Methods is the service's methods in the order written.
	Methods Range
	// DefaultHost is google.api.default_host.
	DefaultHost string
	// OAuthScopes is google.api.oauth_scopes, split on commas.
	OAuthScopes []string
}

// Method is one method of a service.
type Method struct {
	Node
	// Parent is the index of the service the method belongs to.
	Parent uint32
	// Input and Output are the request and response messages.
	Input  Ref
	Output Ref
	// ClientStreaming and ServerStreaming say which side streams.
	ClientStreaming bool
	ServerStreaming bool
	// HTTP holds the google.api.http rule first, then each of its
	// additional bindings.
	HTTP []HTTPRule
	// Signatures is google.api.method_signature: each entry is one
	// signature, as the list of its field names.
	Signatures [][]string
	// LongRunning is google.longrunning.operation_info, or nil.
	LongRunning *LongRunning
	// SourcePath is the path as written under "paths" in OpenAPI.
	SourcePath string
	// Tags are all the tags of the operation, as written.
	Tags []string
	// Summary and Description are as written. The comment joins them.
	Summary     string
	Description string
	// Security are the alternatives in effect: the operation's own, else the
	// document's.
	Security []SecurityRequirement
	// Upgrade is the 101 response of the operation, or nil.
	Upgrade *Upgrade
}

// HTTPRule is one HTTP binding of a method.
type HTTPRule struct {
	// Verb is "GET", "POST", "PUT", "PATCH" or "DELETE", or the custom
	// kind for a custom pattern.
	Verb string
	// Path is the URI template, such as "/v1/{name=shelves/*/books/*}".
	Path string
	// Body names the request field sent as the HTTP body, "*" for the
	// whole request, or "" for none.
	Body string
	// ResponseBody names the response field returned as the HTTP body, or
	// "" for the whole response.
	ResponseBody string
}

// LongRunning names the types a long-running method resolves to.
// ResponseType and MetadataType are as written in operation_info: a name
// relative to the method's package unless it is fully qualified. Response
// and Metadata are the messages they name, resolved as protobuf resolves a
// type name, or the zero Ref when no message of the module has the name.
type LongRunning struct {
	ResponseType string
	MetadataType string
	Response     Ref
	Metadata     Ref
}

// Resource is a google.api.resource declaration. Its Node.Name is the
// resource type, such as "library.acme.com/Book", and its Node.Span is the
// option that declares it.
type Resource struct {
	Node
	// Patterns is the resource's name patterns, such as
	// "shelves/{shelf}/books/{book}", in the order written.
	Patterns []string
	// Singular and Plural are the declared nouns, or "" when not declared.
	Singular string
	Plural   string
	// NameField is the field that holds the name, as written, or "" when
	// not set: then it is "name" (AIP-122).
	NameField string
	// History is the enum name of the declared history, such as
	// "ORIGINALLY_SINGLE_PATTERN", or "" when not set.
	History string
	// Style is the enum names of the declared styles, such as
	// "DECLARATIVE_FRIENDLY", in the order written.
	Style []string
	// Message is the message annotated as this resource, or the zero Ref
	// for a file-level resource_definition.
	Message Ref
}
