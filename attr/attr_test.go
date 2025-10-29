package attr

import "testing"

func TestAttr_string(t *testing.T) {
	v := Attr{Key: "id", Value: "testId"}
	want := `id="testId"`
	got := v.string()
	if got != want {
		t.Errorf("Attr.string() = %q, want %q", got, want)
	}

	v = Attr{Key: "disabled", NoValue: true}
	want = "disabled"
	got = v.string()
	if got != want {
		t.Errorf("Attr.string() = %q, want %q", got, want)
	}

	v = Attr{Key: "test"}
	want = `test=""`
	got = v.string()
	if got != want {
		t.Errorf("Attr.string() = %q, want %q", got, want)
	}

	v = Attr{Key: "test", Value: `"test"`}
	want = `test="&#34;test&#34;"`
	got = v.string()
	if got != want {
		t.Errorf("Attr.string() = %q, want %q", got, want)
	}

	v = Attr{Key: "test", Value: "  spaced value  "}
	want = `test="spaced value"`
	got = v.string()
	if got != want {
		t.Errorf("Attr.string() = %q, want %q", got, want)
	}
}

func TestAttr_string_EmptyKey(t *testing.T) {
	defer func() {
		want := "attribute key cannot be empty"
		if r := recover(); r != nil && r != want {
			t.Errorf("Attr.string() panic = %q, want %q", r, want)
		}
	}()
	v := Attr{Key: "", Value: "value"}
	_ = v.string()
	t.Fatal("expected panic for empty attribute key, but did not panic")
}

func TestAttrs_String(t *testing.T) {
	attrs := Attrs{
		{Key: "id", Value: "main"},
		{Key: "class", Value: "container mx-auto"},
		{Key: "disabled", NoValue: true},
	}
	want := `id="main" class="container mx-auto" disabled`
	got := attrs.String()
	if got != want {
		t.Errorf("Attrs.String() = %q, want %q", got, want)
	}
}

func TestAttrs_String_DuplicateKey(t *testing.T) {
	defer func() {
		want := `duplicate attribute not allowed: "class" in attributes: id="main"` +
			` class="container" class="mx-auto"`
		if r := recover(); r != nil && r != want {
			t.Errorf("Attrs.String() panic = %q, want %q", r, want)
		}
	}()
	attrs := Attrs{
		{Key: "id", Value: "main"},
		{Key: "class", Value: "container"},
		{Key: "class", Value: "mx-auto"},
	}
	_ = attrs.String()
	t.Fatal("expected panic for duplicate attribute key, but did not panic")
}

func TestAttrs_BuilderString(t *testing.T) {
	r := ID("test-", 1).Class("btn", "btn-primary").Disabled()
	want := `id="test-1" class="btn btn-primary" disabled`
	if r.String() != want {
		t.Errorf("for builder Attrs.String() = %q, want %q", r.String(), want)
	}

	r = ID("test-", 1).Class("btn <test>").Disabled()
	want = `id="test-1" class="btn &amp;lt;test&amp;gt;" disabled`
	if r.String() != want {
		t.Errorf("for builder Attrs.String() = %q, want %q", r.String(), want)
	}
}

func TestMakeString(t *testing.T) {
	v := " example string "
	want := " example string "
	got := makeString(v)
	if got != want {
		t.Errorf("makeString(string) = %q, want %q", got, want)
	}

	v = "string with <tags> & special chars"
	want = "string with &lt;tags&gt; &amp; special chars"
	got = makeString(v)
	if got != want {
		t.Errorf("makeString(string with special chars) = %q, want %q", got, want)
	}

	vInt := 42
	want = "42"
	got = makeString(vInt)
	if got != want {
		t.Errorf("makeString(int) = %q, want %q", got, want)
	}

	vFloat := 3.14
	want = "3.14"
	got = makeString(vFloat)
	if got != want {
		t.Errorf("makeString(float64) = %q, want %q", got, want)
	}

	vBool := true
	want = "true"
	got = makeString(vBool)
	if got != want {
		t.Errorf("makeString(bool) = %q, want %q", got, want)
	}

	vFn := func() string { return "function string" }
	want = "function string"
	got = makeString(vFn)
	if got != want {
		t.Errorf("makeString(func()) = %q, want %q", got, want)
	}

	defer func() {
		want := "unsupported type for attribute value: []int"
		if r := recover(); r != nil && r != want {
			t.Errorf("makeString([]int) panic = %q, want %q", r, want)
		}
	}()
	vUnsupported := []int{1, 2, 3}
	_ = makeString(vUnsupported)
	t.Fatal("expected panic for unsupported type, but did not panic")
}

func TestMakeStringValues(t *testing.T) {
	vals := []any{"first", 2, 3.1, true}
	sep := ""
	want := "first23.1true"
	got := makeStringValues(sep, vals...)
	if got != want {
		t.Errorf("makeValues(no sep) = %q, want %q", got, want)
	}

	sep = ", "
	want = "first, 2, 3.1, true"
	got = makeStringValues(sep, vals...)
	if got != want {
		t.Errorf("makeValues(with sep) = %q, want %q", got, want)
	}

	vals = []any{1, 1.0, 1.1}
	sep = "-"
	want = "1-1-1.1"
	got = makeStringValues(sep, vals...)
	if got != want {
		t.Errorf("makeValues(numbers with sep) = %q, want %q", got, want)
	}

	vals = []any{" test ", "str", " value "}
	sep = ""
	want = "test str value"
	got = makeStringValues(sep, vals...)
	if got != want {
		t.Errorf("makeValues(strings with spaces no sep) = %q, want %q", got, want)
	}
}

