package lsp

import (
	"context"
	"encoding/json"
	"slices"
)

// answers holds what answers each request about a document.
var answers = map[string]func(v *view, p documentParams) any{
	"textDocument/hover":          hover,
	"textDocument/definition":     definition,
	"textDocument/documentSymbol": symbols,
	"textDocument/codeAction":     actions,
}

// initialize answers the first request.
func (s *server) initialize(m message) {
	var p initializeParams
	if err := json.Unmarshal(m.Params, &p); err != nil {
		s.fail(m.ID, invalidParams, "%v", err)
		return
	}
	if err := s.open(p); err != nil {
		s.fail(m.ID, internalError, "kiln cannot use the folder: %v", err)
		return
	}
	encoding := "utf-16"
	if slices.Contains(p.Capabilities.General.PositionEncodings, "utf-8") {
		encoding, s.utf8 = "utf-8", true
	}
	s.versions = p.Capabilities.Workspace.WorkspaceEdit.DocumentChanges
	s.watches = p.Capabilities.Workspace.DidChangeWatchedFiles.DynamicRegistration
	s.state = initialized
	s.out.send(message{ID: m.ID, Result: capabilities(encoding, s.opts.Version)})
}

// watch asks the client to tell when a file changes on disk, if it can.
func (s *server) watch() {
	if !s.watches {
		return
	}
	type m map[string]any
	s.out.send(message{ID: json.RawMessage(`"watch"`), Method: "client/registerCapability", Params: encode(m{
		"registrations": []m{{"id": "watch", "method": "workspace/didChangeWatchedFiles", "registerOptions": m{
			"watchers": []m{{"globPattern": "**/*.proto"}, {"globPattern": "**/*.yaml"}},
		}}},
	})})
}

// ask answers a request about a document with answer, in the background.
func (s *server) ask(m message, answer func(*view, documentParams) any) {
	var p documentParams
	if err := json.Unmarshal(m.Params, &p); err != nil {
		s.fail(m.ID, invalidParams, "the parameters of %s are not valid: %v", m.Method, err)
		return
	}
	if p.TextDocument.URI == "" {
		s.fail(m.ID, invalidParams, "%s needs a textDocument", m.Method)
		return
	}
	path, ok := s.path(p.TextDocument.URI)
	if !ok {
		s.reply(m.ID, nil)
		return
	}
	ctx, cancel := context.WithCancel(s.ctx)
	id := string(m.ID)
	s.mu.Lock()
	s.asked[id] = cancel
	doc := s.docs[path]
	s.mu.Unlock()
	s.wait.Go(func() {
		defer func() {
			if r := recover(); r != nil {
				s.fail(m.ID, internalError, "kiln failed on %s: %v", m.Method, r)
			}
			s.mu.Lock()
			delete(s.asked, id)
			s.mu.Unlock()
			cancel()
		}()
		var result any
		if v := s.view(ctx, path); v != nil {
			result = answer(v, p)
		}
		// With the lock, no change can come between the check and the answer.
		s.mu.Lock()
		defer s.mu.Unlock()
		switch {
		case ctx.Err() != nil:
			s.fail(m.ID, requestCancelled, "cancelled")
		case s.docs[path] != doc:
			s.fail(m.ID, contentModified, "the document has changed")
		default:
			s.reply(m.ID, result)
		}
	})
}
