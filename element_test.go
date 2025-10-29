package hx

import (
	"fmt"
	"testing"

	"github.com/shayanderson/hx/attr"
)

func TestElementString(t *testing.T) {
	e := Element{
		Tag: Tag{Name: "div"},
		Nodes: []any{
			attr.Attr{Key: "class", Value: "container main"},
			attr.ID("main"),
			"Hello, World!",
		},
	}
	want := `<div class="container main" id="main">Hello, World!</div>`
	got := e.String()
	if got != want {
		t.Errorf("Element.String() = %q; want %q", got, want)
	}

	defer func() {
		want := "Element.Tag.Name is required"
		if r := recover(); r == nil || r != want {
			t.Errorf("Element.String did not panic; want panic with %q", want)
		}
	}()
	eInvalid := Element{
		Tag: Tag{},
	}
	_ = eInvalid.String()
	t.Fatal("Expected panic for Element with empty Tag.Name")
}

func TestElementStringUnsupported(t *testing.T) {
	defer func() {
		want := "unsupported node type struct { ID string }: {ID:123}"
		if r := recover(); r == nil || r != want {
			t.Errorf("Element.String panic got %q; want %q", r, want)
		}
	}()
	e := Element{
		Tag: Tag{Name: "div"},
		Nodes: []any{
			struct{ ID string }{ID: "123"},
		},
	}
	_ = e.String()
	t.Fatal("Expected panic for unsupported type in Element.Nodes")
}

type mockComponent struct {
	element Element
}

func (mc mockComponent) Make() Element {
	return mc.element
}

func TestMakeStringComponent(t *testing.T) {
	mc := mockComponent{
		element: Element{
			Tag:   Tag{Name: "span"},
			Nodes: []any{"content"},
		},
	}
	got := makeString(mc, true)
	want := `<span>content</span>`
	if got != want {
		t.Errorf("makeString(Component) = %q; want %q", got, want)
	}

	mc2 := mockComponent{
		element: Element{
			Tag:   Tag{Name: "p"},
			Nodes: []any{"paragraph"},
		},
	}
	r := []Component{mc, mc2}
	got = makeString(r, true)
	want = `<span>content</span><p>paragraph</p>`
	if got != want {
		t.Errorf("makeString([]Component) = %q; want %q", got, want)
	}

	fn := func() Component { return mc2 }
	got = makeString(fn, true)
	want = `<p>paragraph</p>`
	if got != want {
		t.Errorf("makeString(func() Component) = %q; want %q", got, want)
	}

	fn2 := func() []Component { return []Component{mc, mc2} }
	got = makeString(fn2, true)
	want = `<span>content</span><p>paragraph</p>`
	if got != want {
		t.Errorf("makeString(func() []Component) = %q; want %q", got, want)
	}
}

func TestMakeStringElement(t *testing.T) {
	e := Div{"div", " content"}
	want := `<div>div content</div>`
	got := makeString(e.Make(), true)
	if got != want {
		t.Errorf("makeString(Div) = %q; want %q", got, want)
	}
}

type mockFactory struct {
	element Element
}

func (mf mockFactory) Make() Component {
	return &mockComponent{element: mf.element}
}

func TestMakeStringFactory(t *testing.T) {
	mf := mockFactory{
		element: Element{
			Tag:   Tag{Name: "section"},
			Nodes: []any{"section content"},
		},
	}
	got := makeString(mf, true)
	want := `<section>section content</section>`
	if got != want {
		t.Errorf("makeString(Factory) = %q; want %q", got, want)
	}

	mf2 := mockFactory{
		element: Element{
			Tag:   Tag{Name: "div"},
			Nodes: []any{"div content"},
		},
	}
	r := []Factory{mf, mf2}
	got = makeString(r, true)
	want = `<section>section content</section><div>div content</div>`
	if got != want {
		t.Errorf("makeString([]Factory) = %q; want %q", got, want)
	}
}

