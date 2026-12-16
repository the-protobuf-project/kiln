package proto

import (
	"bytes"
	"context"
	"regexp"
	"slices"

	"github.com/bufbuild/protocompile/experimental/ast"
	"github.com/bufbuild/protocompile/experimental/fdp"
	"github.com/bufbuild/protocompile/experimental/incremental"
	"github.com/bufbuild/protocompile/experimental/incremental/queries"
	"github.com/bufbuild/protocompile/experimental/ir"
	nextreport "github.com/bufbuild/protocompile/experimental/report"
	"github.com/bufbuild/protocompile/experimental/report/rtags"
	next "github.com/bufbuild/protocompile/experimental/source"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// protocompile holds two compilers. The first reads proto2, proto3 and edition
// 2023. The second, which is to replace it, also reads edition 2024, but is
// still marked experimental. kiln uses the second only when a file of the
// build needs it. The tests check that both give the same for other files.

// recent matches the declaration of an edition the first compiler does not
// read. It can match in a comment, which only means that the second compiler
// is used where the first would have done.
var recent = regexp.MustCompile(`(?m)^\x{FEFF}?\s*edition\s*=\s*["'](2024|202[5-9]|20[3-9]\d)["']`)

// imported matches what follows the word "import" in a statement; its group
// is the path. What it finds in a comment does no harm either.
var imported = regexp.MustCompile(`^\s+(?:(?:public|weak|option)\s+)?["']([^"'\n]+)["']`)

// needsNext reports whether one of files, or a file they import, is in an
// edition that only the second compiler reads.
func (r *resolver) needsNext(files []string) bool {
	seen := map[string]bool{}
	for todo := files; len(todo) > 0; {
		path := todo[0]
		todo = todo[1:]
		if seen[path] {
			continue
		}
		seen[path] = true
		f, err := r.read(path)
		if err != nil || f == nil {
			continue // whoever compiles the file reports it
		}
		if bytes.Contains(f.Content, []byte("edition")) && recent.Match(f.Content) {
			return true
		}
		for _, line := range bytes.Split(f.Content, []byte("import"))[1:] {
			if m := imported.FindSubmatch(line); m != nil {
				todo = append(todo, string(m[1]))
			}
		}
	}
	return false
}

// nextCompiler is one use of the second compiler. What it works out about a
// file is kept, so compiling the file again with the same exec costs little.
type nextCompiler struct {
	*resolver
	open    *opener
	exec    *incremental.Executor
	session *ir.Session
	// cyclic says that files import each other. Where the compiler breaks
	// the cycle depends on which file it came to first, so what it found is
	// not used for another file.
	cyclic bool
}

// reset forgets what is known about the files.
func (c *nextCompiler) reset() { c.exec, c.session = incremental.New(), new(ir.Session) }

// compileNext does what compileAll does, with the second compiler.
func compileNext(ctx context.Context, files []string, r *resolver) ([]protoreflect.FileDescriptor, error) {
	c := &nextCompiler{resolver: r, open: &opener{r}}
	c.reset()
	out, ok, err := c.link(ctx, files)
	if ok || err != nil {
		return out, err
	}
	for _, path := range files {
		if c.cyclic {
			c.reset()
		}
		one, _, err := c.link(ctx, []string{path})
		if err != nil {
			return nil, err
		}
		out = append(out, one...)
	}
	return out, nil
}

// link compiles files together. ok is false when there was an error in them,
// which is reported. The only error returned is the context's.
func (c *nextCompiler) link(ctx context.Context, files []string) (out []protoreflect.FileDescriptor, ok bool, err error) {
	query := queries.FDS{Opener: c.open, Session: c.session, Workspace: next.NewWorkspace(files...)}
	query.Apply(fdp.IncludeSourceCodeInfo(true), fdp.GenerateExtraOptionLocations(true))
	made, found, err := incremental.Run(ctx, c.exec, incremental.Query[*descriptorpb.FileDescriptorSet](query))
	if err != nil {
		return nil, false, c.rep.stopped(ctx, files[0], err)
	}
	failed := slices.ContainsFunc(found.Diagnostics, func(d nextreport.Diagnostic) bool { return d.Level() <= nextreport.Error })
	syntax := map[string]bool{}
	if failed {
		if syntax, err = c.syntaxErrors(ctx); err != nil {
			return nil, false, c.rep.stopped(ctx, files[0], err)
		}
	}
	if len(files) > 1 && slices.ContainsFunc(found.Diagnostics, isCycle) {
		c.cyclic = true
		return nil, false, nil // each file is compiled again, and reports it
	}
	for _, d := range found.Diagnostics {
		if failed && d.Is(rtags.UnusedImport) {
			continue // what uses the import may be what failed
		}
		c.rep.next(d, syntax[c.rep.place(d).String()+d.Message()])
	}
	if failed {
		return nil, false, nil
	}
	err = made[0].Fatal
	if err == nil {
		out, err = c.descriptors(made[0].Value, files)
	}
	if err != nil {
		return nil, false, c.rep.stopped(ctx, files[0], err)
	}
	return out, true, nil
}

// syntaxErrors returns the place and text of what parsing alone finds in the
// files read so far. Linking reports it too, without saying which it is.
func (c *nextCompiler) syntaxErrors(ctx context.Context) (map[string]bool, error) {
	var parse []incremental.Query[*ast.File]
	for _, path := range c.rep.set.Paths() {
		parse = append(parse, queries.AST{Opener: c.open, Path: path})
	}
	_, found, err := incremental.Run(ctx, c.exec, parse...)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, d := range found.Diagnostics {
		out[c.rep.place(d).String()+d.Message()] = true
	}
	return out, nil
}
