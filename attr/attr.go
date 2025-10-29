package attr

import (
	"fmt"
	"html/template"
	"strings"
)

// Attr represents a single HTML attribute
type Attr struct {
	Key     string // attribute name
	NoValue bool   // if true, attribute has no value (e.g., "disabled")
	Value   string // attribute value
}

// string returns the string representation of the attribute
// panics if the attribute key is empty
func (a Attr) string() string {
	if a.Key == "" {
		panic("attribute key cannot be empty")
	}
	if a.NoValue {
		return a.Key
	}
	return fmt.Sprintf(`%s="%s"`, a.Key, strings.TrimSpace(template.HTMLEscapeString(a.Value)))
}

// Attrs represents a collection of HTML attributes
type Attrs []Attr

// String returns the string representation of the attributes
// panics if there are duplicate attribute keys
func (a Attrs) String() string {
	var b strings.Builder
	keys := map[string]struct{}{}
	for i, v := range a {
		if i > 0 {
			b.WriteString(" ")
		}
		b.WriteString(v.string())
		if _, ok := keys[v.Key]; ok {
			panic(fmt.Sprintf(
				"duplicate attribute not allowed: %q in attributes: %s", v.Key, b.String(),
			))
		}
		keys[v.Key] = struct{}{}
	}
	return b.String()
}

// makeString converts various types to their string representation for attribute values
// panics for unsupported types
// strings are HTML-escaped
func makeString(val any) string {
	var s string
	switch v := val.(type) {
	case string:
		s = template.HTMLEscapeString(v)

	case func() string:
		s = template.HTMLEscapeString(v())

	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64, bool:
		s = fmt.Sprint(v)

	default:
		panic(fmt.Sprintf("unsupported type for attribute value: %T", val))
	}
	return s
}

// makeStringValues joins multiple values into a single string separated by sep
func makeStringValues(sep string, vals ...any) string {
	var b strings.Builder
	for i, v := range vals {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(makeString(v))
	}
	return strings.TrimSpace(b.String())
}

// makeNoValue creates an attribute with no value
func makeNoValue(key string) Attr {
	return Attr{Key: key, NoValue: true}
}

// makeValue creates an attribute with a single value
func makeValue(key string, v any) Attr {
	return Attr{Key: key, Value: makeString(v)}
}

// makeValues creates an attribute with multiple values joined by no separator
func makeValues(key string, v ...any) Attr {
	return Attr{Key: key, Value: makeStringValues("", v...)}
}

// makeValuesSpace creates an attribute with multiple values joined by a single space separator
func makeValuesSpace(key string, v ...any) Attr {
	return Attr{Key: key, Value: makeStringValues(" ", v...)}
}

// Accept creates an "accept" attribute with the given values
func Accept(values ...any) Attrs {
	return Attrs{makeValues("accept", values...)}
}

// Accept creates an "accept" attribute with the given values
func (a Attrs) Accept(values ...any) Attrs {
	return append(a, makeValues("accept", values...))
}

// Action creates an "action" attribute with the given values
func Action(values ...any) Attrs {
	return Attrs{makeValues("action", values...)}
}

// Action creates an "action" attribute with the given values
func (a Attrs) Action(values ...any) Attrs {
	return append(a, makeValues("action", values...))
}

// Alt creates an "alt" attribute with the given values
func Alt(values ...any) Attrs {
	return Attrs{makeValues("alt", values...)}
}

// Alt creates an "alt" attribute with the given values
func (a Attrs) Alt(values ...any) Attrs {
	return append(a, makeValues("alt", values...))
}

// Aria creates an "aria-*" attribute with the given key and values
// for example, `Aria("label", "Close")` creates `aria-label="Close"`
func Aria(key string, values ...any) Attrs {
	return Attrs{makeValues("aria-"+key, values...)}
}

// Aria creates an "aria-*" attribute with the given key and values
// for example, `Attrs.Aria("label", "Close")` creates `aria-label="Close"`
func (a Attrs) Aria(key string, values ...any) Attrs {
	return append(a, makeValues("aria-"+key, values...))
}