func TestMakeStringStrings(t *testing.T) {
	s := "plain string"
	got := makeString(s, true)
	want := "plain string"
	if got != want {
		t.Errorf("makeString(string) = %q; want %q", got, want)
	}

	s = "<b>bold</b>"
	got = makeString(s, true)
	want = "&lt;b&gt;bold&lt;/b&gt;"
	if got != want {
		t.Errorf("makeString(string with HTML escape) = %q; want %q", got, want)
	}

	s = "<b>bold</b>"
	got = makeString(s, false)
	want = "<b>bold</b>"
	if got != want {
		t.Errorf("makeString(string without HTML escape) = %q; want %q", got, want)
	}

	ss := []string{"first", "second", "third"}
	got = makeString(ss, true)
	want = "firstsecondthird"
	if got != want {
		t.Errorf("makeString([]string) = %q; want %q", got, want)
	}

	ss = []string{"<i>one</i>", "<i>two</i>"}
	got = makeString(ss, true)
	want = "&lt;i&gt;one&lt;/i&gt;&lt;i&gt;two&lt;/i&gt;"
	if got != want {
		t.Errorf("makeString([]string with HTML escape) = %q; want %q", got, want)
	}

	ss = []string{"<i>one</i>", "<i>two</i>"}
	got = makeString(ss, false)
	want = "<i>one</i><i>two</i>"
	if got != want {
		t.Errorf("makeString([]string without HTML escape) = %q; want %q", got, want)
	}

	fn := func() string { return "function string" }
	got = makeString(fn, true)
	want = "function string"
	if got != want {
		t.Errorf("makeString(func() string) = %q; want %q", got, want)
	}

	fn = func() string { return "<script>" }
	got = makeString(fn, true)
	want = "&lt;script&gt;"
	if got != want {
		t.Errorf("makeString(func() string with HTML escape) = %q; want %q", got, want)
	}

	fn = func() string { return "<script>" }
	got = makeString(fn, false)
	want = "<script>"
	if got != want {
		t.Errorf("makeString(func() string without HTML escape) = %q; want %q", got, want)
	}

	fn2 := func() []string { return []string{"one", "two"} }
	got = makeString(fn2, true)
	want = "onetwo"
	if got != want {
		t.Errorf("makeString(func() []string) = %q; want %q", got, want)
	}

	fn2 = func() []string { return []string{"<b>one</b>", "<b>two</b>"} }
	got = makeString(fn2, true)
	want = "&lt;b&gt;one&lt;/b&gt;&lt;b&gt;two&lt;/b&gt;"
	if got != want {
		t.Errorf("makeString(func() []string with HTML escape) = %q; want %q", got, want)
	}

	fn2 = func() []string { return []string{"<b>one</b>", "<b>two</b>"} }
	got = makeString(fn2, false)
	want = "<b>one</b><b>two</b>"
	if got != want {
		t.Errorf("makeString(func() []string without HTML escape) = %q; want %q", got, want)
	}
}

func TestMakeStringBasicTypes(t *testing.T) {
	got := makeString(42, true)
	want := "42"
	if got != want {
		t.Errorf("makeString(int) = %q; want %q", got, want)
	}

	got = makeString(3.14, true)
	want = "3.14"
	if got != want {
		t.Errorf("makeString(float64) = %q; want %q", got, want)
	}

	got = makeString(true, true)
	want = "true"
	if got != want {
		t.Errorf("makeString(bool) = %q; want %q", got, want)
	}
}

type mockStringer struct {
	str string
}

func (ms mockStringer) String() string {
	return ms.str
}

