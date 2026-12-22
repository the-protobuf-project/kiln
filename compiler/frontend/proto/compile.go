package proto

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/bufbuild/protocompile"
	"github.com/bufbuild/protocompile/linker"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// compileAll compiles the requested files. It first compiles them together.
// protocompile stops linking every file once one link error is reported,
// and returns only the first import failure, so when that run fails each
// file is compiled again on its own: that reports the errors of every file
// and keeps the files that are still good. The only error returned is the
// context's. cache may be nil.
func compileAll(ctx context.Context, in inputs, rep *report, cache *Cache) ([]protoreflect.FileDescriptor, error) {
	found := &resolver{roots: in.roots, replace: in.replace, rep: rep, comments: in.comments}
	if found.needsNext(in.files) {
		return compileNext(ctx, in.files, found)
	}
	found.cache, found.round = cache, cache.begin()
	defer func() {
		if ctx.Err() == nil {
			cache.end(found.round)
		}
	}()
	done := &linkedBefore{files: map[string]linker.Result{}}
	compiler := func(asked string) *protocompile.Compiler {
		return &protocompile.Compiler{
			Resolver:       done.resolver(protocompile.WithStandardImports(found), asked),
			Reporter:       rep.reporter(linkCode),
			SourceInfoMode: protocompile.SourceInfoExtraComments | protocompile.SourceInfoExtraOptionLocations,
		}
	}
	linked, err := compiler("").Compile(ctx, in.files...)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var out []protoreflect.FileDescriptor
	if err == nil {
		for _, f := range linked {
			out = append(out, f)
		}
		return out, nil
	}
	each := make([]protoreflect.FileDescriptor, len(in.files))
	parallel(len(in.files), func(i int) {
		name := in.files[i]
		linked, err := compiler(name).Compile(ctx, name)
		switch {
		case ctx.Err() != nil:
		case err != nil:
			rep.returned(name, err)
		default:
			done.add(linked[0])
			each[i] = linked[0]
		}
	})
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	for _, f := range each {
		if f != nil {
			out = append(out, f)
		}
	}
	return out, nil
}

// linkedBefore holds the files that a compile before linked, so that
// compiling each file on its own does not link what they import again, which
// in a large workspace takes seconds.
type linkedBefore struct {
	mu    sync.Mutex
	files map[string]linker.Result
}

// resolver returns a resolver that finds a linked file in l and any other with
// next. The file asked for is always compiled, as only then are its unused
// imports reported.
func (l *linkedBefore) resolver(next protocompile.Resolver, asked string) protocompile.Resolver {
	return protocompile.ResolverFunc(func(path string) (protocompile.SearchResult, error) {
		l.mu.Lock()
		f := l.files[path]
		l.mu.Unlock()
		if f != nil && path != asked {
			return protocompile.SearchResult{ParseResult: f}, nil
		}
		return next.FindFileByPath(path)
	})
}

// add keeps f and every file it imports. All of them linked without an error.
func (l *linkedBefore) add(f protoreflect.FileDescriptor) {
	r, ok := f.(linker.Result)
	if !ok {
		return
	}
	l.mu.Lock()
	known := l.files[f.Path()] != nil
	if !known {
		l.files[f.Path()] = r
	}
	l.mu.Unlock()
	if known {
		return
	}
	imports := f.Imports()
	for i := range imports.Len() {
		l.add(imports.Get(i).FileDescriptor)
	}
}

// parallel calls do with every number below n, on all processors, and returns
// when all calls have.
func parallel(n int, do func(i int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(n, runtime.GOMAXPROCS(0)) {
		wg.Go(func() {
			for i := int(next.Add(1)) - 1; i < n; i = int(next.Add(1)) - 1 {
				do(i)
			}
		})
	}
	wg.Wait()
}