// AriaHidden creates an "aria-hidden" attribute with the given boolean value
func AriaHidden(value bool) Attrs {
	return Attrs{makeValue("aria-hidden", value)}
}

// AriaHidden creates an "aria-hidden" attribute with the given boolean value
func (a Attrs) AriaHidden(value bool) Attrs {
	return append(a, makeValue("aria-hidden", value))
}

// Async creates an "async" attribute
func Async() Attrs {
	return Attrs{makeNoValue("async")}
}

// Async creates an "async" attribute
func (a Attrs) Async() Attrs {
	return append(a, makeNoValue("async"))
}

// AutoComplete creates an "autocomplete" attribute with the given values
// values are joined by a single space
// for example: `AutoComplete("f1","f2")` produces `autocomplete="f1 f2"`
func AutoComplete(values ...any) Attrs {
	return Attrs{makeValues("autocomplete", values...)}
}

// AutoComplete creates an "autocomplete" attribute with the given values
// values are joined by a single space
// for example: `Attrs.AutoComplete("f1","f2")` produces `autocomplete="f1 f2"`
func (a Attrs) AutoComplete(values ...any) Attrs {
	return append(a, makeValues("autocomplete", values...))
}

// AutoFocus creates an "autofocus" attribute
func AutoFocus() Attrs {
	return Attrs{makeNoValue("autofocus")}
}

// AutoFocus creates an "autofocus" attribute
func (a Attrs) AutoFocus() Attrs {
	return append(a, makeNoValue("autofocus"))
}

// Charset creates a "charset" attribute with the given values
func Charset(values ...any) Attrs {
	return Attrs{makeValues("charset", values...)}
}

// Charset creates a "charset" attribute with the given values
func (a Attrs) Charset(values ...any) Attrs {
	return append(a, makeValues("charset", values...))
}

// Checked creates a "checked" attribute
func Checked() Attrs {
	return Attrs{makeNoValue("checked")}
}

// Checked creates a "checked" attribute
func (a Attrs) Checked() Attrs {
	return append(a, makeNoValue("checked"))
}

// Class creates a "class" attribute with the given values
// values are joined by a single space
// for example: `Class("btn","btn-primary")` produces `class="btn btn-primary"`
func Class(values ...any) Attrs {
	return Attrs{makeValuesSpace("class", values...)}
}

// Class creates a "class" attribute with the given values
// values are joined by a single space
// for example: `Attrs.Class("btn","btn-primary")` produces `class="btn btn-primary"`
func (a Attrs) Class(values ...any) Attrs {
	return append(a, makeValuesSpace("class", values...))
}

// Content creates a "content" attribute with the given values
func Content(values ...any) Attrs {
	return Attrs{makeValues("content", values...)}
}

// Content creates a "content" attribute with the given values
func (a Attrs) Content(values ...any) Attrs {
	return append(a, makeValues("content", values...))
}

// CrossOrigin creates a "crossorigin" attribute with the given values
func CrossOrigin(values ...any) Attrs {
	return Attrs{makeValues("crossorigin", values...)}
}

// CrossOrigin creates a "crossorigin" attribute with the given values
func (a Attrs) CrossOrigin(values ...any) Attrs {
	return append(a, makeValues("crossorigin", values...))
}

// Data creates a "data-*" attribute with the given key and values
// for example, `Data("id", 123)` creates `data-id="123"`
func Data(key string, values ...any) Attrs {
	return Attrs{makeValues("data-"+key, values...)}
}

// Data creates a "data-*" attribute with the given key and values
// for example, `Attrs.Data("id", 123)` creates `data-id="123"`
func (a Attrs) Data(key string, values ...any) Attrs {
	return append(a, makeValues("data-"+key, values...))
}

// Defer creates a "defer" attribute
func Defer() Attrs {
	return Attrs{makeNoValue("defer")}
}

// Defer creates a "defer" attribute
func (a Attrs) Defer() Attrs {
	return append(a, makeNoValue("defer"))
}

// Disabled creates a "disabled" attribute
func Disabled() Attrs {
	return Attrs{makeNoValue("disabled")}
}