func TestMakeStringStringer(t *testing.T) {
	ms := mockStringer{str: "mock stringer content"}
	got := makeString(ms, true)
	want := "mock stringer content"
	if got != want {
		t.Errorf("makeString(fmt.Stringer) = %q; want %q", got, want)
	}

	ms = mockStringer{str: "<tag>"}
	got = makeString(ms, true)
	want = "&lt;tag&gt;"
	if got != want {
		t.Errorf("makeString(fmt.Stringer with HTML escape) = %q; want %q", got, want)
	}

	ms = mockStringer{str: "<tag>"}
	got = makeString(ms, false)
	want = "<tag>"
	if got != want {
		t.Errorf("makeString(fmt.Stringer without HTML escape) = %q; want %q", got, want)
	}

	fn := func() fmt.Stringer { return mockStringer{str: "function stringer"} }
	got = makeString(fn, true)
	want = "function stringer"
	if got != want {
		t.Errorf("makeString(func() fmt.Stringer) = %q; want %q", got, want)
	}

	fn = func() fmt.Stringer { return mockStringer{str: "<div>"} }
	got = makeString(fn, true)
	want = "&lt;div&gt;"
	if got != want {
		t.Errorf("makeString(func() fmt.Stringer with HTML escape) = %q; want %q", got, want)
	}

	fn = func() fmt.Stringer { return mockStringer{str: "<div>"} }
	got = makeString(fn, false)
	want = "<div>"
	if got != want {
		t.Errorf("makeString(func() fmt.Stringer without HTML escape) = %q; want %q", got, want)
	}
}

func TestMakeStringRaw(t *testing.T) {
	r := Raw{"<raw>", "</raw>"}
	got := makeString(r, true)
	want := "<raw></raw>"
	if got != want {
		t.Errorf("makeString(Raw) = %q; want %q", got, want)
	}
	got = makeString(r, false)
	want = "<raw></raw>"
	if got != want {
		t.Errorf("makeString(Raw without HTML escape) = %q; want %q", got, want)
	}

	fn := func() Raw { return Raw{"<raw-func>", "</raw-func>"} }
	got = makeString(fn, true)
	want = "<raw-func></raw-func>"
	if got != want {
		t.Errorf("makeString(func() Raw) = %q; want %q", got, want)
	}
	got = makeString(fn, false)
	want = "<raw-func></raw-func>"
	if got != want {
		t.Errorf("makeString(func() Raw without HTML escape) = %q; want %q", got, want)
	}
}

func TestMakeStringAny(t *testing.T) {
	got := makeString([]any{"string", 100, 2.5, true}, true)
	want := "string1002.5true"
	if got != want {
		t.Errorf("makeString([]any) = %q; want %q", got, want)
	}

	fn := func() any {
		return "function any"
	}
	got = makeString(fn, true)
	want = "function any"
	if got != want {
		t.Errorf("makeString(func() any) = %q; want %q", got, want)
	}

	fn2 := func() []any {
		return []any{"func", " ", "any", 123}
	}
	got = makeString(fn2, true)
	want = "func any123"
	if got != want {
		t.Errorf("makeString(func() []any) = %q; want %q", got, want)
	}
}

func TestA(t *testing.T) {
	v := A{attr.Href("/test"), "click here"}.Make()
	want := `<a href="/test">click here</a>`
	got := v.String()
	if got != want {
		t.Errorf("A.Make().String() = %q; want %q", got, want)
	}
}
func TestB(t *testing.T) {
	v := B{attr.ID("1"), "bold", " text"}.Make()
	want := `<b id="1">bold text</b>`
	got := v.String()
	if got != want {
		t.Errorf("B.Make().String() = %q; want %q", got, want)
	}
}

func TestBlockquote(t *testing.T) {
	v := Blockquote{attr.ID(1), "This is a", " quote."}.Make()
	want := `<blockquote id="1">This is a quote.</blockquote>`
	got := v.String()
	if got != want {
		t.Errorf("Blockquote.Make().String() = %q; want %q", got, want)
	}
}

func TestBr(t *testing.T) {
	v := Br{attr.ID("br1")}.Make()
	want := `<br id="br1">`
	got := v.String()
	if got != want {
		t.Errorf("Br.Make().String() = %q; want %q", got, want)
	}
}

func TestBody(t *testing.T) {
	v := Body{attr.Class("main-body"), "Body content.", Div{"test"}}.Make()
	want := `<body class="main-body">Body content.<div>test</div></body>`
	got := v.String()
	if got != want {
		t.Errorf("Body.Make().String() = %q; want %q", got, want)
	}
}

