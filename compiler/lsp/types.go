package lsp

import "encoding/json"

// The types of the protocol, with only the members the server uses. See
// https://microsoft.github.io/language-server-protocol/specification.

// initializeParams is what the client says about itself.
type initializeParams struct {
	RootPath         string `json:"rootPath"`
	RootURI          string `json:"rootUri"`
	WorkspaceFolders []struct {
		URI string `json:"uri"`
	} `json:"workspaceFolders"`
	Capabilities struct {
		General struct {
			PositionEncodings []string `json:"positionEncodings"`
		} `json:"general"`
		Workspace struct {
			WorkspaceEdit struct {
				DocumentChanges bool `json:"documentChanges"`
			} `json:"workspaceEdit"`
			DidChangeWatchedFiles struct {
				DynamicRegistration bool `json:"dynamicRegistration"`
			} `json:"didChangeWatchedFiles"`
		} `json:"workspace"`
	} `json:"capabilities"`
}

// documentParams is what the messages about one document hold. Each has some
// of the members.
type documentParams struct {
	TextDocument struct {
		URI     string  `json:"uri"`
		Version *int32  `json:"version"`
		Text    *string `json:"text"`
	} `json:"textDocument"`
	Position       Position `json:"position"`
	Range          Range    `json:"range"`
	ContentChanges []struct {
		Range *Range `json:"range"`
		Text  string `json:"text"`
	} `json:"contentChanges"`
	Context struct {
		Only []string `json:"only"`
	} `json:"context"`
}

// Location is a range in a document.
type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

// Diagnostic is one problem, as an editor shows it.
type Diagnostic struct {
	Range       Range  `json:"range"`
	Severity    int    `json:"severity"`
	Code        string `json:"code"`
	Description *struct {
		Href string `json:"href"`
	} `json:"codeDescription,omitempty"`
	Source  string    `json:"source"`
	Message string    `json:"message"`
	Related []Related `json:"relatedInformation,omitempty"`
}

// Related is another place that has to do with a Diagnostic.
type Related struct {
	Location Location `json:"location"`
	Message  string   `json:"message"`
}

// publishParams gives the problems of one document.
type publishParams struct {
	URI         string       `json:"uri"`
	Version     *int32       `json:"version,omitempty"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

// Action is a change that the user can pick.
type Action struct {
	Title       string       `json:"title"`
	Kind        string       `json:"kind"`
	Diagnostics []Diagnostic `json:"diagnostics"`
	Preferred   bool         `json:"isPreferred,omitempty"`
	Edit        struct {
		Changes         map[string][]TextEdit `json:"changes,omitempty"`
		DocumentChanges []DocumentEdit        `json:"documentChanges,omitempty"`
	} `json:"edit"`
}

// DocumentEdit changes one document. The version is null for one that is not
// open.
type DocumentEdit struct {
	TextDocument struct {
		URI     string `json:"uri"`
		Version *int32 `json:"version"`
	} `json:"textDocument"`
	Edits []TextEdit `json:"edits"`
}

// TextEdit replaces a range with a text.
type TextEdit struct {
	Range   Range  `json:"range"`
	NewText string `json:"newText"`
}

// Hover is what is shown for the thing under the pointer.
type Hover struct {
	Contents struct {
		Kind  string `json:"kind"`
		Value string `json:"value"`
	} `json:"contents"`
	Range Range `json:"range"`
}

// Symbol is one declaration with those in it.
type Symbol struct {
	Name      string   `json:"name"`
	Detail    string   `json:"detail,omitempty"`
	Kind      int      `json:"kind"`
	Range     Range    `json:"range"`
	Selection Range    `json:"selectionRange"`
	Children  []Symbol `json:"children,omitempty"`
}

// capabilities is the answer to initialize. encoding is how characters are
// counted.
func capabilities(encoding, version string) json.RawMessage {
	type m map[string]any
	return encode(m{
		"serverInfo": m{"name": "kiln", "version": version},
		"capabilities": m{
			"positionEncoding": encoding,
			// The client sends the whole text after a change.
			"textDocumentSync":       m{"openClose": true, "change": 1, "save": true},
			"hoverProvider":          true,
			"definitionProvider":     true,
			"documentSymbolProvider": true,
			"codeActionProvider":     m{"codeActionKinds": []string{quickFix}},
		},
	})
}
