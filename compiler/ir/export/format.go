package export

// The types here are the format. docs/ir.md describes each member, and a test
// checks that it does. A member that is empty or false is left out.

// node is what every kind of node has.
type node struct {
	Name     string   `json:"name"`
	File     string   `json:"file,omitempty"`
	Comment  string   `json:"comment,omitempty"`
	Options  []option `json:"options,omitempty"`
	Span     *span    `json:"span,omitempty"`
	NameSpan *span    `json:"name_span,omitempty"`
}

type option struct {
	Name   string `json:"name"`
	Number int32  `json:"number"`
	Value  []byte `json:"value"`
	Span   *span  `json:"span,omitempty"`
}

type span struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type position struct {
	Line   int `json:"line"`
	Column int `json:"column"`
	Offset int `json:"offset"`
}

type file struct {
	node
	Package    string       `json:"package,omitempty"`
	Syntax     string       `json:"syntax"`
	Edition    string       `json:"edition,omitempty"`
	Imports    []fileImport `json:"imports,omitempty"`
	Messages   []message    `json:"messages,omitempty"`
	Enums      []enum       `json:"enums,omitempty"`
	Services   []service    `json:"services,omitempty"`
	Extensions []field      `json:"extensions,omitempty"`
	Resources  []resource   `json:"resources,omitempty"`
}

type fileImport struct {
	Path   string `json:"path"`
	Public bool   `json:"public,omitempty"`
	Option bool   `json:"option,omitempty"`
}

type message struct {
	node
	Local         bool      `json:"local,omitempty"`
	Resource      *resource `json:"resource,omitempty"`
	Fields        []field   `json:"fields,omitempty"`
	Oneofs        []oneof   `json:"oneofs,omitempty"`
	Messages      []message `json:"messages,omitempty"`
	Enums         []enum    `json:"enums,omitempty"`
	Extensions    []field   `json:"extensions,omitempty"`
	Extendable    []numbers `json:"extendable,omitempty"`
	Reserved      []numbers `json:"reserved,omitempty"`
	ReservedNames []string  `json:"reserved_names,omitempty"`
}

type oneof struct {
	Name      string `json:"name"`
	Synthetic bool   `json:"synthetic,omitempty"`
}

type numbers struct {
	First int32 `json:"first"`
	Last  int32 `json:"last"`
}

type field struct {
	node
	Extends     string     `json:"extends,omitempty"`
	Number      int32      `json:"number"`
	Type        string     `json:"type"`
	TypeName    string     `json:"type_name,omitempty"`
	Cardinality string     `json:"cardinality"`
	MapKey      string     `json:"map_key,omitempty"`
	JSONName    string     `json:"json_name,omitempty"`
	Oneof       string     `json:"oneof,omitempty"`
	Default     *string    `json:"default,omitempty"`
	Behavior    []string   `json:"behavior,omitempty"`
	Reference   *reference `json:"reference,omitempty"`
	Required    bool       `json:"required,omitempty"`
	Expanded    bool       `json:"expanded,omitempty"`
	Delimited   bool       `json:"delimited,omitempty"`
}

type reference struct {
	Type      string `json:"type,omitempty"`
	ChildType string `json:"child_type,omitempty"`
}

type enum struct {
	node
	Local         bool        `json:"local,omitempty"`
	Closed        bool        `json:"closed,omitempty"`
	Values        []enumValue `json:"values,omitempty"`
	Reserved      []numbers   `json:"reserved,omitempty"`
	ReservedNames []string    `json:"reserved_names,omitempty"`
}

type enumValue struct {
	node
	Number   int32   `json:"number"`
	JSONName *string `json:"json_name,omitempty"`
}

type service struct {
	node
	DefaultHost string   `json:"default_host,omitempty"`
	OAuthScopes []string `json:"oauth_scopes,omitempty"`
	Methods     []method `json:"methods,omitempty"`
}

type method struct {
	node
	Input           string       `json:"input"`
	Output          string       `json:"output"`
	ClientStreaming bool         `json:"client_streaming,omitempty"`
	ServerStreaming bool         `json:"server_streaming,omitempty"`
	HTTP            []httpRule   `json:"http,omitempty"`
	Signatures      [][]string   `json:"signatures,omitempty"`
	LongRunning     *longRunning `json:"long_running,omitempty"`
}

type httpRule struct {
	Verb         string `json:"verb"`
	Path         string `json:"path"`
	Body         string `json:"body,omitempty"`
	ResponseBody string `json:"response_body,omitempty"`
}

type longRunning struct {
	ResponseType string `json:"response_type,omitempty"`
	MetadataType string `json:"metadata_type,omitempty"`
}

type resource struct {
	node
	Patterns []string `json:"patterns,omitempty"`
	Singular string   `json:"singular,omitempty"`
	Plural   string   `json:"plural,omitempty"`
}
