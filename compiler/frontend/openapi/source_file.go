package openapi

import (
	"github.com/the-protobuf-project/kiln/compiler/ir"
)

var (
	variableKeys = keys("default enum description")
	contactKeys  = keys("name url email")
	licenseKeys  = keys("name identifier url")
	schemeKeys   = keys("$ref type description name in scheme bearerFormat flows openIdConnectUrl")
	flowNames    = keys("implicit password clientCredentials authorizationCode")
	flowKeys     = keys("authorizationUrl tokenUrl refreshUrl scopes")
)

// fileSource sets what the graph keeps of a document on its file: its "x-"
// keys, its servers and its security schemes. A file that is no document of its
// own has none.
func (c *compiler) fileSource(f *ir.File, d *doc) {
	f.SourceExtensions = c.attach(d.root)
	f.Info = c.info(d.root.get("info"))
	for _, s := range d.root.get("servers").items() {
		f.Servers = append(f.Servers, c.serverOf(s))
	}
	f.SecuritySchemes = c.schemes(d)
}

// info returns the info object n as written, or nil.
func (c *compiler) info(n *node) *ir.Info {
	if n == nil {
		return nil
	}
	out := &ir.Info{
		Title: n.str("title"), Version: n.str("version"), Summary: n.str("summary"),
		Description: n.str("description"), TermsOfService: n.str("termsOfService"),
	}
	if one := n.get("contact"); c.expect(one, "contact", object) && one != nil {
		c.unused(one, "contact", contactKeys)
		out.Contact = &ir.Contact{Name: one.str("name"), URL: one.str("url"), Email: one.str("email")}
	}
	if one := n.get("license"); c.expect(one, "license", object) && one != nil {
		c.unused(one, "license", licenseKeys)
		out.License = &ir.License{Name: one.str("name"), Identifier: one.str("identifier"), URL: one.str("url")}
	}
	return out
}

// serverOf returns the server n as written. The graph has its host and path
// in the HTTP rules, but only at the defaults of its variables.
func (c *compiler) serverOf(n *node) ir.Server {
	c.unused(n, "a server", serverKeys)
	out := ir.Server{URL: n.str("url"), Description: n.str("description")}
	for _, v := range n.get("variables").members() {
		c.unused(v.val, "a server variable", variableKeys)
		one := ir.ServerVariable{Name: v.key, Default: v.val.str("default"), Description: v.val.str("description")}
		for _, e := range v.val.get("enum").items() {
			one.Enum = append(one.Enum, e.text)
		}
		out.Variables = append(out.Variables, one)
	}
	return out
}

// schemes returns the security schemes of d, in the order written.
func (c *compiler) schemes(d *doc) []ir.SecurityScheme {
	var out []ir.SecurityScheme
	for _, m := range d.root.get("components").get("securitySchemes").members() {
		n := c.deref(m.val)
		if n == nil || !c.expect(n, "a security scheme", object) {
			continue
		}
		c.unused(n, "a security scheme", schemeKeys)
		s := ir.SecurityScheme{
			Name: m.key, Type: n.str("type"), Description: n.str("description"), Location: n.str("in"),
			ParameterName: n.str("name"), Scheme: n.str("scheme"), BearerFormat: n.str("bearerFormat"),
			OpenIDConnectURL: n.str("openIdConnectUrl"),
		}
		flows := n.get("flows")
		if c.expect(flows, "flows", object) {
			c.unused(flows, "flows", flowNames)
			for _, f := range flows.members() {
				if !flowNames[f.key] {
					continue
				}
				s.Flows = append(s.Flows, c.flow(f))
			}
		}
		out = append(out, s)
	}
	return out
}

// flow returns the OAuth flow that f is, under the key it is written with.
func (c *compiler) flow(f member) ir.OAuthFlow {
	c.unused(f.val, "a flow", flowKeys)
	out := ir.OAuthFlow{
		Flow: f.key, AuthorizationURL: f.val.str("authorizationUrl"), TokenURL: f.val.str("tokenUrl"),
		RefreshURL: f.val.str("refreshUrl"),
	}
	for _, s := range f.val.get("scopes").members() {
		out.Scopes = append(out.Scopes, ir.Scope{Name: s.key, Description: s.val.text})
	}
	return out
}

// security returns the alternatives in effect for the operation op of d: its
// own security, or else that of the document. An alternative with no scheme
// means that none is needed, and an empty list means no authentication at
// all.
func (c *compiler) security(d *doc, op *node) []ir.SecurityRequirement {
	all := op.get("security")
	if all == nil {
		all = d.root.get("security")
	}
	if !c.expect(all, "security", list) {
		return nil
	}
	var out []ir.SecurityRequirement
	for _, alt := range all.items() {
		if !c.expect(alt, "a security requirement", object) {
			continue
		}
		one := ir.SecurityRequirement{}
		for _, m := range alt.keys {
			use := ir.SchemeUse{Name: m.key}
			for _, scope := range m.val.items() {
				use.Scopes = append(use.Scopes, scope.text)
			}
			one.Schemes = append(one.Schemes, use)
		}
		out = append(out, one)
	}
	return out
}
