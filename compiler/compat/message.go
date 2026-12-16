package compat

import "github.com/the-protobuf-project/kiln/compiler/ir"

// message compares an old message with the new one of the same name.
func (c *comparison) message(was *ir.Message) {
	i, ok := c.find(ir.KindMessage, was.Name)
	if !ok {
		if !c.lost(was.Parent) {
			c.report(CodeRemoved, &was.Node, c.parent(was.Parent), true, "message %s was removed", was.Name)
		}
		return
	}
	now := &c.new.Messages[i]
	c.local(&was.Node, &now.Node, !was.Local && now.Local)
	byNumber, byName := map[int32]*ir.Field{}, map[string]*ir.Field{}
	list := fields(c.new, now)
	for j := range list {
		byNumber[list[j].Number], byName[list[j].Short()] = &list[j], &list[j]
	}
	known := map[*ir.Field]bool{}
	sent := c.sent[was.Name]
	for _, f := range fields(c.old, was) {
		same, taker := byName[f.Short()], byNumber[f.Number]
		switch {
		case same != nil && same.Number != f.Number:
			c.report(CodeRenumbered, &f.Node, &same.Node, false, "field %s has number %d, which was %d", f.Short(), same.Number, f.Number)
		case same == nil && taker != nil && holds(c.old, &f) == holds(c.new, taker):
			c.report(CodeRenamed, &f.Node, &taker.Node, false, "field %s was renamed to %s", f.Short(), taker.Short())
			same = taker
		case same == nil && taker != nil:
			c.report(CodeRemoved, &f.Node, &taker.Node, false, "field %s was removed, and %s reuses its number %d", f.Short(), taker.Short(), f.Number)
			known[taker] = true
		case same == nil:
			c.report(CodeRemoved, &f.Node, &now.Node, true, "field %s of %s was removed", f.Short(), was.Short())
		}
		if same != nil {
			known[same] = true
			c.field(&f, same, sent)
		}
	}
	c.extendable(was, now)
	for j := range list {
		if f := &list[j]; !known[f] && f.Encoding.Required {
			c.report(CodeFieldRequired, &was.Node, &f.Node, false, "field %s is new and required, so messages without it are refused", f.Short())
		} else if sent && !known[f] && f.Behavior.Has(ir.Required) {
			c.report(CodeFieldBehavior, &was.Node, &f.Node, false, "field %s is new and required, so requests without it fail", f.Short())
		}
	}
}

// field compares an old field with the one that is now in its place.
func (c *comparison) field(was, now *ir.Field, sent bool) {
	then, held := holds(c.old, was), holds(c.new, now)
	if then != held {
		c.report(CodeFieldType, &was.Node, &now.Node, false, "field %s is %s, which was %s", now.Short(), held, then)
	}
	if was.JSONName != now.JSONName && was.Short() == now.Short() {
		c.report(CodeFieldJSON, &was.Node, &now.Node, false, "field %s is %q in JSON, which was %q", now.Short(), now.JSONName, was.JSONName)
	}
	c.encoding(was, now)
	if a, b := oneof(c.old, was), oneof(c.new, now); a != b {
		switch {
		case a == "":
			c.report(CodeFieldOneof, &was.Node, &now.Node, false, "field %s moved into oneof %s", now.Short(), b)
		case b == "":
			c.report(CodeFieldOneof, &was.Node, &now.Node, false, "field %s moved out of oneof %s", now.Short(), a)
		default:
			c.report(CodeFieldOneof, &was.Node, &now.Node, false, "field %s is in oneof %s, which was %s", now.Short(), b, a)
		}
	}
	if !sent || was.Behavior.Has(ir.OutputOnly) {
		return // a client never set it
	}
	for _, b := range []struct {
		is   ir.Behavior
		text string
	}{
		{ir.Required, "field %s is now required, so requests without it fail"},
		{ir.OutputOnly, "field %s is now output only, so what clients send in it is ignored"},
		{ir.Immutable, "field %s is now immutable, so clients can no longer change it"},
	} {
		if now.Behavior.Has(b.is) && !was.Behavior.Has(b.is) {
			c.report(CodeFieldBehavior, &was.Node, &now.Node, false, b.text, now.Short())
		}
	}
}

// holds says what a field holds, as a proto would: "repeated string". A
// member of a oneof counts as singular, since only its oneof gives it
// presence, and so does a message, which always has presence.
func holds(m *ir.Module, f *ir.Field) string {
	typ := f.Type.Scalar.String()
	if !f.Type.Ref.IsZero() {
		typ = m.Node(f.Type.Ref).Name
	}
	if f.Encoding.Delimited {
		typ = "group " + typ
	}
	switch {
	case f.Card == ir.Map:
		return "map<" + f.MapKey.String() + ", " + typ + ">"
	case f.Card == ir.Repeated:
		return "repeated " + typ
	case f.Card == ir.Optional && f.Type.Scalar != ir.MessageType && oneof(m, f) == "":
		return "optional " + typ
	}
	return typ
}

// oneof returns the name of the oneof that f was written in, or "".
func oneof(m *ir.Module, f *ir.Field) string {
	if f.Oneof == 0 {
		return ""
	}
	o := m.Messages[f.Parent].Oneofs[f.Oneof-1]
	if o.Synthetic {
		return ""
	}
	return o.Name
}

// enum compares an old enum with the new one of the same name.
func (c *comparison) enum(was *ir.Enum) {
	i, ok := c.find(ir.KindEnum, was.Name)
	if !ok {
		if !c.lost(was.Parent) {
			c.report(CodeRemoved, &was.Node, c.parent(was.Parent), true, "enum %s was removed", was.Name)
		}
		return
	}
	now := &c.new.Enums[i]
	c.local(&was.Node, &now.Node, !was.Local && now.Local)
	if was.Closed != now.Closed {
		says := "enum %s is now open, so clients can be sent numbers they do not know"
		if now.Closed {
			says = "enum %s is now closed, so numbers that are none of its values are refused"
		}
		c.report(CodeEnumClosed, &was.Node, &now.Node, false, says, now.Short())
	}
	byNumber, byName := map[int32]*ir.EnumValue{}, map[string]*ir.EnumValue{}
	for j := now.Values.Start; j < now.Values.Start+now.Values.Len; j++ {
		v := &c.new.EnumValues[j]
		byName[v.Short()] = v
		if byNumber[v.Number] == nil {
			byNumber[v.Number] = v // the first name is the one that is written
		}
	}
	for j := was.Values.Start; j < was.Values.Start+was.Values.Len; j++ {
		v := &c.old.EnumValues[j]
		same, taker := byName[v.Short()], byNumber[v.Number]
		switch {
		case same != nil && same.Number != v.Number:
			c.report(CodeRenumbered, &v.Node, &same.Node, false, "value %s is %d, which was %d", v.Short(), same.Number, v.Number)
		case same == nil && taker != nil:
			c.report(CodeRenamed, &v.Node, &taker.Node, false, "value %s was renamed to %s", v.Short(), taker.Short())
		case same == nil:
			c.report(CodeRemoved, &v.Node, &now.Node, true, "value %s of %s was removed", v.Short(), was.Short())
		case same.HasJSONName != v.HasJSONName || same.JSONName != v.JSONName:
			c.report(CodeValueJSON, &v.Node, &same.Node, false, "value %s is %q in JSON, which was %q", v.Short(), same.JSON(), v.JSON())
		}
	}
}
