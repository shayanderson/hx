package hx

import (
	"fmt"
	"html/template"
	"strings"

	"github.com/shayanderson/hx/attr"
)

// Tag represents an HTML tag
type Tag struct {
	Name    string // name of the tag, e.g., "div"
	NoClose bool   // whether the tag is self-closing, e.g., <br>
	prepend string // string to prepend before the tag
}

// Component is an interface for types that can produce an Element
type Component interface {
	// Make produces an Element representation of the Component
	Make() Element
}

// Factory is an interface for types that can produce a Component
type Factory interface {
	// Make produces a Component
	Make() Component
}

// Element represents an HTML element
type Element struct {
	Nodes []any // nodes: can be attributes or child elements
	Raw   bool  // whether to disable HTML escaping for child elements
	Tag   Tag   // element tag
}

// String returns the string representation of the Element
func (e Element) String() string {
	if e.Tag.Name == "" {
		panic("Element.Tag.Name is required")
	}
	var end string
	if !e.Tag.NoClose {
		end = fmt.Sprintf("</%s>", e.Tag.Name)
	}

	attrs := attr.Attrs{}
	var children strings.Builder
	for _, node := range e.Nodes {
		switch v := node.(type) {
		case attr.Attrs: // multiple attributes
			attrs = append(attrs, v...)
		case attr.Attr: // single attribute
			attrs = append(attrs, v)
		default: // child node
			if !e.Tag.NoClose { // no children if self-closing
				children.WriteString(makeString(v, !e.Raw))
			}
		}
	}
	attrsStr := attrs.String()
	if attrsStr != "" {
		attrsStr = " " + attrsStr // leading space
	}

	return fmt.Sprintf(
		"%s<%s%s>%v%s",
		e.Tag.prepend,
		e.Tag.Name,
		attrsStr,
		strings.TrimSpace(children.String()),
		end,
	)
}

// makeString converts various types to their string representation, with optional HTML escaping
// panics if an unsupported type is encountered
func makeString(val any, htmlEscape bool) string {
	var b strings.Builder
	switch v := val.(type) {
	// elements
	case Element:
		b.WriteString(v.String())

	// components
	case Component:
		b.WriteString(v.Make().String())
	case []Component:
		for _, c := range v {
			b.WriteString(c.Make().String())
		}
	case func() Component:
		b.WriteString(v().Make().String())
	case func() []Component:
		for _, c := range v() {
			b.WriteString(c.Make().String())
		}

	// factories
	case Factory:
		b.WriteString(v.Make().Make().String())
	case []Factory:
		for _, f := range v {
			b.WriteString(f.Make().Make().String())
		}

	// strings
	case string:
		if htmlEscape {
			b.WriteString(template.HTMLEscapeString(v))
		} else {
			b.WriteString(v)
		}
	case []string:
		for _, s := range v {
			if htmlEscape {
				b.WriteString(template.HTMLEscapeString(s))
			} else {
				b.WriteString(s)
			}
		}
	case func() string:
		s := v()
		if htmlEscape {
			b.WriteString(template.HTMLEscapeString(s))
		} else {
			b.WriteString(s)
		}
	case func() []string:
		for _, s := range v() {
			if htmlEscape {
				b.WriteString(template.HTMLEscapeString(s))
			} else {
				b.WriteString(s)
			}
		}

	// basic types
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64, bool:
		b.WriteString(fmt.Sprint(v))

	// stringer
	case fmt.Stringer:
		s := v.String()
		if htmlEscape {
			b.WriteString(template.HTMLEscapeString(s))
		} else {
			b.WriteString(s)
		}
	case func() fmt.Stringer:
		s := v().String()
		if htmlEscape {
			b.WriteString(template.HTMLEscapeString(s))
		} else {
			b.WriteString(s)
		}

	// raw strings
	case Raw:
		for _, s := range v {
			b.WriteString(s)
		}
	case func() Raw:
		for _, s := range v() {
			b.WriteString(s)
		}

	// any values
	case []any:
		for _, item := range v {
			b.WriteString(makeString(item, htmlEscape))
		}
	case func() any:
		b.WriteString(makeString(v(), htmlEscape))
	case func() []any:
		for _, item := range v() {
			b.WriteString(makeString(item, htmlEscape))
		}

	// unsupported types
	default:
		panic(fmt.Sprintf("unsupported node type %T: %+v", val, val))
	}
	return b.String()
}

// A represents an anchor element
type A []any

// Make creates an HTML element for the anchor tag
func (a A) Make() Element { return Element{Nodes: a, Tag: Tag{Name: "a"}} }

// B represents a bold element
type B []any

// Make creates an HTML element for the bold tag
func (b B) Make() Element { return Element{Nodes: b, Tag: Tag{Name: "b"}} }

// Blockquote represents a blockquote element
type Blockquote []any

// Make creates an HTML element for the blockquote tag
func (b Blockquote) Make() Element {
	return Element{Nodes: b, Tag: Tag{Name: "blockquote"}}
}

