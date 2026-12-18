package css

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	dom "github.com/tedla-brandsema/godom"
	"golang.org/x/net/html"
)

// parser parses a selector from left to right.
type parser struct {
	s     string
	pos   int
	scope *html.Node // what :scope matches, see CompileScoped
	inHas bool       // whether this is inside :has()
}

// peek returns the next byte, or 0 at the end.
func (p *parser) peek() byte { return p.peekAt(0) }

func (p *parser) peekAt(i int) byte {
	if p.pos+i >= len(p.s) {
		return 0
	}
	return p.s[p.pos+i]
}

func (p *parser) atEnd() bool { return p.pos >= len(p.s) }

// accept skips the next byte if it is c, and reports whether it was.
func (p *parser) accept(c byte) bool {
	if p.atEnd() || p.s[p.pos] != c {
		return false
	}
	p.pos++
	return true
}

// skipSpace skips whitespace and reports whether there was any.
func (p *parser) skipSpace() bool {
	start := p.pos
	for !p.atEnd() && isSpace(p.s[p.pos]) {
		p.pos++
	}
	return p.pos > start
}

func (p *parser) errorf(format string, args ...any) error {
	return fmt.Errorf("%s at offset %d", fmt.Sprintf(format, args...), p.pos)
}

// unexpected returns an error about the next character.
func (p *parser) unexpected(want string) error {
	if p.atEnd() {
		return errors.New("expected " + want + " at the end")
	}
	r, _ := utf8.DecodeRuneInString(p.s[p.pos:])
	return p.errorf("expected %s, not %q,", want, r)
}

// parseList parses a comma-separated list, up to the end or, if nested, up to
// and including a closing parenthesis. The selectors in a relative list can start
// with a combinator, as in :has().
func (p *parser) parseList(nested, relative bool) (list, error) {
	var l list
	for {
		c, err := p.parseComplex(relative)
		if err != nil {
			return nil, err
		}
		l = append(l, c)
		switch {
		case p.accept(','):
		case nested && p.accept(')'), !nested && p.atEnd():
			return l, nil
		case nested:
			return nil, p.unexpected("a closing parenthesis")
		default:
			return nil, p.unexpected("a selector")
		}
	}
}

// parseComplex parses compounds and the combinators between them, including any
// whitespace around them. A relative selector gets an anchor as first compound.
func (p *parser) parseComplex(relative bool) (complexSelector, error) {
	var c complexSelector
	var combinator byte
	p.skipSpace()
	if relative {
		c = append(c, compound{isAnchor: true})
		combinator = ' '
		switch next := p.peek(); next {
		case '>', '+', '~':
			combinator = next
			p.pos++
			p.skipSpace()
		}
	}
	for {
		matchers, err := p.parseCompound()
		if err != nil {
			return nil, err
		}
		c = append(c, compound{combinator: combinator, matchers: matchers})

		space := p.skipSpace()
		switch next := p.peek(); {
		case p.atEnd(), next == ',', next == ')':
			return c, nil
		case next == '>', next == '+', next == '~':
			combinator = next
			p.pos++
			p.skipSpace()
		case space:
			combinator = ' '
		default:
			return nil, p.unexpected("a combinator")
		}
	}
}

// parseCompound parses simple selectors up to the first character that can't be
// part of one. There has to be at least one.
func (p *parser) parseCompound() ([]dom.Matcher, error) {
	var matchers []dom.Matcher
	if p.accept('*') {
		matchers = append(matchers, dom.MatchAll())
	} else if p.atIdent() {
		tag, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		matchers = append(matchers, dom.ByTag(tag))
	}
	if p.peek() == '|' {
		return nil, p.errorf("namespaces are not supported")
	}
	for {
		var m dom.Matcher
		var err error
		switch {
		case p.accept('#'):
			var id string
			id, err = p.parseIdent()
			m = dom.ByID(id)
		case p.accept('.'):
			var class string
			class, err = p.parseIdent()
			m = dom.ByClass(class)
		case p.accept('['):
			m, err = p.parseAttribute()
		case p.accept(':'):
			m, err = p.parsePseudo()
		case len(matchers) == 0:
			err = p.unexpected("a selector")
		default:
			return matchers, nil
		}
		if err != nil {
			return nil, err
		}
		matchers = append(matchers, m)
	}
}