func TestButton(t *testing.T) {
	v := Button{attr.Type("submit"), "click", " here"}.Make()
	want := `<button type="submit">click here</button>`
	got := v.String()
	if got != want {
		t.Errorf("Button.Make().String() = %q; want %q", got, want)
	}
}

func TestCode(t *testing.T) {
	v := Code{attr.Class("code-block"), "code content", " here"}.Make()
	want := `<code class="code-block">code content here</code>`
	got := v.String()
	if got != want {
		t.Errorf("Code.Make().String() = %q; want %q", got, want)
	}
}

func TestDiv(t *testing.T) {
	v := Div{attr.ID(11).Style("color:red;"), "div content", " here"}.Make()
	want := `<div id="11" style="color:red;">div content here</div>`
	got := v.String()
	if got != want {
		t.Errorf("Div.Make().String() = %q; want %q", got, want)
	}
}

func TestEm(t *testing.T) {
	v := Em{attr.Title("emphasized"), "emphasized text", " here"}.Make()
	want := `<em title="emphasized">emphasized text here</em>`
	got := v.String()
	if got != want {
		t.Errorf("Em.Make().String() = %q; want %q", got, want)
	}
}

func TestFooter(t *testing.T) {
	v := Footer{attr.Data("role", "contentinfo"), "footer content", " here"}.Make()
	want := `<footer data-role="contentinfo">footer content here</footer>`
	got := v.String()
	if got != want {
		t.Errorf("Footer.Make().String() = %q; want %q", got, want)
	}
}

func TestForm(t *testing.T) {
	v := Form{attr.Action("/submit").Method("post"), "form content", " here"}.Make()
	want := `<form action="/submit" method="post">form content here</form>`
	got := v.String()
	if got != want {
		t.Errorf("Form.Make().String() = %q; want %q", got, want)
	}
}

func TestH1(t *testing.T) {
	v := H1{attr.Class("header"), "Header 1", " here"}.Make()
	want := `<h1 class="header">Header 1 here</h1>`
	got := v.String()
	if got != want {
		t.Errorf("H1.Make().String() = %q; want %q", got, want)
	}
}

func TestH2(t *testing.T) {
	v := H2{attr.Class("header2"), "Header 2", " here"}.Make()
	want := `<h2 class="header2">Header 2 here</h2>`
	got := v.String()
	if got != want {
		t.Errorf("H2.Make().String() = %q; want %q", got, want)
	}
}

func TestH3(t *testing.T) {
	v := H3{attr.Class("header3"), "Header 3", " here"}.Make()
	want := `<h3 class="header3">Header 3 here</h3>`
	got := v.String()
	if got != want {
		t.Errorf("H3.Make().String() = %q; want %q", got, want)
	}
}

func TestH4(t *testing.T) {
	v := H4{attr.Class("header4"), "Header 4", " here"}.Make()
	want := `<h4 class="header4">Header 4 here</h4>`
	got := v.String()
	if got != want {
		t.Errorf("H4.Make().String() = %q; want %q", got, want)
	}
}

func TestH5(t *testing.T) {
	v := H5{attr.Class("header5"), "Header 5", " here"}.Make()
	want := `<h5 class="header5">Header 5 here</h5>`
	got := v.String()
	if got != want {
		t.Errorf("H5.Make().String() = %q; want %q", got, want)
	}
}

func TestH6(t *testing.T) {
	v := H6{attr.Class("header6"), "Header 6", " here"}.Make()
	want := `<h6 class="header6">Header 6 here</h6>`
	got := v.String()
	if got != want {
		t.Errorf("H6.Make().String() = %q; want %q", got, want)
	}
}

func TestHead(t *testing.T) {
	v := Head{attr.ID(1), Title{"Test Page"}}.Make()
	want := `<head id="1"><title>Test Page</title></head>`
	got := v.String()
	if got != want {
		t.Errorf("Head.Make().String() = %q; want %q", got, want)
	}
}

