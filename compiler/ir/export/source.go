package export

import (
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

// source writes what only an OpenAPI document or a GraphQL schema has: the
// members of f that irv1 lists as source-only.
func (w writer) source(out *irv1.File, f *ir.File) {
	if i := f.Info; i != nil {
		out.Info = &irv1.Info{
			Title: i.Title, Version: i.Version, Summary: i.Summary, Description: i.Description, TermsOfService: i.TermsOfService,
		}
		if c := i.Contact; c != nil {
			out.Info.Contact = &irv1.Contact{Name: c.Name, URL: c.URL, Email: c.Email}
		}
		if l := i.License; l != nil {
			out.Info.License = &irv1.License{Name: l.Name, Identifier: l.Identifier, URL: l.URL}
		}
	}
	for _, s := range f.Servers {
		server := irv1.Server{URL: s.URL, Description: s.Description}
		for _, v := range s.Variables {
			server.Variables = append(server.Variables, irv1.ServerVariable(v))
		}
		out.Servers = append(out.Servers, server)
	}
	for _, s := range f.SecuritySchemes {
		scheme := irv1.SecurityScheme{
			Name: s.Name, Type: s.Type, Description: s.Description, Location: s.Location, ParameterName: s.ParameterName,
			Scheme: s.Scheme, BearerFormat: s.BearerFormat, OpenIDConnectURL: s.OpenIDConnectURL,
		}
		for _, fl := range s.Flows {
			flow := irv1.OAuthFlow{Flow: fl.Flow, AuthorizationURL: fl.AuthorizationURL, TokenURL: fl.TokenURL, RefreshURL: fl.RefreshURL}
			for _, sc := range fl.Scopes {
				flow.Scopes = append(flow.Scopes, irv1.Scope(sc))
			}
			scheme.Flows = append(scheme.Flows, flow)
		}
		out.SecuritySchemes = append(out.SecuritySchemes, scheme)
	}
	for i := range f.Scalars {
		s := &f.Scalars[i]
		out.Scalars = append(out.Scalars, irv1.Scalar{Node: w.node(&s.Node), SpecifiedBy: s.SpecifiedBy})
	}
}

// discriminator returns d, or nil.
func discriminator(d *ir.Discriminator) *irv1.Discriminator {
	if d == nil {
		return nil
	}
	out := &irv1.Discriminator{Property: d.Property}
	for _, m := range d.Mapping {
		out.Mapping = append(out.Mapping, irv1.DiscriminatorMapping(m))
	}
	return out
}

// security returns the alternatives of a method. An alternative with no
// schemes stays in the list: it is written as {}.
func security(in []ir.SecurityRequirement) []irv1.SecurityRequirement {
	var out []irv1.SecurityRequirement
	for _, r := range in {
		one := irv1.SecurityRequirement{}
		for _, u := range r.Schemes {
			one.Schemes = append(one.Schemes, irv1.SchemeUse(u))
		}
		out = append(out, one)
	}
	return out
}