// Disabled creates a "disabled" attribute
func (a Attrs) Disabled() Attrs {
	return append(a, makeNoValue("disabled"))
}

// For creates a "for" attribute with the given values
func For(values ...any) Attrs {
	return Attrs{makeValues("for", values...)}
}

// For creates a "for" attribute with the given values
func (a Attrs) For(values ...any) Attrs {
	return append(a, makeValues("for", values...))
}

// Hidden creates a "hidden" attribute
func Hidden() Attrs {
	return Attrs{makeNoValue("hidden")}
}

// Hidden creates a "hidden" attribute
func (a Attrs) Hidden() Attrs {
	return append(a, makeNoValue("hidden"))
}

// Height creates a "height" attribute with the given values
func Height(values ...any) Attrs {
	return Attrs{makeValues("height", values...)}
}

// Height creates a "height" attribute with the given values
func (a Attrs) Height(values ...any) Attrs {
	return append(a, makeValues("height", values...))
}

// Href creates an "href" attribute with the given values
func Href(values ...any) Attrs {
	return Attrs{makeValues("href", values...)}
}

// Href creates an "href" attribute with the given values
func (a Attrs) Href(values ...any) Attrs {
	return append(a, makeValues("href", values...))
}

// ID creates an "id" attribute with the given values
func ID(values ...any) Attrs {
	return Attrs{makeValues("id", values...)}
}

// ID creates an "id" attribute with the given values
func (a Attrs) ID(values ...any) Attrs {
	return append(a, makeValues("id", values...))
}

// Integrity creates an "integrity" attribute with the given values
func Integrity(values ...any) Attrs {
	return Attrs{makeValues("integrity", values...)}
}

// Integrity creates an "integrity" attribute with the given values
func (a Attrs) Integrity(values ...any) Attrs {
	return append(a, makeValues("integrity", values...))
}

// Lang creates a "lang" attribute with the given values
func Lang(values ...any) Attrs {
	return Attrs{makeValues("lang", values...)}
}

// Lang creates a "lang" attribute with the given values
func (a Attrs) Lang(values ...any) Attrs {
	return append(a, makeValues("lang", values...))
}

// Loading creates a "loading" attribute with the given values
func Loading(values ...any) Attrs {
	return Attrs{makeValues("loading", values...)}
}

// Loading creates a "loading" attribute with the given values
func (a Attrs) Loading(values ...any) Attrs {
	return append(a, makeValues("loading", values...))
}

// Max creates a "max" attribute with the given values
func Max(values ...any) Attrs {
	return Attrs{makeValues("max", values...)}
}

// Max creates a "max" attribute with the given values
func (a Attrs) Max(values ...any) Attrs {
	return append(a, makeValues("max", values...))
}

// MaxLength creates a "maxlength" attribute with the given values
func MaxLength(values ...any) Attrs {
	return Attrs{makeValues("maxlength", values...)}
}

// MaxLength creates a "maxlength" attribute with the given values
func (a Attrs) MaxLength(values ...any) Attrs {
	return append(a, makeValues("maxlength", values...))
}

// Min creates a "min" attribute with the given values
func Min(values ...any) Attrs {
	return Attrs{makeValues("min", values...)}
}

// Min creates a "min" attribute with the given values
func (a Attrs) Min(values ...any) Attrs {
	return append(a, makeValues("min", values...))
}

// MinLength creates a "minlength" attribute with the given values
func MinLength(values ...any) Attrs {
	return Attrs{makeValues("minlength", values...)}
}

// MinLength creates a "minlength" attribute with the given values
func (a Attrs) MinLength(values ...any) Attrs {
	return append(a, makeValues("minlength", values...))
}

// Method creates a "method" attribute with the given values
func Method(values ...any) Attrs {
	return Attrs{makeValues("method", values...)}
}

// Method creates a "method" attribute with the given values
func (a Attrs) Method(values ...any) Attrs {
	return append(a, makeValues("method", values...))
}

// Multiple creates a "multiple" attribute
func Multiple() Attrs {
	return Attrs{makeNoValue("multiple")}
}

