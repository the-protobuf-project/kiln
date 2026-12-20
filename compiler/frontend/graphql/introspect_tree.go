package graphql

// deeper goes one level deeper, and fails when that is too deep.
func (p *jparser) deeper() bool {
	if p.depth++; p.depth > maxDepth {
		p.fail(p.pos, p.pos+1, "lists and objects cannot be nested more than %d levels deep", maxDepth)
		return false
	}
	return true
}

// object reads an object.
func (p *jparser) object() *jnode {
	n := &jnode{kind: jObject, start: p.pos}
	if !p.deeper() {
		return nil
	}
	defer func() { p.depth-- }()
	p.pos++
	if p.skip(); p.peek() == '}' {
		p.pos++
		n.end = p.pos
		return n
	}
	for {
		if p.skip(); p.peek() != '"' {
			return p.fail(p.pos, p.pos+1, "the name of a member must come here")
		}
		key := p.str()
		if key == nil {
			return nil
		}
		if p.skip(); p.peek() != ':' {
			return p.fail(p.pos, p.pos+1, "\":\" must come here")
		}
		p.pos++
		v := p.value()
		if v == nil {
			return nil
		}
		n.keys = append(n.keys, jmember{name: key.text, val: v})
		p.skip()
		switch p.peek() {
		case ',':
			p.pos++
		case '}':
			p.pos++
			n.end = p.pos
			return n
		default:
			return p.fail(p.pos, p.pos+1, "\",\" or \"}\" must come here")
		}
	}
}

// array reads an array.
func (p *jparser) array() *jnode {
	n := &jnode{kind: jArray, start: p.pos}
	if !p.deeper() {
		return nil
	}
	defer func() { p.depth-- }()
	p.pos++
	if p.skip(); p.peek() == ']' {
		p.pos++
		n.end = p.pos
		return n
	}
	for {
		v := p.value()
		if v == nil {
			return nil
		}
		n.items = append(n.items, v)
		p.skip()
		switch p.peek() {
		case ',':
			p.pos++
		case ']':
			p.pos++
			n.end = p.pos
			return n
		default:
			return p.fail(p.pos, p.pos+1, "\",\" or \"]\" must come here")
		}
	}
}