// parseAttribute parses an attribute selector after its opening bracket.
func (p *parser) parseAttribute() (dom.Matcher, error) {
	p.skipSpace()
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.accept(']') {
		return attribute(name, 0, "", 0), nil
	}

	op := p.peek()
	switch op {
	case '=':
		p.pos++
	case '~', '|', '^', '$', '*':
		if p.peekAt(1) != '=' {
			return nil, p.unexpected("an attribute operator")
		}
		p.pos += 2
	default:
		return nil, p.unexpected("an attribute operator or closing bracket")
	}

	p.skipSpace()
	var val string
	if c := p.peek(); c == '"' || c == '\'' {
		val, err = p.parseString()
	} else {
		val, err = p.parseIdent()
	}
	if err != nil {
		return nil, err
	}

	p.skipSpace()
	var flag byte
	if p.atIdent() {
		start := p.pos
		name, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		name = lower(name)
		if name != "i" && name != "s" {
			p.pos = start
			return nil, p.unexpected("a closing bracket")
		}
		flag = name[0]
		p.skipSpace()
	}
	if !p.accept(']') {
		return nil, p.unexpected("a closing bracket")
	}
	return attribute(name, op, val, flag), nil
}

// parsePseudo parses a pseudo-class after its colon.
func (p *parser) parsePseudo() (dom.Matcher, error) {
	if p.peek() == ':' {
		return nil, p.errorf("pseudo-elements are not supported")
	}
	start := p.pos
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	name = lower(name)
	if p.accept('(') {
		name += "()"
	}
	switch name {
	case "first-child":
		return isFirstChild, nil
	case "last-child":
		return isLastChild, nil
	case "only-child":
		return func(n *html.Node) bool { return isFirstChild(n) && isLastChild(n) }, nil
	case "first-of-type":
		return firstOfType, nil
	case "last-of-type":
		return lastOfType, nil
	case "only-of-type":
		return func(n *html.Node) bool { return firstOfType(n) && lastOfType(n) }, nil
	case "nth-child()":
		return p.parseNth(name, false, false)
	case "nth-last-child()":
		return p.parseNth(name, true, false)
	case "nth-of-type()":
		return p.parseNth(name, false, true)
	case "nth-last-of-type()":
		return p.parseNth(name, true, true)
	case "root":
		return isRoot, nil
	case "empty":
		return isEmpty, nil
	case "checked":
		return isChecked, nil
	case "disabled":
		return isDisabled, nil
	case "enabled":
		return func(n *html.Node) bool { return canBeDisabled(n) && !isDisabled(n) }, nil
	case "required":
		return func(n *html.Node) bool { return canBeRequired(n) && hasAttr(n, "required") }, nil
	case "optional":
		return func(n *html.Node) bool { return canBeRequired(n) && !hasAttr(n, "required") }, nil
	case "scope":
		return isScope(p.scope), nil
	case "is()", "where()", "not()":
		l, err := p.parseList(true, false)
		if err != nil {
			return nil, err
		}
		if name == "not()" {
			return not(l), nil
		}
		return l.match, nil
	case "has()":
		if p.inHas {
			p.pos = start
			return nil, p.errorf("nested :has()")
		}
		p.inHas = true
		l, err := p.parseList(true, true)
		p.inHas = false
		if err != nil {
			return nil, err
		}
		return has(l), nil
	}
	p.pos = start
	return nil, p.errorf("pseudo-class :%s is not supported", name)
}

var nthPattern = regexp.MustCompile(`^(?:([+-]?\d*)n(?:[ \t\r\n\f]*([+-])[ \t\r\n\f]*(\d+))?|([+-]?\d+))$`)