// Multiple creates a "multiple" attribute
func (a Attrs) Multiple() Attrs {
	return append(a, makeNoValue("multiple"))
}

// Name creates a "name" attribute with the given values
func Name(values ...any) Attrs {
	return Attrs{makeValues("name", values...)}
}

// Name creates a "name" attribute with the given values
func (a Attrs) Name(values ...any) Attrs {
	return append(a, makeValues("name", values...))
}

// NoValidate creates a "novalidate" attribute
func NoValidate() Attrs {
	return Attrs{makeNoValue("novalidate")}
}

// NoValidate creates a "novalidate" attribute
func (a Attrs) NoValidate() Attrs {
	return append(a, makeNoValue("novalidate"))
}

// OnChange creates an "onchange" attribute with the given values
func OnChange(values ...any) Attrs {
	return Attrs{makeValues("onchange", values...)}
}

// OnChange creates an "onchange" attribute with the given values
func (a Attrs) OnChange(values ...any) Attrs {
	return append(a, makeValues("onchange", values...))
}

// OnClick creates an "onclick" attribute with the given values
func OnClick(values ...any) Attrs {
	return Attrs{makeValues("onclick", values...)}
}

// OnClick creates an "onclick" attribute with the given values
func (a Attrs) OnClick(values ...any) Attrs {
	return append(a, makeValues("onclick", values...))
}

// OnSubmit creates an "onsubmit" attribute with the given values
func OnSubmit(values ...any) Attrs {
	return Attrs{makeValues("onsubmit", values...)}
}

// OnSubmit creates an "onsubmit" attribute with the given values
func (a Attrs) OnSubmit(values ...any) Attrs {
	return append(a, makeValues("onsubmit", values...))
}

// Pattern creates a "pattern" attribute with the given values
func Pattern(values ...any) Attrs {
	return Attrs{makeValues("pattern", values...)}
}

// Pattern creates a "pattern" attribute with the given values
func (a Attrs) Pattern(values ...any) Attrs {
	return append(a, makeValues("pattern", values...))
}

// Placeholder creates a "placeholder" attribute with the given values
func Placeholder(values ...any) Attrs {
	return Attrs{makeValues("placeholder", values...)}
}

// Placeholder creates a "placeholder" attribute with the given values
func (a Attrs) Placeholder(values ...any) Attrs {
	return append(a, makeValues("placeholder", values...))
}

// Preload creates a "preload" attribute with the given values
func Preload(values ...any) Attrs {
	return Attrs{makeValues("preload", values...)}
}

// Preload creates a "preload" attribute with the given values
func (a Attrs) Preload(values ...any) Attrs {
	return append(a, makeValues("preload", values...))
}

// ReadOnly creates a "readonly" attribute
func ReadOnly() Attrs {
	return Attrs{makeNoValue("readonly")}
}

// ReadOnly creates a "readonly" attribute
func (a Attrs) ReadOnly() Attrs {
	return append(a, makeNoValue("readonly"))
}

// ReferrerPolicy creates a "referrerpolicy" attribute with the given values
func ReferrerPolicy(values ...any) Attrs {
	return Attrs{makeValues("referrerpolicy", values...)}
}

// ReferrerPolicy creates a "referrerpolicy" attribute with the given values
func (a Attrs) ReferrerPolicy(values ...any) Attrs {
	return append(a, makeValues("referrerpolicy", values...))
}

// Rel creates a "rel" attribute with the given values
func Rel(values ...any) Attrs {
	return Attrs{makeValues("rel", values...)}
}

// Rel creates a "rel" attribute with the given values
func (a Attrs) Rel(values ...any) Attrs {
	return append(a, makeValues("rel", values...))
}

// Required creates a "required" attribute
func Required() Attrs {
	return Attrs{makeNoValue("required")}
}

// Required creates a "required" attribute
func (a Attrs) Required() Attrs {
	return append(a, makeNoValue("required"))
}

// Role creates a "role" attribute with the given values
func Role(values ...any) Attrs {
	return Attrs{makeValues("role", values...)}
}

// Role creates a "role" attribute with the given values
func (a Attrs) Role(values ...any) Attrs {
	return append(a, makeValues("role", values...))
}

