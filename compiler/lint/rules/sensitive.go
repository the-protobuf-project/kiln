package rules

import (
	"strings"

	"github.com/the-protobuf-project/kiln/compiler/aip"
	"github.com/the-protobuf-project/kiln/compiler/diag"
	"github.com/the-protobuf-project/kiln/compiler/fact"
	"github.com/the-protobuf-project/kiln/compiler/ir"
	"github.com/the-protobuf-project/kiln/compiler/lint"
)

// secrets lists how the name of a field that holds a secret ends, in whole
// words.
var secrets = []string{
	"secret", "password", "passwd", "passphrase", "credentials",
	"private_key", "api_key", "signing_key", "encryption_key",
	"access_token", "refresh_token", "auth_token", "bearer_token", "session_token",
}

// secretName reports whether a field called name is named like a secret.
func secretName(name string) bool {
	for _, s := range secrets {
		if name == s || strings.HasSuffix(name, "_"+s) {
			return true
		}
	}
	return false
}

// sensitive checks CodeSensitiveName. A field that says "debug_redact =
// false" has been looked at, so it is left alone, and so is one that holds
// the name of a resource.
func sensitive(p *lint.Pass) {
	q := p.Facts.Query()
	for i := range p.Module.Fields {
		f := &p.Module.Fields[i]
		holds := f.Type.Scalar == ir.String || f.Type.Scalar == ir.Bytes
		if !holds || !root(p, f.File) || !secretName(f.Short()) || !f.Reference.IsZero() {
			continue
		}
		if fact.Get(q, aip.Sensitive, ir.Ref{Kind: ir.KindField, Index: uint32(i)}).Source != fact.Default {
			continue
		}
		d := diag.New(CodeSensitiveName, diag.Warning, f.NameSpan, "%q looks like a secret and is not marked as one", f.Short()).
			WithNote("generated code may write it to logs and traces").
			WithHelp("if it is not a secret, say so with debug_redact = false")
		if file := fileOf(p, f.NameSpan.File); file != nil {
			if fd := descriptor(file.Desc, f.Name); fd != nil {
				if edits := file.FieldOption(fd, "debug_redact = true"); len(edits) > 0 {
					d = d.WithSuggestion(diag.Suggestion{Message: "mark it", Edits: edits, Applicability: diag.MaybeIncorrect})
				}
			}
		}
		p.Report(d)
	}
}