// Br represents a line break element
type Br []any

// Make creates an HTML element for the br tag
func (br Br) Make() Element {
	return Element{Nodes: br, Tag: Tag{Name: "br", NoClose: true}}
}

// Body represents a body element
type Body []any

// Make creates an HTML element for the body tag
func (b Body) Make() Element { return Element{Nodes: b, Tag: Tag{Name: "body"}} }

// Button represents a button element
type Button []any

// Make creates an HTML element for the button tag
func (b Button) Make() Element { return Element{Nodes: b, Tag: Tag{Name: "button"}} }

// Code represents a code element
type Code []any

// Make creates an HTML element for the code tag
func (c Code) Make() Element { return Element{Nodes: c, Tag: Tag{Name: "code"}} }

// Div represents a div element
type Div []any

// Make creates an HTML element for the div tag
func (d Div) Make() Element { return Element{Nodes: d, Tag: Tag{Name: "div"}} }

// Em represents an emphasized element
type Em []any

// Make creates an HTML element for the em tag
func (e Em) Make() Element { return Element{Nodes: e, Tag: Tag{Name: "em"}} }

// Footer represents a footer element
type Footer []any

// Make creates an HTML element for the footer tag
func (f Footer) Make() Element { return Element{Nodes: f, Tag: Tag{Name: "footer"}} }

// Form represents a form element
type Form []any

// Make creates an HTML element for the form tag
func (f Form) Make() Element { return Element{Nodes: f, Tag: Tag{Name: "form"}} }

// H1 represents a level 1 heading element
type H1 []any

// Make creates an HTML element for the h1 tag
func (h H1) Make() Element { return Element{Nodes: h, Tag: Tag{Name: "h1"}} }

// H2 represents a level 2 heading element
type H2 []any

// Make creates an HTML element for the h2 tag
func (h H2) Make() Element { return Element{Nodes: h, Tag: Tag{Name: "h2"}} }

// H3 represents a level 3 heading element
type H3 []any

// Make creates an HTML element for the h3 tag
func (h H3) Make() Element { return Element{Nodes: h, Tag: Tag{Name: "h3"}} }

// H4 represents a level 4 heading element
type H4 []any

// Make creates an HTML element for the h4 tag
func (h H4) Make() Element { return Element{Nodes: h, Tag: Tag{Name: "h4"}} }

// H5 represents a level 5 heading element
type H5 []any

// Make creates an HTML element for the h5 tag
func (h H5) Make() Element { return Element{Nodes: h, Tag: Tag{Name: "h5"}} }

// H6 represents a level 6 heading element
type H6 []any

// Make creates an HTML element for the h6 tag
func (h H6) Make() Element { return Element{Nodes: h, Tag: Tag{Name: "h6"}} }

// Head represents a head element
type Head []any

// Make creates an HTML element for the head tag
func (h Head) Make() Element { return Element{Nodes: h, Tag: Tag{Name: "head"}} }

// Header represents a header element
type Header []any

// Make creates an HTML element for the header tag
func (h Header) Make() Element { return Element{Nodes: h, Tag: Tag{Name: "header"}} }

// Hr represents a horizontal rule element
type Hr []any

// Make creates an HTML element for the hr tag
func (h Hr) Make() Element {
	return Element{Nodes: h, Tag: Tag{Name: "hr", NoClose: true}}
}

// I represents an italic element
type I []any

// Make creates an HTML element for the i tag
func (i I) Make() Element { return Element{Nodes: i, Tag: Tag{Name: "i"}} }

// Iframe represents an inline frame element
type Iframe []any

// Make creates an HTML element for the iframe tag
func (i Iframe) Make() Element { return Element{Nodes: i, Tag: Tag{Name: "iframe"}} }

// Img represents an image element
type Img []any

// Make creates an HTML element for the img tag
func (i Img) Make() Element {
	return Element{Nodes: i, Tag: Tag{Name: "img", NoClose: true}}
}

// Input represents an input element
type Input []any

// Make creates an HTML element for the input tag
func (i Input) Make() Element {
	return Element{Nodes: i, Tag: Tag{Name: "input", NoClose: true}}
}

// Label represents a label element
type Label []any

// Make creates an HTML element for the label tag
func (l Label) Make() Element { return Element{Nodes: l, Tag: Tag{Name: "label"}} }

// Li represents a list item element
type Li []any

// Make creates an HTML element for the li tag
func (l Li) Make() Element { return Element{Nodes: l, Tag: Tag{Name: "li"}} }

// Link represents a link element
type Link []any

// Make creates an HTML element for the link tag
func (l Link) Make() Element {
	return Element{Nodes: l, Tag: Tag{Name: "link", NoClose: true}}
}

// Main represents a main element
type Main []any

// Make creates an HTML element for the main tag
func (m Main) Make() Element { return Element{Nodes: m, Tag: Tag{Name: "main"}} }

// Meta represents a meta element
type Meta []any