func TestFactoryNoValue(t *testing.T) {
	v := makeNoValue("tag")
	if v.Key != "tag" {
		t.Errorf("factory.noValue() Key = %q, want %q", v.Key, "tag")
	}
	if v.Value != "" {
		t.Errorf("factory.noValue() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("factory.noValue() NoValue = %v, want true", v.NoValue)
	}
}

func TestFactoryValue(t *testing.T) {
	v := makeValue("class", "my-class class2")
	if v.Key != "class" {
		t.Errorf("factory.value() Key = %q, want %q", v.Key, "class")
	}
	if v.Value != "my-class class2" {
		t.Errorf("factory.value() Value = %q, want %q", v.Value, "my-class class2")
	}
	if v.NoValue {
		t.Errorf("factory.value() NoValue = %v, want false", v.NoValue)
	}
}

func TestFactoryValues(t *testing.T) {
	v := makeValues("data-items", "item1", "item2", "item3", "item", 4)
	if v.Key != "data-items" {
		t.Errorf("factory.values() Key = %q, want %q", v.Key, "data-items")
	}
	if v.Key != "data-items" {
		t.Errorf("factory.values() Key = %q, want %q", v.Key, "data-items")
	}
	want := "item1item2item3item4"
	if v.Value != want {
		t.Errorf("factory.values() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("factory.values() NoValue = %v, want false", v.NoValue)
	}
}

func TestFactoryValuesSpace(t *testing.T) {
	v := makeValuesSpace("class", "btn", "btn-primary", "active")
	if v.Key != "class" {
		t.Errorf("factory.valuesSpace() Key = %q, want %q", v.Key, "class")
	}
	want := "btn btn-primary active"
	if v.Value != want {
		t.Errorf("factory.valuesSpace() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("factory.valuesSpace() NoValue = %v, want false", v.NoValue)
	}
}

func TestAccept(t *testing.T) {
	r := Accept("text/", "html")
	if len(r) != 1 {
		t.Errorf("Accept() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "accept" {
		t.Errorf("Accept() Key = %q, want %q", v.Key, "accept")
	}
	want := "text/html"
	if v.Value != want {
		t.Errorf("Accept() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Accept() NoValue = %v, want false", v.NoValue)
	}
	want = `accept="text/html"`
	if r.String() != want {
		t.Errorf("Accept() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Accept("text/", "html")
	if len(r) != 1 {
		t.Errorf("Attrs.Accept() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "accept" {
		t.Errorf("Attrs.Accept() Key = %q, want %q", v.Key, "accept")
	}
	want = "text/html"
	if v.Value != want {
		t.Errorf("Attrs.Accept() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Accept() NoValue = %v, want false", v.NoValue)
	}
	want = `accept="text/html"`
	if r.String() != want {
		t.Errorf("Attrs.Accept() String() = %q, want %q", r.String(), want)
	}
}

func TestAction(t *testing.T) {
	r := Action("/submit", "?id=123")
	if len(r) != 1 {
		t.Errorf("Action() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "action" {
		t.Errorf("Action() Key = %q, want %q", v.Key, "action")
	}
	want := "/submit?id=123"
	if v.Value != want {
		t.Errorf("Action() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Action() NoValue = %v, want false", v.NoValue)
	}
	want = `action="/submit?id=123"`
	if r.String() != want {
		t.Errorf("Action() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Action("/submit", "?id=123")
	if len(r) != 1 {
		t.Errorf("Attrs.Action() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "action" {
		t.Errorf("Attrs.Action() Key = %q, want %q", v.Key, "action")
	}
	want = "/submit?id=123"
	if v.Value != want {
		t.Errorf("Attrs.Action() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Action() NoValue = %v, want false", v.NoValue)
	}
	want = `action="/submit?id=123"`
	if r.String() != want {
		t.Errorf("Attrs.Action() String() = %q, want %q", r.String(), want)
	}
}

func TestAlt(t *testing.T) {
	r := Alt("An example image")
	if len(r) != 1 {
		t.Errorf("Alt() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "alt" {
		t.Errorf("Alt() Key = %q, want %q", v.Key, "alt")
	}
	want := "An example image"
	if v.Value != want {
		t.Errorf("Alt() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Alt() NoValue = %v, want false", v.NoValue)
	}
	want = `alt="An example image"`
	if r.String() != want {
		t.Errorf("Alt() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Alt("An example image")
	if len(r) != 1 {
		t.Errorf("Attrs.Alt() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "alt" {
		t.Errorf("Attrs.Alt() Key = %q, want %q", v.Key, "alt")
	}
	want = "An example image"
	if v.Value != want {
		t.Errorf("Attrs.Alt() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Alt() NoValue = %v, want false", v.NoValue)
	}
	want = `alt="An example image"`
	if r.String() != want {
		t.Errorf("Attrs.Alt() String() = %q, want %q", r.String(), want)
	}
}

func TestAria(t *testing.T) {
	r := Aria("label", "Close", "button")
	if len(r) != 1 {
		t.Errorf("Aria() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "aria-label" {
		t.Errorf("Aria() Key = %q, want %q", v.Key, "aria-label")
	}
	want := "Closebutton"
	if v.Value != want {
		t.Errorf("Aria() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Aria() NoValue = %v, want false", v.NoValue)
	}
	want = `aria-label="Closebutton"`
	if r.String() != want {
		t.Errorf("Aria() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Aria("label", "Close", "button")
	if len(r) != 1 {
		t.Errorf("Attrs.Aria() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "aria-label" {
		t.Errorf("Attrs.Aria() Key = %q, want %q", v.Key, "aria-label")
	}
	want = "Closebutton"
	if v.Value != want {
		t.Errorf("Attrs.Aria() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Aria() NoValue = %v, want false", v.NoValue)
	}
	want = `aria-label="Closebutton"`
	if r.String() != want {
		t.Errorf("Attrs.Aria() String() = %q, want %q", r.String(), want)
	}
}

func TestAriaHidden(t *testing.T) {
	r := AriaHidden(true)
	if len(r) != 1 {
		t.Errorf("AriaHidden() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "aria-hidden" {
		t.Errorf("AriaHidden() Key = %q, want %q", v.Key, "aria-hidden")
	}
	want := "true"
	if v.Value != want {
		t.Errorf("AriaHidden() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("AriaHidden() NoValue = %v, want false", v.NoValue)
	}
	want = `aria-hidden="true"`
	if r.String() != want {
		t.Errorf("AriaHidden() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.AriaHidden(false)
	if len(r) != 1 {
		t.Errorf("Attrs.AriaHidden() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "aria-hidden" {
		t.Errorf("Attrs.AriaHidden() Key = %q, want %q", v.Key, "aria-hidden")
	}
	want = "false"
	if v.Value != want {
		t.Errorf("Attrs.AriaHidden() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.AriaHidden() NoValue = %v, want false", v.NoValue)
	}
	want = `aria-hidden="false"`
	if r.String() != want {
		t.Errorf("Attrs.AriaHidden() String() = %q, want %q", r.String(), want)
	}
}

func TestAsync(t *testing.T) {
	r := Async()
	if len(r) != 1 {
		t.Errorf("Async() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "async" {
		t.Errorf("Async() Key = %q, want %q", v.Key, "async")
	}
	if v.Value != "" {
		t.Errorf("Async() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Async() NoValue = %v, want true", v.NoValue)
	}
	want := `async`
	if r.String() != want {
		t.Errorf("Async() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Async()
	if len(r) != 1 {
		t.Errorf("Attrs.Async() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "async" {
		t.Errorf("Attrs.Async() Key = %q, want %q", v.Key, "async")
	}
	if v.Value != "" {
		t.Errorf("Attrs.Async() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Attrs.Async() NoValue = %v, want true", v.NoValue)
	}
	want = `async`
	if r.String() != want {
		t.Errorf("Attrs.Async() String() = %q, want %q", r.String(), want)
	}
}

func TestAutoComplete(t *testing.T) {
	r := AutoComplete("f1", "f2")
	if len(r) != 1 {
		t.Errorf("AutoComplete() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "autocomplete" {
		t.Errorf("AutoComplete() Key = %q, want %q", v.Key, "autocomplete")
	}
	want := "f1f2"
	if v.Value != want {
		t.Errorf("AutoComplete() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("AutoComplete() NoValue = %v, want false", v.NoValue)
	}
	want = `autocomplete="f1f2"`
	if r.String() != want {
		t.Errorf("AutoComplete() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.AutoComplete("f1", "f2")
	if len(r) != 1 {
		t.Errorf("Attrs.AutoComplete() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "autocomplete" {
		t.Errorf("Attrs.AutoComplete() Key = %q, want %q", v.Key, "autocomplete")
	}
	want = "f1f2"
	if v.Value != want {
		t.Errorf("Attrs.AutoComplete() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.AutoComplete() NoValue = %v, want false", v.NoValue)
	}
	want = `autocomplete="f1f2"`
	if r.String() != want {
		t.Errorf("Attrs.AutoComplete() String() = %q, want %q", r.String(), want)
	}
}

func TestAutoFocus(t *testing.T) {
	r := AutoFocus()
	if len(r) != 1 {
		t.Errorf("AutoFocus() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "autofocus" {
		t.Errorf("AutoFocus() Key = %q, want %q", v.Key, "autofocus")
	}
	if v.Value != "" {
		t.Errorf("AutoFocus() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("AutoFocus() NoValue = %v, want true", v.NoValue)
	}
	want := `autofocus`
	if r.String() != want {
		t.Errorf("AutoFocus() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.AutoFocus()
	if len(r) != 1 {
		t.Errorf("Attrs.AutoFocus() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "autofocus" {
		t.Errorf("Attrs.AutoFocus() Key = %q, want %q", v.Key, "autofocus")
	}
	if v.Value != "" {
		t.Errorf("Attrs.AutoFocus() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Attrs.AutoFocus() NoValue = %v, want true", v.NoValue)
	}
	want = `autofocus`
	if r.String() != want {
		t.Errorf("Attrs.AutoFocus() String() = %q, want %q", r.String(), want)
	}
}

func TestCharset(t *testing.T) {
	r := Charset("UTF-8")
	if len(r) != 1 {
		t.Errorf("Charset() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "charset" {
		t.Errorf("Charset() Key = %q, want %q", v.Key, "charset")
	}
	want := "UTF-8"
	if v.Value != want {
		t.Errorf("Charset() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Charset() NoValue = %v, want false", v.NoValue)
	}
	want = `charset="UTF-8"`
	if r.String() != want {
		t.Errorf("Charset() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Charset("UTF-8")
	if len(r) != 1 {
		t.Errorf("Attrs.Charset() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "charset" {
		t.Errorf("Attrs.Charset() Key = %q, want %q", v.Key, "charset")
	}
	want = "UTF-8"
	if v.Value != want {
		t.Errorf("Attrs.Charset() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Charset() NoValue = %v, want false", v.NoValue)
	}
	want = `charset="UTF-8"`
	if r.String() != want {
		t.Errorf("Attrs.Charset() String() = %q, want %q", r.String(), want)
	}
}

func TestChecked(t *testing.T) {
	r := Checked()
	if len(r) != 1 {
		t.Errorf("Checked() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "checked" {
		t.Errorf("Checked() Key = %q, want %q", v.Key, "checked")
	}
	if v.Value != "" {
		t.Errorf("Checked() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Checked() NoValue = %v, want true", v.NoValue)
	}
	want := `checked`
	if r.String() != want {
		t.Errorf("Checked() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Checked()
	if len(r) != 1 {
		t.Errorf("Attrs.Checked() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "checked" {
		t.Errorf("Attrs.Checked() Key = %q, want %q", v.Key, "checked")
	}
	if v.Value != "" {
		t.Errorf("Attrs.Checked() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Attrs.Checked() NoValue = %v, want true", v.NoValue)
	}
	want = `checked`
	if r.String() != want {
		t.Errorf("Attrs.Checked() String() = %q, want %q", r.String(), want)
	}
}

func TestClass(t *testing.T) {
	r := Class("btn", "btn-primary", "active", "mt-4 mx-auto")
	if len(r) != 1 {
		t.Errorf("Class() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "class" {
		t.Errorf("Class() Key = %q, want %q", v.Key, "class")
	}
	want := "btn btn-primary active mt-4 mx-auto"
	if v.Value != want {
		t.Errorf("Class() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Class() NoValue = %v, want false", v.NoValue)
	}
	want = `class="btn btn-primary active mt-4 mx-auto"`
	if r.String() != want {
		t.Errorf("Class() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Class("btn", "btn-primary", "active", "mt-4 mx-auto")
	if len(r) != 1 {
		t.Errorf("Attrs.Class() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "class" {
		t.Errorf("Attrs.Class() Key = %q, want %q", v.Key, "class")
	}
	want = "btn btn-primary active mt-4 mx-auto"
	if v.Value != want {
		t.Errorf("Attrs.Class() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Class() NoValue = %v, want false", v.NoValue)
	}
	want = `class="btn btn-primary active mt-4 mx-auto"`
	if r.String() != want {
		t.Errorf("Attrs.Class() String() = %q, want %q", r.String(), want)
	}
}

func TestContent(t *testing.T) {
	r := Content("a", "b", 3, true)
	if len(r) != 1 {
		t.Errorf("Content() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "content" {
		t.Errorf("Content() Key = %q, want %q", v.Key, "content")
	}
	want := "ab3true"
	if v.Value != want {
		t.Errorf("Content() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Content() NoValue = %v, want false", v.NoValue)
	}
	want = `content="ab3true"`
	if r.String() != want {
		t.Errorf("Content() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Content("a", "b", 3, true)
	if len(r) != 1 {
		t.Errorf("Attrs.Content() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "content" {
		t.Errorf("Attrs.Content() Key = %q, want %q", v.Key, "content")
	}
	want = "ab3true"
	if v.Value != want {
		t.Errorf("Attrs.Content() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Content() NoValue = %v, want false", v.NoValue)
	}
	want = `content="ab3true"`
	if r.String() != want {
		t.Errorf("Attrs.Content() String() = %q, want %q", r.String(), want)
	}
}

func TestCrossOrigin(t *testing.T) {
	r := CrossOrigin("anonymous")
	if len(r) != 1 {
		t.Errorf("CrossOrigin() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "crossorigin" {
		t.Errorf("CrossOrigin() Key = %q, want %q", v.Key, "crossorigin")
	}
	want := "anonymous"
	if v.Value != want {
		t.Errorf("CrossOrigin() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("CrossOrigin() NoValue = %v, want false", v.NoValue)
	}
	want = `crossorigin="anonymous"`
	if r.String() != want {
		t.Errorf("CrossOrigin() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.CrossOrigin("use-credentials")
	if len(r) != 1 {
		t.Errorf("Attrs.CrossOrigin() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "crossorigin" {
		t.Errorf("Attrs.CrossOrigin() Key = %q, want %q", v.Key, "crossorigin")
	}
	want = "use-credentials"
	if v.Value != want {
		t.Errorf("Attrs.CrossOrigin() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.CrossOrigin() NoValue = %v, want false", v.NoValue)
	}
	want = `crossorigin="use-credentials"`
	if r.String() != want {
		t.Errorf("Attrs.CrossOrigin() String() = %q, want %q", r.String(), want)
	}
}

func TestData(t *testing.T) {
	r := Data("info", "1", "-2")
	if len(r) != 1 {
		t.Errorf("Data() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "data-info" {
		t.Errorf("Data() Key = %q, want %q", v.Key, "data-info")
	}
	want := "1-2"
	if v.Value != want {
		t.Errorf("Data() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Data() NoValue = %v, want false", v.NoValue)
	}
	want = `data-info="1-2"`
	if r.String() != want {
		t.Errorf("Data() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Data("info", "1", "-2")
	if len(r) != 1 {
		t.Errorf("Attrs.Data() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "data-info" {
		t.Errorf("Attrs.Data() Key = %q, want %q", v.Key, "data-info")
	}
	want = "1-2"
	if v.Value != want {
		t.Errorf("Attrs.Data() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Data() NoValue = %v, want false", v.NoValue)
	}
	want = `data-info="1-2"`
	if r.String() != want {
		t.Errorf("Attrs.Data() String() = %q, want %q", r.String(), want)
	}
}

func TestDefer(t *testing.T) {
	r := Defer()
	if len(r) != 1 {
		t.Errorf("Defer() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "defer" {
		t.Errorf("Defer() Key = %q, want %q", v.Key, "defer")
	}
	if v.Value != "" {
		t.Errorf("Defer() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Defer() NoValue = %v, want true", v.NoValue)
	}
	want := `defer`
	if r.String() != want {
		t.Errorf("Defer() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Defer()
	if len(r) != 1 {
		t.Errorf("Attrs.Defer() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "defer" {
		t.Errorf("Attrs.Defer() Key = %q, want %q", v.Key, "defer")
	}
	if v.Value != "" {
		t.Errorf("Attrs.Defer() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Attrs.Defer() NoValue = %v, want true", v.NoValue)
	}
	want = `defer`
	if r.String() != want {
		t.Errorf("Attrs.Defer() String() = %q, want %q", r.String(), want)
	}
}

func TestDisabled(t *testing.T) {
	r := Disabled()
	if len(r) != 1 {
		t.Errorf("Disabled() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "disabled" {
		t.Errorf("Disabled() Key = %q, want %q", v.Key, "disabled")
	}
	if v.Value != "" {
		t.Errorf("Disabled() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Disabled() NoValue = %v, want true", v.NoValue)
	}
	want := `disabled`
	if r.String() != want {
		t.Errorf("Disabled() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Disabled()
	if len(r) != 1 {
		t.Errorf("Attrs.Disabled() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "disabled" {
		t.Errorf("Attrs.Disabled() Key = %q, want %q", v.Key, "disabled")
	}
	if v.Value != "" {
		t.Errorf("Attrs.Disabled() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Attrs.Disabled() NoValue = %v, want true", v.NoValue)
	}
	want = `disabled`
	if r.String() != want {
		t.Errorf("Attrs.Disabled() String() = %q, want %q", r.String(), want)
	}
}

func TestFor(t *testing.T) {
	r := For("inputId", 1)
	if len(r) != 1 {
		t.Errorf("For() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "for" {
		t.Errorf("For() Key = %q, want %q", v.Key, "for")
	}
	want := "inputId1"
	if v.Value != want {
		t.Errorf("For() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("For() NoValue = %v, want false", v.NoValue)
	}
	want = `for="inputId1"`
	if r.String() != want {
		t.Errorf("For() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.For("inputId", 1)
	if len(r) != 1 {
		t.Errorf("Attrs.For() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "for" {
		t.Errorf("Attrs.For() Key = %q, want %q", v.Key, "for")
	}
	want = "inputId1"
	if v.Value != want {
		t.Errorf("Attrs.For() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.For() NoValue = %v, want false", v.NoValue)
	}
	want = `for="inputId1"`
	if r.String() != want {
		t.Errorf("Attrs.For() String() = %q, want %q", r.String(), want)
	}
}

func TestHidden(t *testing.T) {
	r := Hidden()
	if len(r) != 1 {
		t.Errorf("Hidden() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "hidden" {
		t.Errorf("Hidden() Key = %q, want %q", v.Key, "hidden")
	}
	if v.Value != "" {
		t.Errorf("Hidden() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Hidden() NoValue = %v, want true", v.NoValue)
	}
	want := `hidden`
	if r.String() != want {
		t.Errorf("Hidden() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Hidden()
	if len(r) != 1 {
		t.Errorf("Attrs.Hidden() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "hidden" {
		t.Errorf("Attrs.Hidden() Key = %q, want %q", v.Key, "hidden")
	}
	if v.Value != "" {
		t.Errorf("Attrs.Hidden() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Attrs.Hidden() NoValue = %v, want true", v.NoValue)
	}
	want = `hidden`
	if r.String() != want {
		t.Errorf("Attrs.Hidden() String() = %q, want %q", r.String(), want)
	}
}

func TestHeight(t *testing.T) {
	r := Height(100, "px")
	if len(r) != 1 {
		t.Errorf("Height() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "height" {
		t.Errorf("Height() Key = %q, want %q", v.Key, "height")
	}
	want := "100px"
	if v.Value != want {
		t.Errorf("Height() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Height() NoValue = %v, want false", v.NoValue)
	}
	want = `height="100px"`
	if r.String() != want {
		t.Errorf("Height() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Height(100, "px")
	if len(r) != 1 {
		t.Errorf("Attrs.Height() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "height" {
		t.Errorf("Attrs.Height() Key = %q, want %q", v.Key, "height")
	}
	want = "100px"
	if v.Value != want {
		t.Errorf("Attrs.Height() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Height() NoValue = %v, want false", v.NoValue)
	}
	want = `height="100px"`
	if r.String() != want {
		t.Errorf("Attrs.Height() String() = %q, want %q", r.String(), want)
	}
}

func TestHref(t *testing.T) {
	r := Href("https://example.com", "/path")
	if len(r) != 1 {
		t.Errorf("Href() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "href" {
		t.Errorf("Href() Key = %q, want %q", v.Key, "href")
	}
	want := "https://example.com/path"
	if v.Value != want {
		t.Errorf("Href() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Href() NoValue = %v, want false", v.NoValue)
	}
	want = `href="https://example.com/path"`
	if r.String() != want {
		t.Errorf("Href() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Href("https://example.com", "/path")
	if len(r) != 1 {
		t.Errorf("Attrs.Href() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "href" {
		t.Errorf("Attrs.Href() Key = %q, want %q", v.Key, "href")
	}
	want = "https://example.com/path"
	if v.Value != want {
		t.Errorf("Attrs.Href() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Href() NoValue = %v, want false", v.NoValue)
	}
	want = `href="https://example.com/path"`
	if r.String() != want {
		t.Errorf("Attrs.Href() String() = %q, want %q", r.String(), want)
	}
}

func TestID(t *testing.T) {
	r := ID("elementId", 42)
	if len(r) != 1 {
		t.Errorf("ID() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "id" {
		t.Errorf("ID() Key = %q, want %q", v.Key, "id")
	}
	want := "elementId42"
	if v.Value != want {
		t.Errorf("ID() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("ID() NoValue = %v, want false", v.NoValue)
	}
	want = `id="elementId42"`
	if r.String() != want {
		t.Errorf("ID() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.ID("elementId", 42)
	if len(r) != 1 {
		t.Errorf("Attrs.ID() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "id" {
		t.Errorf("Attrs.ID() Key = %q, want %q", v.Key, "id")
	}
	want = "elementId42"
	if v.Value != want {
		t.Errorf("Attrs.ID() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.ID() NoValue = %v, want false", v.NoValue)
	}
	want = `id="elementId42"`
	if r.String() != want {
		t.Errorf("Attrs.ID() String() = %q, want %q", r.String(), want)
	}
}

func TestIntegrity(t *testing.T) {
	r := Integrity("sha256-", "abc123")
	if len(r) != 1 {
		t.Errorf("Integrity() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "integrity" {
		t.Errorf("Integrity() Key = %q, want %q", v.Key, "integrity")
	}
	want := "sha256-abc123"
	if v.Value != want {
		t.Errorf("Integrity() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Integrity() NoValue = %v, want false", v.NoValue)
	}
	want = `integrity="sha256-abc123"`
	if r.String() != want {
		t.Errorf("Integrity() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Integrity("sha256-", "abc123")
	if len(r) != 1 {
		t.Errorf("Attrs.Integrity() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "integrity" {
		t.Errorf("Attrs.Integrity() Key = %q, want %q", v.Key, "integrity")
	}
	want = "sha256-abc123"
	if v.Value != want {
		t.Errorf("Attrs.Integrity() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Integrity() NoValue = %v, want false", v.NoValue)
	}
	want = `integrity="sha256-abc123"`
	if r.String() != want {
		t.Errorf("Attrs.Integrity() String() = %q, want %q", r.String(), want)
	}
}

func TestLang(t *testing.T) {
	r := Lang("en-US")
	if len(r) != 1 {
		t.Errorf("Lang() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "lang" {
		t.Errorf("Lang() Key = %q, want %q", v.Key, "lang")
	}
	want := "en-US"
	if v.Value != want {
		t.Errorf("Lang() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Lang() NoValue = %v, want false", v.NoValue)
	}
	want = `lang="en-US"`
	if r.String() != want {
		t.Errorf("Lang() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Lang("en-US")
	if len(r) != 1 {
		t.Errorf("Attrs.Lang() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "lang" {
		t.Errorf("Attrs.Lang() Key = %q, want %q", v.Key, "lang")
	}
	want = "en-US"
	if v.Value != want {
		t.Errorf("Attrs.Lang() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Lang() NoValue = %v, want false", v.NoValue)
	}
	want = `lang="en-US"`
	if r.String() != want {
		t.Errorf("Attrs.Lang() String() = %q, want %q", r.String(), want)
	}
}

func TestLoading(t *testing.T) {
	r := Loading("la", "zy")
	if len(r) != 1 {
		t.Errorf("Loading() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "loading" {
		t.Errorf("Loading() Key = %q, want %q", v.Key, "loading")
	}
	want := "lazy"
	if v.Value != want {
		t.Errorf("Loading() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Loading() NoValue = %v, want false", v.NoValue)
	}
	want = `loading="lazy"`
	if r.String() != want {
		t.Errorf("Loading() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Loading("la", "zy")
	if len(r) != 1 {
		t.Errorf("Attrs.Loading() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "loading" {
		t.Errorf("Attrs.Loading() Key = %q, want %q", v.Key, "loading")
	}
	want = "lazy"
	if v.Value != want {
		t.Errorf("Attrs.Loading() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Loading() NoValue = %v, want false", v.NoValue)
	}
	want = `loading="lazy"`
	if r.String() != want {
		t.Errorf("Attrs.Loading() String() = %q, want %q", r.String(), want)
	}
}

func TestMax(t *testing.T) {
	r := Max(100, 1)
	if len(r) != 1 {
		t.Errorf("Max() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "max" {
		t.Errorf("Max() Key = %q, want %q", v.Key, "max")
	}
	want := "1001"
	if v.Value != want {
		t.Errorf("Max() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Max() NoValue = %v, want false", v.NoValue)
	}
	want = `max="1001"`
	if r.String() != want {
		t.Errorf("Max() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Max(100, 1)
	if len(r) != 1 {
		t.Errorf("Attrs.Max() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "max" {
		t.Errorf("Attrs.Max() Key = %q, want %q", v.Key, "max")
	}
	want = "1001"
	if v.Value != want {
		t.Errorf("Attrs.Max() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Max() NoValue = %v, want false", v.NoValue)
	}
	want = `max="1001"`
	if r.String() != want {
		t.Errorf("Attrs.Max() String() = %q, want %q", r.String(), want)
	}
}

func TestMaxLength(t *testing.T) {
	r := MaxLength(1, 0)
	if len(r) != 1 {
		t.Errorf("MaxLength() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "maxlength" {
		t.Errorf("MaxLength() Key = %q, want %q", v.Key, "maxlength")
	}
	want := "10"
	if v.Value != want {
		t.Errorf("MaxLength() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("MaxLength() NoValue = %v, want false", v.NoValue)
	}
	want = `maxlength="10"`
	if r.String() != want {
		t.Errorf("MaxLength() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.MaxLength(1, 0)
	if len(r) != 1 {
		t.Errorf("Attrs.MaxLength() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "maxlength" {
		t.Errorf("Attrs.MaxLength() Key = %q, want %q", v.Key, "maxlength")
	}
	want = "10"
	if v.Value != want {
		t.Errorf("Attrs.MaxLength() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.MaxLength() NoValue = %v, want false", v.NoValue)
	}
	want = `maxlength="10"`
	if r.String() != want {
		t.Errorf("Attrs.MaxLength() String() = %q, want %q", r.String(), want)
	}
}

func TestMin(t *testing.T) {
	r := Min(50, 5)
	if len(r) != 1 {
		t.Errorf("Min() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "min" {
		t.Errorf("Min() Key = %q, want %q", v.Key, "min")
	}
	want := "505"
	if v.Value != want {
		t.Errorf("Min() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Min() NoValue = %v, want false", v.NoValue)
	}
	want = `min="505"`
	if r.String() != want {
		t.Errorf("Min() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Min(50, 5)
	if len(r) != 1 {
		t.Errorf("Attrs.Min() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "min" {
		t.Errorf("Attrs.Min() Key = %q, want %q", v.Key, "min")
	}
	want = "505"
	if v.Value != want {
		t.Errorf("Attrs.Min() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Min() NoValue = %v, want false", v.NoValue)
	}
	want = `min="505"`
	if r.String() != want {
		t.Errorf("Attrs.Min() String() = %q, want %q", r.String(), want)
	}
}

func TestMinLength(t *testing.T) {
	r := MinLength(2, 3)
	if len(r) != 1 {
		t.Errorf("MinLength() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "minlength" {
		t.Errorf("MinLength() Key = %q, want %q", v.Key, "minlength")
	}
	want := "23"
	if v.Value != want {
		t.Errorf("MinLength() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("MinLength() NoValue = %v, want false", v.NoValue)
	}
	want = `minlength="23"`
	if r.String() != want {
		t.Errorf("MinLength() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.MinLength(2, 3)
	if len(r) != 1 {
		t.Errorf("Attrs.MinLength() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "minlength" {
		t.Errorf("Attrs.MinLength() Key = %q, want %q", v.Key, "minlength")
	}
	want = "23"
	if v.Value != want {
		t.Errorf("Attrs.MinLength() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.MinLength() NoValue = %v, want false", v.NoValue)
	}
	want = `minlength="23"`
	if r.String() != want {
		t.Errorf("Attrs.MinLength() String() = %q, want %q", r.String(), want)
	}
}

func TestMethod(t *testing.T) {
	r := Method("po", "st")
	if len(r) != 1 {
		t.Errorf("Method() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "method" {
		t.Errorf("Method() Key = %q, want %q", v.Key, "method")
	}
	want := "post"
	if v.Value != want {
		t.Errorf("Method() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Method() NoValue = %v, want false", v.NoValue)
	}
	want = `method="post"`
	if r.String() != want {
		t.Errorf("Method() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Method("po", "st")
	if len(r) != 1 {
		t.Errorf("Attrs.Method() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "method" {
		t.Errorf("Attrs.Method() Key = %q, want %q", v.Key, "method")
	}
	want = "post"
	if v.Value != want {
		t.Errorf("Attrs.Method() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Method() NoValue = %v, want false", v.NoValue)
	}
	want = `method="post"`
	if r.String() != want {
		t.Errorf("Attrs.Method() String() = %q, want %q", r.String(), want)
	}
}

func TestMultiple(t *testing.T) {
	r := Multiple()
	if len(r) != 1 {
		t.Errorf("Multiple() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "multiple" {
		t.Errorf("Multiple() Key = %q, want %q", v.Key, "multiple")
	}
	if v.Value != "" {
		t.Errorf("Multiple() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Multiple() NoValue = %v, want true", v.NoValue)
	}
	want := `multiple`
	if r.String() != want {
		t.Errorf("Multiple() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Multiple()
	if len(r) != 1 {
		t.Errorf("Attrs.Multiple() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "multiple" {
		t.Errorf("Attrs.Multiple() Key = %q, want %q", v.Key, "multiple")
	}
	if v.Value != "" {
		t.Errorf("Attrs.Multiple() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Attrs.Multiple() NoValue = %v, want true", v.NoValue)
	}
	want = `multiple`
	if r.String() != want {
		t.Errorf("Attrs.Multiple() String() = %q, want %q", r.String(), want)
	}
}

func TestName(t *testing.T) {
	r := Name("user", "name")
	if len(r) != 1 {
		t.Errorf("Name() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "name" {
		t.Errorf("Name() Key = %q, want %q", v.Key, "name")
	}
	want := "username"
	if v.Value != want {
		t.Errorf("Name() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Name() NoValue = %v, want false", v.NoValue)
	}
	want = `name="username"`
	if r.String() != want {
		t.Errorf("Name() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Name("user", "name")
	if len(r) != 1 {
		t.Errorf("Attrs.Name() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "name" {
		t.Errorf("Attrs.Name() Key = %q, want %q", v.Key, "name")
	}
	want = "username"
	if v.Value != want {
		t.Errorf("Attrs.Name() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Name() NoValue = %v, want false", v.NoValue)
	}
	want = `name="username"`
	if r.String() != want {
		t.Errorf("Attrs.Name() String() = %q, want %q", r.String(), want)
	}
}

func TestNoValidate(t *testing.T) {
	r := NoValidate()
	if len(r) != 1 {
		t.Errorf("NoValidate() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "novalidate" {
		t.Errorf("NoValidate() Key = %q, want %q", v.Key, "novalidate")
	}
	if v.Value != "" {
		t.Errorf("NoValidate() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("NoValidate() NoValue = %v, want true", v.NoValue)
	}
	want := `novalidate`
	if r.String() != want {
		t.Errorf("NoValidate() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.NoValidate()
	if len(r) != 1 {
		t.Errorf("Attrs.NoValidate() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "novalidate" {
		t.Errorf("Attrs.NoValidate() Key = %q, want %q", v.Key, "novalidate")
	}
	if v.Value != "" {
		t.Errorf("Attrs.NoValidate() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Attrs.NoValidate() NoValue = %v, want true", v.NoValue)
	}
	want = `novalidate`
	if r.String() != want {
		t.Errorf("Attrs.NoValidate() String() = %q, want %q", r.String(), want)
	}
}

func TestOnChange(t *testing.T) {
	r := OnChange("handleChange()", ";")
	if len(r) != 1 {
		t.Errorf("OnChange() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "onchange" {
		t.Errorf("OnChange() Key = %q, want %q", v.Key, "onchange")
	}
	want := "handleChange();"
	if v.Value != want {
		t.Errorf("OnChange() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("OnChange() NoValue = %v, want false", v.NoValue)
	}
	want = `onchange="handleChange();"`
	if r.String() != want {
		t.Errorf("OnChange() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.OnChange("handleChange()", ";")
	if len(r) != 1 {
		t.Errorf("Attrs.OnChange() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "onchange" {
		t.Errorf("Attrs.OnChange() Key = %q, want %q", v.Key, "onchange")
	}
	want = "handleChange();"
	if v.Value != want {
		t.Errorf("Attrs.OnChange() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.OnChange() NoValue = %v, want false", v.NoValue)
	}
	want = `onchange="handleChange();"`
	if r.String() != want {
		t.Errorf("Attrs.OnChange() String() = %q, want %q", r.String(), want)
	}
}

func TestOnClick(t *testing.T) {
	r := OnClick("handleClick()", ";")
	if len(r) != 1 {
		t.Errorf("OnClick() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "onclick" {
		t.Errorf("OnClick() Key = %q, want %q", v.Key, "onclick")
	}
	want := "handleClick();"
	if v.Value != want {
		t.Errorf("OnClick() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("OnClick() NoValue = %v, want false", v.NoValue)
	}
	want = `onclick="handleClick();"`
	if r.String() != want {
		t.Errorf("OnClick() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.OnClick("handleClick()", ";")
	if len(r) != 1 {
		t.Errorf("Attrs.OnClick() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "onclick" {
		t.Errorf("Attrs.OnClick() Key = %q, want %q", v.Key, "onclick")
	}
	want = "handleClick();"
	if v.Value != want {
		t.Errorf("Attrs.OnClick() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.OnClick() NoValue = %v, want false", v.NoValue)
	}
	want = `onclick="handleClick();"`
	if r.String() != want {
		t.Errorf("Attrs.OnClick() String() = %q, want %q", r.String(), want)
	}
}

func TestOnSubmit(t *testing.T) {
	r := OnSubmit("handleSubmit()", ";")
	if len(r) != 1 {
		t.Errorf("OnSubmit() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "onsubmit" {
		t.Errorf("OnSubmit() Key = %q, want %q", v.Key, "onsubmit")
	}
	want := "handleSubmit();"
	if v.Value != want {
		t.Errorf("OnSubmit() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("OnSubmit() NoValue = %v, want false", v.NoValue)
	}
	want = `onsubmit="handleSubmit();"`
	if r.String() != want {
		t.Errorf("OnSubmit() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.OnSubmit("handleSubmit()", ";")
	if len(r) != 1 {
		t.Errorf("Attrs.OnSubmit() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "onsubmit" {
		t.Errorf("Attrs.OnSubmit() Key = %q, want %q", v.Key, "onsubmit")
	}
	want = "handleSubmit();"
	if v.Value != want {
		t.Errorf("Attrs.OnSubmit() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.OnSubmit() NoValue = %v, want false", v.NoValue)
	}
	want = `onsubmit="handleSubmit();"`
	if r.String() != want {
		t.Errorf("Attrs.OnSubmit() String() = %q, want %q", r.String(), want)
	}
}

func TestPattern(t *testing.T) {
	r := Pattern("[A-Z", "a-z]+")
	if len(r) != 1 {
		t.Errorf("Pattern() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "pattern" {
		t.Errorf("Pattern() Key = %q, want %q", v.Key, "pattern")
	}
	want := "[A-Za-z]+"
	if v.Value != want {
		t.Errorf("Pattern() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Pattern() NoValue = %v, want false", v.NoValue)
	}
	want = `pattern="[A-Za-z]+"`
	if r.String() != want {
		t.Errorf("Pattern() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Pattern("[A-Z", "a-z]+")
	if len(r) != 1 {
		t.Errorf("Attrs.Pattern() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "pattern" {
		t.Errorf("Attrs.Pattern() Key = %q, want %q", v.Key, "pattern")
	}
	want = "[A-Za-z]+"
	if v.Value != want {
		t.Errorf("Attrs.Pattern() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Pattern() NoValue = %v, want false", v.NoValue)
	}
	want = `pattern="[A-Za-z]+"`
	if r.String() != want {
		t.Errorf("Attrs.Pattern() String() = %q, want %q", r.String(), want)
	}
}

func TestPlaceholder(t *testing.T) {
	r := Placeholder("Enter", " your name")
	if len(r) != 1 {
		t.Errorf("Placeholder() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "placeholder" {
		t.Errorf("Placeholder() Key = %q, want %q", v.Key, "placeholder")
	}
	want := "Enter your name"
	if v.Value != want {
		t.Errorf("Placeholder() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Placeholder() NoValue = %v, want false", v.NoValue)
	}
	want = `placeholder="Enter your name"`
	if r.String() != want {
		t.Errorf("Placeholder() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Placeholder("Enter", " your name")
	if len(r) != 1 {
		t.Errorf("Attrs.Placeholder() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "placeholder" {
		t.Errorf("Attrs.Placeholder() Key = %q, want %q", v.Key, "placeholder")
	}
	want = "Enter your name"
	if v.Value != want {
		t.Errorf("Attrs.Placeholder() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Placeholder() NoValue = %v, want false", v.NoValue)
	}
	want = `placeholder="Enter your name"`
	if r.String() != want {
		t.Errorf("Attrs.Placeholder() String() = %q, want %q", r.String(), want)
	}
}

func TestPreload(t *testing.T) {
	r := Preload("au", "to")
	if len(r) != 1 {
		t.Errorf("Preload() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "preload" {
		t.Errorf("Preload() Key = %q, want %q", v.Key, "preload")
	}
	want := "auto"
	if v.Value != want {
		t.Errorf("Preload() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Preload() NoValue = %v, want false", v.NoValue)
	}
	want = `preload="auto"`
	if r.String() != want {
		t.Errorf("Preload() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Preload("au", "to")
	if len(r) != 1 {
		t.Errorf("Attrs.Preload() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "preload" {
		t.Errorf("Attrs.Preload() Key = %q, want %q", v.Key, "preload")
	}
	want = "auto"
	if v.Value != want {
		t.Errorf("Attrs.Preload() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Preload() NoValue = %v, want false", v.NoValue)
	}
	want = `preload="auto"`
	if r.String() != want {
		t.Errorf("Attrs.Preload() String() = %q, want %q", r.String(), want)
	}
}

func TestReadOnly(t *testing.T) {
	r := ReadOnly()
	if len(r) != 1 {
		t.Errorf("ReadOnly() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "readonly" {
		t.Errorf("ReadOnly() Key = %q, want %q", v.Key, "readonly")
	}
	if v.Value != "" {
		t.Errorf("ReadOnly() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("ReadOnly() NoValue = %v, want true", v.NoValue)
	}
	want := `readonly`
	if r.String() != want {
		t.Errorf("ReadOnly() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.ReadOnly()
	if len(r) != 1 {
		t.Errorf("Attrs.ReadOnly() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "readonly" {
		t.Errorf("Attrs.ReadOnly() Key = %q, want %q", v.Key, "readonly")
	}
	if v.Value != "" {
		t.Errorf("Attrs.ReadOnly() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Attrs.ReadOnly() NoValue = %v, want true", v.NoValue)
	}
	want = `readonly`
	if r.String() != want {
		t.Errorf("Attrs.ReadOnly() String() = %q, want %q", r.String(), want)
	}
}

func TestReferrerPolicy(t *testing.T) {
	r := ReferrerPolicy("no", "referrer")
	if len(r) != 1 {
		t.Errorf("ReferrerPolicy() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "referrerpolicy" {
		t.Errorf("ReferrerPolicy() Key = %q, want %q", v.Key, "referrerpolicy")
	}
	want := "noreferrer"
	if v.Value != want {
		t.Errorf("ReferrerPolicy() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("ReferrerPolicy() NoValue = %v, want false", v.NoValue)
	}
	want = `referrerpolicy="noreferrer"`
	if r.String() != want {
		t.Errorf("ReferrerPolicy() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.ReferrerPolicy("no", "referrer")
	if len(r) != 1 {
		t.Errorf("Attrs.ReferrerPolicy() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "referrerpolicy" {
		t.Errorf("Attrs.ReferrerPolicy() Key = %q, want %q", v.Key, "referrerpolicy")
	}
	want = "noreferrer"
	if v.Value != want {
		t.Errorf("Attrs.ReferrerPolicy() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.ReferrerPolicy() NoValue = %v, want false", v.NoValue)
	}
	want = `referrerpolicy="noreferrer"`
	if r.String() != want {
		t.Errorf("Attrs.ReferrerPolicy() String() = %q, want %q", r.String(), want)
	}
}

func TestRel(t *testing.T) {
	r := Rel("no", "opener")
	if len(r) != 1 {
		t.Errorf("Rel() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "rel" {
		t.Errorf("Rel() Key = %q, want %q", v.Key, "rel")
	}
	want := "noopener"
	if v.Value != want {
		t.Errorf("Rel() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Rel() NoValue = %v, want false", v.NoValue)
	}
	want = `rel="noopener"`
	if r.String() != want {
		t.Errorf("Rel() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Rel("no", "opener")
	if len(r) != 1 {
		t.Errorf("Attrs.Rel() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "rel" {
		t.Errorf("Attrs.Rel() Key = %q, want %q", v.Key, "rel")
	}
	want = "noopener"
	if v.Value != want {
		t.Errorf("Attrs.Rel() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Rel() NoValue = %v, want false", v.NoValue)
	}
	want = `rel="noopener"`
	if r.String() != want {
		t.Errorf("Attrs.Rel() String() = %q, want %q", r.String(), want)
	}
}

func TestRequired(t *testing.T) {
	r := Required()
	if len(r) != 1 {
		t.Errorf("Required() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "required" {
		t.Errorf("Required() Key = %q, want %q", v.Key, "required")
	}
	if v.Value != "" {
		t.Errorf("Required() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Required() NoValue = %v, want true", v.NoValue)
	}
	want := `required`
	if r.String() != want {
		t.Errorf("Required() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Required()
	if len(r) != 1 {
		t.Errorf("Attrs.Required() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "required" {
		t.Errorf("Attrs.Required() Key = %q, want %q", v.Key, "required")
	}
	if v.Value != "" {
		t.Errorf("Attrs.Required() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Attrs.Required() NoValue = %v, want true", v.NoValue)
	}
	want = `required`
	if r.String() != want {
		t.Errorf("Attrs.Required() String() = %q, want %q", r.String(), want)
	}
}

func TestRole(t *testing.T) {
	r := Role("ad", "min")
	if len(r) != 1 {
		t.Errorf("Role() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "role" {
		t.Errorf("Role() Key = %q, want %q", v.Key, "role")
	}
	want := "admin"
	if v.Value != want {
		t.Errorf("Role() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Role() NoValue = %v, want false", v.NoValue)
	}
	want = `role="admin"`
	if r.String() != want {
		t.Errorf("Role() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Role("ad", "min")
	if len(r) != 1 {
		t.Errorf("Attrs.Role() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "role" {
		t.Errorf("Attrs.Role() Key = %q, want %q", v.Key, "role")
	}
	want = "admin"
	if v.Value != want {
		t.Errorf("Attrs.Role() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Role() NoValue = %v, want false", v.NoValue)
	}
	want = `role="admin"`
	if r.String() != want {
		t.Errorf("Attrs.Role() String() = %q, want %q", r.String(), want)
	}
}

func TestRows(t *testing.T) {
	r := Rows(10, 1)
	if len(r) != 1 {
		t.Errorf("Rows() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "rows" {
		t.Errorf("Rows() Key = %q, want %q", v.Key, "rows")
	}
	want := "101"
	if v.Value != want {
		t.Errorf("Rows() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Rows() NoValue = %v, want false", v.NoValue)
	}
	want = `rows="101"`
	if r.String() != want {
		t.Errorf("Rows() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Rows(10, 1)
	if len(r) != 1 {
		t.Errorf("Attrs.Rows() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "rows" {
		t.Errorf("Attrs.Rows() Key = %q, want %q", v.Key, "rows")
	}
	want = "101"
	if v.Value != want {
		t.Errorf("Attrs.Rows() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Rows() NoValue = %v, want false", v.NoValue)
	}
	want = `rows="101"`
	if r.String() != want {
		t.Errorf("Attrs.Rows() String() = %q, want %q", r.String(), want)
	}
}

func TestSelected(t *testing.T) {
	r := Selected()
	if len(r) != 1 {
		t.Errorf("Selected() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "selected" {
		t.Errorf("Selected() Key = %q, want %q", v.Key, "selected")
	}
	if v.Value != "" {
		t.Errorf("Selected() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Selected() NoValue = %v, want true", v.NoValue)
	}
	want := `selected`
	if r.String() != want {
		t.Errorf("Selected() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Selected()
	if len(r) != 1 {
		t.Errorf("Attrs.Selected() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "selected" {
		t.Errorf("Attrs.Selected() Key = %q, want %q", v.Key, "selected")
	}
	if v.Value != "" {
		t.Errorf("Attrs.Selected() Value = %q, want empty string", v.Value)
	}
	if !v.NoValue {
		t.Errorf("Attrs.Selected() NoValue = %v, want true", v.NoValue)
	}
	want = `selected`
	if r.String() != want {
		t.Errorf("Attrs.Selected() String() = %q, want %q", r.String(), want)
	}
}

func TestSizes(t *testing.T) {
	r := Sizes(10, ",", 20, ",", 30)
	if len(r) != 1 {
		t.Errorf("Sizes() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "sizes" {
		t.Errorf("Sizes() Key = %q, want %q", v.Key, "sizes")
	}
	want := "10,20,30"
	if v.Value != want {
		t.Errorf("Sizes() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Sizes() NoValue = %v, want false", v.NoValue)
	}
	want = `sizes="10,20,30"`
	if r.String() != want {
		t.Errorf("Sizes() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Sizes(10, ",", 20, ",", 30)
	if len(r) != 1 {
		t.Errorf("Attrs.Sizes() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "sizes" {
		t.Errorf("Attrs.Sizes() Key = %q, want %q", v.Key, "sizes")
	}
	want = "10,20,30"
	if v.Value != want {
		t.Errorf("Attrs.Sizes() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Sizes() NoValue = %v, want false", v.NoValue)
	}
	want = `sizes="10,20,30"`
	if r.String() != want {
		t.Errorf("Attrs.Sizes() String() = %q, want %q", r.String(), want)
	}
}

func TestSpellcheck(t *testing.T) {
	r := Spellcheck(true)
	if len(r) != 1 {
		t.Errorf("Spellcheck() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "spellcheck" {
		t.Errorf("Spellcheck() Key = %q, want %q", v.Key, "spellcheck")
	}
	want := "true"
	if v.Value != want {
		t.Errorf("Spellcheck() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Spellcheck() NoValue = %v, want false", v.NoValue)
	}
	want = `spellcheck="true"`
	if r.String() != want {
		t.Errorf("Spellcheck() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Spellcheck(true)
	if len(r) != 1 {
		t.Errorf("Attrs.Spellcheck() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "spellcheck" {
		t.Errorf("Attrs.Spellcheck() Key = %q, want %q", v.Key, "spellcheck")
	}
	want = "true"
	if v.Value != want {
		t.Errorf("Attrs.Spellcheck() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Spellcheck() NoValue = %v, want false", v.NoValue)
	}
	want = `spellcheck="true"`
	if r.String() != want {
		t.Errorf("Attrs.Spellcheck() String() = %q, want %q", r.String(), want)
	}
}

func TestSrc(t *testing.T) {
	r := Src("https://", "example.com/", "image.png")
	if len(r) != 1 {
		t.Errorf("Src() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "src" {
		t.Errorf("Src() Key = %q, want %q", v.Key, "src")
	}
	want := "https://example.com/image.png"
	if v.Value != want {
		t.Errorf("Src() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Src() NoValue = %v, want false", v.NoValue)
	}
	want = `src="https://example.com/image.png"`
	if r.String() != want {
		t.Errorf("Src() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Src("https://", "example.com/", "image.png")
	if len(r) != 1 {
		t.Errorf("Attrs.Src() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "src" {
		t.Errorf("Attrs.Src() Key = %q, want %q", v.Key, "src")
	}
	want = "https://example.com/image.png"
	if v.Value != want {
		t.Errorf("Attrs.Src() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Src() NoValue = %v, want false", v.NoValue)
	}
	want = `src="https://example.com/image.png"`
	if r.String() != want {
		t.Errorf("Attrs.Src() String() = %q, want %q", r.String(), want)
	}
}

func TestStep(t *testing.T) {
	r := Step("0", ".", "01")
	if len(r) != 1 {
		t.Errorf("Step() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "step" {
		t.Errorf("Step() Key = %q, want %q", v.Key, "step")
	}
	want := "0.01"
	if v.Value != want {
		t.Errorf("Step() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Step() NoValue = %v, want false", v.NoValue)
	}
	want = `step="0.01"`
	if r.String() != want {
		t.Errorf("Step() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Step("0", ".", "01")
	if len(r) != 1 {
		t.Errorf("Attrs.Step() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "step" {
		t.Errorf("Attrs.Step() Key = %q, want %q", v.Key, "step")
	}
	want = "0.01"
	if v.Value != want {
		t.Errorf("Attrs.Step() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Step() NoValue = %v, want false", v.NoValue)
	}
	want = `step="0.01"`
	if r.String() != want {
		t.Errorf("Attrs.Step() String() = %q, want %q", r.String(), want)
	}
}

func TestStyle(t *testing.T) {
	r := Style("color:", "red;", "font-size:", "16px;")
	if len(r) != 1 {
		t.Errorf("Style() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "style" {
		t.Errorf("Style() Key = %q, want %q", v.Key, "style")
	}
	want := "color:red;font-size:16px;"
	if v.Value != want {
		t.Errorf("Style() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Style() NoValue = %v, want false", v.NoValue)
	}
	want = `style="color:red;font-size:16px;"`
	if r.String() != want {
		t.Errorf("Style() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Style("color:", "red;", "font-size:", "16px;")
	if len(r) != 1 {
		t.Errorf("Attrs.Style() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "style" {
		t.Errorf("Attrs.Style() Key = %q, want %q", v.Key, "style")
	}
	want = "color:red;font-size:16px;"
	if v.Value != want {
		t.Errorf("Attrs.Style() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Style() NoValue = %v, want false", v.NoValue)
	}
	want = `style="color:red;font-size:16px;"`
	if r.String() != want {
		t.Errorf("Attrs.Style() String() = %q, want %q", r.String(), want)
	}
}

func TestTabIndex(t *testing.T) {
	r := TabIndex(5, 1)
	if len(r) != 1 {
		t.Errorf("TabIndex() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "tabindex" {
		t.Errorf("TabIndex() Key = %q, want %q", v.Key, "tabindex")
	}
	want := "51"
	if v.Value != want {
		t.Errorf("TabIndex() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("TabIndex() NoValue = %v, want false", v.NoValue)
	}
	want = `tabindex="51"`
	if r.String() != want {
		t.Errorf("TabIndex() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.TabIndex(5, 1)
	if len(r) != 1 {
		t.Errorf("Attrs.TabIndex() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "tabindex" {
		t.Errorf("Attrs.TabIndex() Key = %q, want %q", v.Key, "tabindex")
	}
	want = "51"
	if v.Value != want {
		t.Errorf("Attrs.TabIndex() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.TabIndex() NoValue = %v, want false", v.NoValue)
	}
	want = `tabindex="51"`
	if r.String() != want {
		t.Errorf("Attrs.TabIndex() String() = %q, want %q", r.String(), want)
	}
}

func TestTarget(t *testing.T) {
	r := Target("_", "blank")
	if len(r) != 1 {
		t.Errorf("Target() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "target" {
		t.Errorf("Target() Key = %q, want %q", v.Key, "target")
	}
	want := "_blank"
	if v.Value != want {
		t.Errorf("Target() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Target() NoValue = %v, want false", v.NoValue)
	}
	want = `target="_blank"`
	if r.String() != want {
		t.Errorf("Target() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Target("_", "blank")
	if len(r) != 1 {
		t.Errorf("Attrs.Target() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "target" {
		t.Errorf("Attrs.Target() Key = %q, want %q", v.Key, "target")
	}
	want = "_blank"
	if v.Value != want {
		t.Errorf("Attrs.Target() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Target() NoValue = %v, want false", v.NoValue)
	}
	want = `target="_blank"`
	if r.String() != want {
		t.Errorf("Attrs.Target() String() = %q, want %q", r.String(), want)
	}
}

func TestTitle(t *testing.T) {
	r := Title("Hello", " World")
	if len(r) != 1 {
		t.Errorf("Title() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "title" {
		t.Errorf("Title() Key = %q, want %q", v.Key, "title")
	}
	want := "Hello World"
	if v.Value != want {
		t.Errorf("Title() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Title() NoValue = %v, want false", v.NoValue)
	}
	want = `title="Hello World"`
	if r.String() != want {
		t.Errorf("Title() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Title("Hello", " World")
	if len(r) != 1 {
		t.Errorf("Attrs.Title() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "title" {
		t.Errorf("Attrs.Title() Key = %q, want %q", v.Key, "title")
	}
	want = "Hello World"
	if v.Value != want {
		t.Errorf("Attrs.Title() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Title() NoValue = %v, want false", v.NoValue)
	}
	want = `title="Hello World"`
	if r.String() != want {
		t.Errorf("Attrs.Title() String() = %q, want %q", r.String(), want)
	}
}

func TestType(t *testing.T) {
	r := Type("text", "/", "html")
	if len(r) != 1 {
		t.Errorf("Type() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "type" {
		t.Errorf("Type() Key = %q, want %q", v.Key, "type")
	}
	want := "text/html"
	if v.Value != want {
		t.Errorf("Type() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Type() NoValue = %v, want false", v.NoValue)
	}
	want = `type="text/html"`
	if r.String() != want {
		t.Errorf("Type() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Type("text", "/", "html")
	if len(r) != 1 {
		t.Errorf("Attrs.Type() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "type" {
		t.Errorf("Attrs.Type() Key = %q, want %q", v.Key, "type")
	}
	want = "text/html"
	if v.Value != want {
		t.Errorf("Attrs.Type() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Type() NoValue = %v, want false", v.NoValue)
	}
	want = `type="text/html"`
	if r.String() != want {
		t.Errorf("Attrs.Type() String() = %q, want %q", r.String(), want)
	}
}

func TestValue(t *testing.T) {
	r := Value("42", 34)
	if len(r) != 1 {
		t.Errorf("Value() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "value" {
		t.Errorf("Value() Key = %q, want %q", v.Key, "value")
	}
	want := "4234"
	if v.Value != want {
		t.Errorf("Value() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Value() NoValue = %v, want false", v.NoValue)
	}
	want = `value="4234"`
	if r.String() != want {
		t.Errorf("Value() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Value("42", 34)
	if len(r) != 1 {
		t.Errorf("Attrs.Value() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "value" {
		t.Errorf("Attrs.Value() Key = %q, want %q", v.Key, "value")
	}
	want = "4234"
	if v.Value != want {
		t.Errorf("Attrs.Value() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Value() NoValue = %v, want false", v.NoValue)
	}
	want = `value="4234"`
	if r.String() != want {
		t.Errorf("Attrs.Value() String() = %q, want %q", r.String(), want)
	}
}

func TestWidth(t *testing.T) {
	r := Width(800, 0)
	if len(r) != 1 {
		t.Errorf("Width() length = %d, want 1", len(r))
	}
	v := r[0]
	if v.Key != "width" {
		t.Errorf("Width() Key = %q, want %q", v.Key, "width")
	}
	want := "8000"
	if v.Value != want {
		t.Errorf("Width() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Width() NoValue = %v, want false", v.NoValue)
	}
	want = `width="8000"`
	if r.String() != want {
		t.Errorf("Width() String() = %q, want %q", r.String(), want)
	}

	r = Attrs{}.Width(800, 0)
	if len(r) != 1 {
		t.Errorf("Attrs.Width() length = %d, want 1", len(r))
	}
	v = r[0]
	if v.Key != "width" {
		t.Errorf("Attrs.Width() Key = %q, want %q", v.Key, "width")
	}
	want = "8000"
	if v.Value != want {
		t.Errorf("Attrs.Width() Value = %q, want %q", v.Value, want)
	}
	if v.NoValue {
		t.Errorf("Attrs.Width() NoValue = %v, want false", v.NoValue)
	}
	want = `width="8000"`
	if r.String() != want {
		t.Errorf("Attrs.Width() String() = %q, want %q", r.String(), want)
	}
}