func TestHeader(t *testing.T) {
	v := Header{attr.ID("main-header"), "Header content", " here"}.Make()
	want := `<header id="main-header">Header content here</header>`
	got := v.String()
	if got != want {
		t.Errorf("Header.Make().String() = %q; want %q", got, want)
	}
}

func TestHr(t *testing.T) {
	v := Hr{attr.ID("hr1")}.Make()
	want := `<hr id="hr1">`
	got := v.String()
	if got != want {
		t.Errorf("Hr.Make().String() = %q; want %q", got, want)
	}
}

func TestI(t *testing.T) {
	v := I{attr.Class("italic"), "italic text", " here"}.Make()
	want := `<i class="italic">italic text here</i>`
	got := v.String()
	if got != want {
		t.Errorf("I.Make().String() = %q; want %q", got, want)
	}
}

func TestIframe(t *testing.T) {
	v := Iframe{attr.Src("https://example.com"), attr.Width(600), attr.Height(400)}.Make()
	want := `<iframe src="https://example.com" width="600" height="400"></iframe>`
	got := v.String()
	if got != want {
		t.Errorf("Iframe.Make().String() = %q; want %q", got, want)
	}
}

func TestImg(t *testing.T) {
	v := Img{attr.Src("/image.png"), attr.Alt("An image"), attr.Width(300)}.Make()
	want := `<img src="/image.png" alt="An image" width="300">`
	got := v.String()
	if got != want {
		t.Errorf("Img.Make().String() = %q; want %q", got, want)
	}
}

func TestInput(t *testing.T) {
	v := Input{attr.Type("text"), attr.Name("username"), attr.Value("user1")}.Make()
	want := `<input type="text" name="username" value="user1">`
	got := v.String()
	if got != want {
		t.Errorf("Input.Make().String() = %q; want %q", got, want)
	}
}

func TestLabel(t *testing.T) {
	v := Label{attr.For("input1"), "Input Label"}.Make()
	want := `<label for="input1">Input Label</label>`
	got := v.String()
	if got != want {
		t.Errorf("Label.Make().String() = %q; want %q", got, want)
	}
}

func TestLi(t *testing.T) {
	v := Li{attr.Class("list-item"), "List item content"}.Make()
	want := `<li class="list-item">List item content</li>`
	got := v.String()
	if got != want {
		t.Errorf("Li.Make().String() = %q; want %q", got, want)
	}
}

func TestLink(t *testing.T) {
	v := Link{attr.Rel("stylesheet"), attr.Href("/styles.css")}.Make()
	want := `<link rel="stylesheet" href="/styles.css">`
	got := v.String()
	if got != want {
		t.Errorf("Link.Make().String() = %q; want %q", got, want)
	}
}

func TestMain(t *testing.T) {
	v := Main{attr.ID("main-content"), "Main content here."}.Make()
	want := `<main id="main-content">Main content here.</main>`
	got := v.String()
	if got != want {
		t.Errorf("Main.Make().String() = %q; want %q", got, want)
	}
}

func TestMeta(t *testing.T) {
	v := Meta{
		attr.Charset("UTF-8"),
		attr.Name("viewport").Content("width=device-width, initial-scale=1"),
	}.Make()
	want := `<meta charset="UTF-8" name="viewport" content="width=device-width, initial-scale=1">`
	got := v.String()
	if got != want {
		t.Errorf("Meta.Make().String() = %q; want %q", got, want)
	}
}

func TestNav(t *testing.T) {
	v := Nav{attr.Class("navbar"), "Navigation", " content"}.Make()
	want := `<nav class="navbar">Navigation content</nav>`
	got := v.String()
	if got != want {
		t.Errorf("Nav.Make().String() = %q; want %q", got, want)
	}
}

func TestNoScript(t *testing.T) {
	v := NoScript{attr.ID("no-script"), "Please enable JavaScript."}.Make()
	want := `<noscript id="no-script">Please enable JavaScript.</noscript>`
	got := v.String()
	if got != want {
		t.Errorf("NoScript.Make().String() = %q; want %q", got, want)
	}
}