// Rows creates a "rows" attribute with the given values
func Rows(values ...any) Attrs {
	return Attrs{makeValues("rows", values...)}
}

// Rows creates a "rows" attribute with the given values
func (a Attrs) Rows(values ...any) Attrs {
	return append(a, makeValues("rows", values...))
}

// Selected creates a "selected" attribute
func Selected() Attrs {
	return Attrs{makeNoValue("selected")}
}

// Selected creates a "selected" attribute
func (a Attrs) Selected() Attrs {
	return append(a, makeNoValue("selected"))
}

// Sizes creates a "sizes" attribute with the given values
func Sizes(values ...any) Attrs {
	return Attrs{makeValues("sizes", values...)}
}

// Sizes creates a "sizes" attribute with the given values
func (a Attrs) Sizes(values ...any) Attrs {
	return append(a, makeValues("sizes", values...))
}

// Spellcheck creates a "spellcheck" attribute with the given boolean value
func Spellcheck(value bool) Attrs {
	return Attrs{makeValue("spellcheck", value)}
}

// Spellcheck creates a "spellcheck" attribute with the given boolean value
func (a Attrs) Spellcheck(value bool) Attrs {
	return append(a, makeValue("spellcheck", value))
}

// Src creates a "src" attribute with the given values
func Src(values ...any) Attrs {
	return Attrs{makeValues("src", values...)}
}

// Src creates a "src" attribute with the given values
func (a Attrs) Src(values ...any) Attrs {
	return append(a, makeValues("src", values...))
}

// Step creates a "step" attribute with the given values
func Step(values ...any) Attrs {
	return Attrs{makeValues("step", values...)}
}

// Step creates a "step" attribute with the given values
func (a Attrs) Step(values ...any) Attrs {
	return append(a, makeValues("step", values...))
}

// Style creates a "style" attribute with the given values
// values are joined by a single space
// example: `Style("color:red;","font-size:14px;")` produces `style="color:red; font-size:14px;"`
func Style(values ...any) Attrs {
	return Attrs{makeValues("style", values...)}
}

// Style creates a "style" attribute with the given values
// values are joined by a single space
// example:
// `Attrs.Style("color:red;","font-size:14px;")` produces `style="color:red; font-size:14px;"`
func (a Attrs) Style(values ...any) Attrs {
	return append(a, makeValues("style", values...))
}

// TabIndex creates a "tabindex" attribute with the given values
func TabIndex(values ...any) Attrs {
	return Attrs{makeValues("tabindex", values...)}
}

// TabIndex creates a "tabindex" attribute with the given values
func (a Attrs) TabIndex(values ...any) Attrs {
	return append(a, makeValues("tabindex", values...))
}

// Target creates a "target" attribute with the given values
func Target(values ...any) Attrs {
	return Attrs{makeValues("target", values...)}
}

// Target creates a "target" attribute with the given values
func (a Attrs) Target(values ...any) Attrs {
	return append(a, makeValues("target", values...))
}

// Title creates a "title" attribute with the given values
func Title(values ...any) Attrs {
	return Attrs{makeValues("title", values...)}
}

// Title creates a "title" attribute with the given values
func (a Attrs) Title(values ...any) Attrs {
	return append(a, makeValues("title", values...))
}

// Type creates a "type" attribute with the given values
func Type(values ...any) Attrs {
	return Attrs{makeValues("type", values...)}
}

// Type creates a "type" attribute with the given values
func (a Attrs) Type(values ...any) Attrs {
	return append(a, makeValues("type", values...))
}

// Value creates a "value" attribute with the given values
func Value(values ...any) Attrs {
	return Attrs{makeValues("value", values...)}
}

// Value creates a "value" attribute with the given values
func (a Attrs) Value(values ...any) Attrs {
	return append(a, makeValues("value", values...))
}

// Width creates a "width" attribute with the given values
func Width(values ...any) Attrs {
	return Attrs{makeValues("width", values...)}
}

// Width creates a "width" attribute with the given values
func (a Attrs) Width(values ...any) Attrs {
	return append(a, makeValues("width", values...))
}