// Make creates an HTML element for the meta tag
func (m Meta) Make() Element {
	return Element{Nodes: m, Tag: Tag{Name: "meta", NoClose: true}}
}

// Nav represents a navigation element
type Nav []any

// Make creates an HTML element for the nav tag
func (n Nav) Make() Element { return Element{Nodes: n, Tag: Tag{Name: "nav"}} }

// Noscript represents a noscript element
type NoScript []any

// Make creates an HTML element for the noscript tag
func (n NoScript) Make() Element { return Element{Nodes: n, Tag: Tag{Name: "noscript"}} }

// Ol represents an ordered list element
type Ol []any

// Make creates an HTML element for the ol tag
func (ol Ol) Make() Element { return Element{Nodes: ol, Tag: Tag{Name: "ol"}} }

// Option represents an option element
type Option []any

// Make creates an HTML element for the option tag
func (o Option) Make() Element { return Element{Nodes: o, Tag: Tag{Name: "option"}} }

// P represents a paragraph element
type P []any

// Make creates an HTML element for the p tag
func (p P) Make() Element { return Element{Nodes: p, Tag: Tag{Name: "p"}} }

// Pre represents a preformatted text element
type Pre []any

// Make creates an HTML element for the pre tag
func (p Pre) Make() Element { return Element{Nodes: p, Tag: Tag{Name: "pre"}} }

// Raw represents raw strings that should not be escaped
type Raw []string

// Script represents a script element
type Script []any

// Make creates an HTML element for the script tag and disables HTML escaping
func (s Script) Make() Element {
	return Element{Raw: true, Nodes: s, Tag: Tag{Name: "script"}}
}

// Section represents a section element
type Section []any

// Make creates an HTML element for the section tag
func (s Section) Make() Element { return Element{Nodes: s, Tag: Tag{Name: "section"}} }

// Select represents a select element
type Select []any

// Make creates an HTML element for the select tag
func (s Select) Make() Element { return Element{Nodes: s, Tag: Tag{Name: "select"}} }

// Small represents a small element
type Small []any

// Make creates an HTML element for the small tag
func (s Small) Make() Element { return Element{Nodes: s, Tag: Tag{Name: "small"}} }

// Span represents a span element
type Span []any

// Make creates an HTML element for the span tag
func (s Span) Make() Element { return Element{Nodes: s, Tag: Tag{Name: "span"}} }

// Strong represents a strong element
type Strong []any

// Make creates an HTML element for the strong tag
func (s Strong) Make() Element { return Element{Nodes: s, Tag: Tag{Name: "strong"}} }

// Style represents a style element
type Style []any

// Make creates an HTML element for the style tag and disables HTML escaping
func (s Style) Make() Element {
	return Element{Raw: true, Nodes: s, Tag: Tag{Name: "style"}}
}

// Table represents a table element
type Table []any

// Make creates an HTML element for the table tag
func (t Table) Make() Element { return Element{Nodes: t, Tag: Tag{Name: "table"}} }

// Tbody represents a table body element
type Tbody []any

// Make creates an HTML element for the tbody tag
func (t Tbody) Make() Element { return Element{Nodes: t, Tag: Tag{Name: "tbody"}} }

// Td represents a table data cell element
type Td []any

// Make creates an HTML element for the td tag
func (t Td) Make() Element { return Element{Nodes: t, Tag: Tag{Name: "td"}} }

// Textarea represents a textarea element
type Textarea []any

// Make creates an HTML element for the textarea tag
func (t Textarea) Make() Element { return Element{Nodes: t, Tag: Tag{Name: "textarea"}} }

// Tfoot represents a table footer element
type Tfoot []any

// Make creates an HTML element for the tfoot tag
func (t Tfoot) Make() Element { return Element{Nodes: t, Tag: Tag{Name: "tfoot"}} }

// Th represents a table header cell element
type Th []any

// Make creates an HTML element for the th tag
func (t Th) Make() Element { return Element{Nodes: t, Tag: Tag{Name: "th"}} }

// Thead represents a table header element
type Thead []any

// Make creates an HTML element for the thead tag
func (t Thead) Make() Element { return Element{Nodes: t, Tag: Tag{Name: "thead"}} }

// Tr represents a table row element
type Tr []any

// Make creates an HTML element for the tr tag
func (t Tr) Make() Element { return Element{Nodes: t, Tag: Tag{Name: "tr"}} }

// Title represents a title element
type Title []any

// Make creates an HTML element for the title tag
func (t Title) Make() Element { return Element{Nodes: t, Tag: Tag{Name: "title"}} }

// U represents an underlined element
type U []any

// Make creates an HTML element for the u tag
func (u U) Make() Element { return Element{Nodes: u, Tag: Tag{Name: "u"}} }

// Ul represents an unordered list element
type Ul []any

// Make creates an HTML element for the ul tag
func (u Ul) Make() Element { return Element{Nodes: u, Tag: Tag{Name: "ul"}} }