func TestOl(t *testing.T) {
	v := Ol{attr.Class("ordered-list"), Li{"First item"}, Li{"Second item"}}.Make()
	want := `<ol class="ordered-list"><li>First item</li><li>Second item</li></ol>`
	got := v.String()
	if got != want {
		t.Errorf("Ol.Make().String() = %q; want %q", got, want)
	}
}

func TestOption(t *testing.T) {
	v := Option{attr.Value("1"), "Option 1"}.Make()
	want := `<option value="1">Option 1</option>`
	got := v.String()
	if got != want {
		t.Errorf("Option.Make().String() = %q; want %q", got, want)
	}
}

func TestP(t *testing.T) {
	v := P{attr.Class("paragraph"), "This is a paragraph."}.Make()
	want := `<p class="paragraph">This is a paragraph.</p>`
	got := v.String()
	if got != want {
		t.Errorf("P.Make().String() = %q; want %q", got, want)
	}
}

func TestPre(t *testing.T) {
	v := Pre{attr.ID("pre1"), "Preformatted", " text"}.Make()
	want := `<pre id="pre1">Preformatted text</pre>`
	got := v.String()
	if got != want {
		t.Errorf("Pre.Make().String() = %q; want %q", got, want)
	}
}

func TestRaw(t *testing.T) {
	v := Raw{"<div>Raw content</div>"}
	want := `<div>Raw content</div>`
	got := makeString(v, true)
	if got != want {
		t.Errorf("makeString(Raw) = %q; want %q", got, want)
	}
}

func TestScript(t *testing.T) {
	v := Script{"console.log('Hello, world!');"}
	want := `<script>console.log('Hello, world!');</script>`
	got := v.Make().String()
	if got != want {
		t.Errorf("Script.Make().String() = %q; want %q", got, want)
	}
}

func TestSection(t *testing.T) {
	v := Section{attr.ID("section1"), "Section content", "  here."}.Make()
	want := `<section id="section1">Section content  here.</section>`
	got := v.String()
	if got != want {
		t.Errorf("Section.Make().String() = %q; want %q", got, want)
	}
}

func TestSelect(t *testing.T) {
	v := Select{
		attr.Name("options"),
		Option{attr.Value("1"), "Option 1"},
		Option{attr.Value("2"), "Option 2"},
	}.Make()
	want := `<select name="options"><option value="1">Option 1</option><option value="2">Option 2</option></select>`
	got := v.String()
	if got != want {
		t.Errorf("Select.Make().String() = %q; want %q", got, want)
	}
}

func TestSmall(t *testing.T) {
	v := Small{attr.Class("small-text"), "This is small", " text."}.Make()
	want := `<small class="small-text">This is small text.</small>`
	got := v.String()
	if got != want {
		t.Errorf("Small.Make().String() = %q; want %q", got, want)
	}
}

func TestSpan(t *testing.T) {
	v := Span{attr.Style("color:blue;"), "Span content", " here."}.Make()
	want := `<span style="color:blue;">Span content here.</span>`
	got := v.String()
	if got != want {
		t.Errorf("Span.Make().String() = %q; want %q", got, want)
	}
}

func TestStrong(t *testing.T) {
	v := Strong{attr.Class("strong-text"), "Strong content", " here."}.Make()
	want := `<strong class="strong-text">Strong content here.</strong>`
	got := v.String()
	if got != want {
		t.Errorf("Strong.Make().String() = %q; want %q", got, want)
	}
}

func TestStyle(t *testing.T) {
	v := Style{"body { background-color: #f0f0f0; }"}.Make()
	want := `<style>body { background-color: #f0f0f0; }</style>`
	got := v.String()
	if got != want {
		t.Errorf("Style.Make().String() = %q; want %q", got, want)
	}
}

func TestTable(t *testing.T) {
	v := Table{
		attr.ID(1),
		Tbody{
			Tr{
				Td{"Cell 1"},
				Td{"Cell 2"},
			},
		},
	}.Make()
	want := `<table id="1"><tbody><tr><td>Cell 1</td><td>Cell 2</td></tr></tbody></table>`
	got := v.String()
	if got != want {
		t.Errorf("Table.Make().String() = %q; want %q", got, want)
	}
}