// parseNth parses the argument of the named pseudo-class, such as 2n+1, and the
// closing parenthesis. See nth for the other parameters.
func (p *parser) parseNth(name string, fromEnd, ofType bool) (dom.Matcher, error) {
	arg, _, ok := strings.Cut(p.s[p.pos:], ")")
	if !ok {
		p.pos = len(p.s)
		return nil, p.unexpected("a closing parenthesis")
	}
	expr := strings.TrimFunc(lower(arg), isSpaceRune)
	switch expr {
	case "odd":
		expr = "2n+1"
	case "even":
		expr = "2n"
	}
	m := nthPattern.FindStringSubmatch(expr)
	if m == nil {
		return nil, p.errorf("invalid or unsupported :%s argument %q", name, arg)
	}
	step, offset := m[1], m[2]+m[3]
	switch {
	case m[4] != "":
		step, offset = "0", m[4]
	case step == "" || step == "+" || step == "-":
		step += "1"
	}
	if offset == "" {
		offset = "0"
	}
	a, errA := strconv.Atoi(step)
	b, errB := strconv.Atoi(offset)
	if err := errors.Join(errA, errB); err != nil {
		return nil, p.errorf("number out of range in :%s argument %q", name, arg)
	}
	p.pos += len(arg) + 1
	return nth(a, b, fromEnd, ofType), nil
}

// atIdent reports whether an identifier starts here.
func (p *parser) atIdent() bool {
	i := 0
	if p.peek() == '-' {
		if p.peekAt(1) == '-' {
			return true
		}
		i = 1
	}
	c := p.peekAt(i)
	return isNameByte(c) && c != '-' && !isDigit(c) || c == '\\' && p.isEscape(i)
}

// isEscape reports whether the backslash at i starts an escape.
func (p *parser) isEscape(i int) bool {
	next := p.pos + i + 1
	return next < len(p.s) && !isNewline(p.s[next])
}

func (p *parser) parseIdent() (string, error) {
	if !p.atIdent() {
		return "", p.unexpected("a name")
	}
	var b strings.Builder
	for !p.atEnd() {
		c := p.peek()
		switch {
		case isNameByte(c):
			b.WriteByte(c)
			p.pos++
		case c == '\\' && p.isEscape(0):
			p.pos++
			b.WriteRune(p.parseEscape())
		default:
			return b.String(), nil
		}
	}
	return b.String(), nil
}

// parseString parses a quoted string.
func (p *parser) parseString() (string, error) {
	quote := p.peek()
	p.pos++
	var b strings.Builder
	for !p.atEnd() {
		c := p.peek()
		switch {
		case c == quote:
			p.pos++
			return b.String(), nil
		case isNewline(c):
			return "", p.errorf("newline in string")
		case c == '\\' && p.isEscape(0):
			p.pos++
			b.WriteRune(p.parseEscape())
		case c == '\\':
			p.pos++ // an escaped newline continues the string on the next line
			if p.accept('\r') {
				p.accept('\n')
			} else if !p.atEnd() {
				p.pos++
			}
		default:
			b.WriteByte(c)
			p.pos++
		}
	}
	return "", p.unexpected("a closing quote")
}

// parseEscape parses an escape after its backslash: up to six hex digits and
// an optional space, or any other character, which then stands for itself.
func (p *parser) parseEscape() rune {
	start := p.pos
	for p.pos-start < 6 && isHex(p.peek()) {
		p.pos++
	}
	if p.pos == start {
		r, size := utf8.DecodeRuneInString(p.s[p.pos:])
		p.pos += size
		return r
	}
	code, _ := strconv.ParseInt(p.s[start:p.pos], 16, 32) // can't fail: checked above
	if p.accept('\r') {
		p.accept('\n')
	} else if isSpace(p.peek()) {
		p.pos++
	}
	if code == 0 || !utf8.ValidRune(rune(code)) {
		return utf8.RuneError
	}
	return rune(code)
}

// isNameByte reports whether c can be part of a name. That includes all bytes
// of non-ASCII characters.
func isNameByte(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || isDigit(c) ||
		c == '-' || c == '_' || c >= utf8.RuneSelf
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func isHex(c byte) bool {
	return isDigit(c) || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

func isNewline(c byte) bool { return c == '\n' || c == '\r' || c == '\f' }

func isSpace(c byte) bool { return c == ' ' || c == '\t' || isNewline(c) }

func isSpaceRune(r rune) bool { return r < utf8.RuneSelf && isSpace(byte(r)) }