func TestTbody(t *testing.T) {
	v := Tbody{
		Tr{
			Td{"Row 1, Cell 1"},
			Td{"Row 1, Cell 2"},
		},
		Tr{
			Td{"Row 2, Cell 1"},
			Td{"Row 2, Cell 2"},
		},
	}.Make()
	want := `<tbody><tr><td>Row 1, Cell 1</td><td>Row 1, Cell 2</td></tr><tr><td>Row 2, Cell 1</td><td>Row 2, Cell 2</td></tr></tbody>`
	got := v.String()
	if got != want {
		t.Errorf("Tbody.Make().String() = %q; want %q", got, want)
	}
}

func TestTd(t *testing.T) {
	v := Td{attr.ID(2), "Table data cell content"}.Make()
	want := `<td id="2">Table data cell content</td>`
	got := v.String()
	if got != want {
		t.Errorf("Td.Make().String() = %q; want %q", got, want)
	}
}

func TestTextarea(t *testing.T) {
	v := Textarea{attr.Name("comments"), "Initial content", "."}.Make()
	want := `<textarea name="comments">Initial content.</textarea>`
	got := v.String()
	if got != want {
		t.Errorf("Textarea.Make().String() = %q; want %q", got, want)
	}
}

func TestTfoot(t *testing.T) {
	v := Tfoot{
		attr.Class("table-footer"),
		Tr{
			Td{"Footer Cell 1"},
			Td{"Footer Cell 2"},
		},
	}.Make()
	want := `<tfoot class="table-footer"><tr><td>Footer Cell 1</td><td>Footer Cell 2</td></tr></tfoot>`
	got := v.String()
	if got != want {
		t.Errorf("Tfoot.Make().String() = %q; want %q", got, want)
	}
}

func TestTh(t *testing.T) {
	v := Th{attr.ID(1), "Header Cell"}.Make()
	want := `<th id="1">Header Cell</th>`
	got := v.String()
	if got != want {
		t.Errorf("Th.Make().String() = %q; want %q", got, want)
	}
}

func TestThead(t *testing.T) {
	v := Thead{
		attr.Class("table-header"),
		Tr{
			Th{"Header 1"},
			Th{"Header 2"},
		},
	}.Make()
	want := `<thead class="table-header"><tr><th>Header 1</th><th>Header 2</th></tr></thead>`
	got := v.String()
	if got != want {
		t.Errorf("Thead.Make().String() = %q; want %q", got, want)
	}
}

func TestTr(t *testing.T) {
	v := Tr{
		attr.ID("row1"),
		Td{"Row 1, Cell 1"},
		Td{"Row 1, Cell 2"},
	}.Make()
	want := `<tr id="row1"><td>Row 1, Cell 1</td><td>Row 1, Cell 2</td></tr>`
	got := v.String()
	if got != want {
		t.Errorf("Tr.Make().String() = %q; want %q", got, want)
	}
}

func TestTitle(t *testing.T) {
	v := Title{"Test Page Title", " here."}.Make()
	want := `<title>Test Page Title here.</title>`
	got := v.String()
	if got != want {
		t.Errorf("Title.Make().String() = %q; want %q", got, want)
	}
}

func TestU(t *testing.T) {
	v := U{attr.Class("underlined"), "Underlined text", " here."}.Make()
	want := `<u class="underlined">Underlined text here.</u>`
	got := v.String()
	if got != want {
		t.Errorf("U.Make().String() = %q; want %q", got, want)
	}
}

func TestUl(t *testing.T) {
	v := Ul{attr.Class("unordered-list"), Li{"Item 1"}, Li{"Item 2"}}.Make()
	want := `<ul class="unordered-list"><li>Item 1</li><li>Item 2</li></ul>`
	got := v.String()
	if got != want {
		t.Errorf("Ul.Make().String() = %q; want %q", got, want)
	}
}
