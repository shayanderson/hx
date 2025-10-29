package hx

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shayanderson/hx/attr"
)

func TestContainer(t *testing.T) {
	SetDefaultConfig(Config{CacheDisable: false})
	c := Container{}
	c.Append("hello", " ", "world", "!", 123)
	if len(c.Nodes) != 5 {
		t.Errorf("Container.Append() len = %d, want %d", len(c.Nodes), 5)
	}
	if c.Cache.Disable {
		t.Errorf("Container.Append() Cache.Disable = true, want false")
	}
	if c.Cache.KeyPrefix != "" {
		t.Errorf("Container.Append() Cache.KeyPrefix = %q, want empty", c.Cache.KeyPrefix)
	}
	if c.Cache.TTL != 0 {
		t.Errorf("Container.Append() Cache.TTL = %v, want 0", c.Cache.TTL)
	}

	var buf strings.Builder
	err := c.Render(&buf)
	if err != nil {
		t.Fatalf("Container.Render() error = %v", err)
	}
	want := "hello world!123"
	if buf.String() != want {
		t.Errorf("Container.Render() = %q, want %q", buf.String(), want)
	}
	buf.Reset()
	err = c.Render(&buf) // cache hit
	if err != nil {
		t.Fatalf("Container.Render() second call error = %v", err)
	}
	if buf.String() != want {
		t.Errorf("Container.Render() second call = %q, want %q", buf.String(), want)
	}

	c = Container{
		Cache: Cache{Disable: true, KeyPrefix: "test-", TTL: time.Second},
		Nodes: []any{Div{"one"}},
	}
	c.Nodes = append(c.Nodes, Div{"two"}, Div{"three"})
	if !c.Cache.Disable {
		t.Errorf("Container.Cache.Disable = false, want true")
	}
	if c.Cache.KeyPrefix != "test-" {
		t.Errorf("Container.Cache.KeyPrefix = %q, want %q", c.Cache.KeyPrefix, "test-")
	}
	if c.Cache.TTL != time.Second {
		t.Errorf("Container.Cache.TTL = %v, want %v", c.Cache.TTL, time.Second)
	}

	buf.Reset()
	err = c.Render(&buf)
	if err != nil {
		t.Fatalf("Container.Render() error = %v", err)
	}
	want = "<div>one</div><div>two</div><div>three</div>"
	if buf.String() != want {
		t.Errorf("Container.Render() = %q, want %q", buf.String(), want)
	}

	c.Nodes = append(c.Nodes, struct{ ID string }{ID: "bad"})
	err = c.Render(&buf)
	if err == nil {
		t.Fatalf("Container.Render() with invalid node type error = nil, want non-nil")
	}
	want = "hx.Container.Render: unsupported node type struct { ID string }: {ID:bad}"
	if err.Error() != want {
		t.Errorf("Container.Render() with invalid node type error = %q, want %q", err.Error(), want)
	}
}

func TestDoc(t *testing.T) {
	SetDefaultConfig(Config{CacheDisable: false})
	d := Doc{
		Attrs: attr.Lang("en"),
		Head: Head{
			Title{"Test Document"},
		},
		Body: Body{
			Div{"Hello, world!"},
		},
	}
	d.Append(Div{"test"}, P{"test", "ing"})
	if len(d.Body) != 3 {
		t.Errorf("Doc.Append() len = %d, want %d", len(d.Body), 3)
	}

	var buf strings.Builder
	err := d.Render(&buf)
	if err != nil {
		t.Fatalf("Doc.Render() error = %v", err)
	}
	want := `<!DOCTYPE html><html lang="en"><head><title>Test Document</title></head><body><div>Hello, world!</div><div>test</div><p>testing</p></body></html>`
	if buf.String() != want {
		t.Errorf("Doc.Render() = %q, want %q", buf.String(), want)
	}
	buf.Reset()
	err = d.Render(&buf) // cache hit
	if err != nil {
		t.Fatalf("Doc.Render() second call error = %v", err)
	}
	if buf.String() != want {
		t.Errorf("Doc.Render() second call = %q, want %q", buf.String(), want)
	}

	d = Doc{
		Cache: Cache{Disable: true, KeyPrefix: "doc-", TTL: time.Minute},
		Attrs: attr.Lang("en"),
		Head: Head{
			Title{"No Cache Document"},
		},
		Body: Body{
			P{"This document has caching disabled."},
		},
	}
	buf.Reset()
	err = d.Render(&buf)
	if err != nil {
		t.Fatalf("Doc.Render() error = %v", err)
	}
	want = `<!DOCTYPE html><html lang="en"><head><title>No Cache Document</title></head><body><p>This document has caching disabled.</p></body></html>`
	if buf.String() != want {
		t.Errorf("Doc.Render() = %q, want %q", buf.String(), want)
	}

	d.Body = append(d.Body, struct{ ID string }{ID: "bad"})
	err = d.Render(&buf)
	if err == nil {
		t.Fatalf("Doc.Render() with invalid node type error = nil, want non-nil")
	}
	want = "hx.Doc.Render: unsupported node type struct { ID string }: {ID:bad}"
	if err.Error() != want {
		t.Errorf("Doc.Render() with invalid node type error = %q, want %q", err.Error(), want)
	}
}

type mockCache struct {
	fetched atomic.Int32
	stored  atomic.Int32
}

func (m *mockCache) Get(key string) (*CacheItem, bool) {
	m.fetched.Add(1)
	return nil, false
}

func (m *mockCache) Set(item *CacheItem) {
	m.stored.Add(1)
}

func TestGroup(t *testing.T) {
	SetDefaultConfig(Config{CacheDisable: false})
	g := Group{
		&Container{Nodes: []any{Div{"one"}}},
		&Container{Cache: Cache{Disable: true}, Nodes: []any{Div{"two"}}},
		&Doc{Body: Body{Div{"three"}}},
		nil,
	}
	g.Append(&Container{Cache: Cache{Disable: true}, Nodes: []any{Div{"four"}}})
	if len(g) != 5 {
		t.Errorf("Group.Append() len = %d, want %d", len(g), 5)
	}
	var buf strings.Builder
	err := g.Render(&buf)
	if err != nil {
		t.Fatalf("Group.Render() error = %v", err)
	}
	want := "<div>one</div><div>two</div><!DOCTYPE html><html><head></head><body><div>three</div></body></html><div>four</div>"
	if buf.String() != want {
		t.Errorf("Group.Render() = %q, want %q", buf.String(), want)
	}

	mc := &mockCache{}
	SetDefaultConfig(Config{CacheDisable: false, Cacher: mc})
	err = g.Render(&buf)
	if err != nil {
		t.Fatalf("Group.Render() with mock cache error = %v", err)
	}
	if mc.fetched.Load() != 2 {
		t.Errorf("Group.Render() mockCache fetched = %d, want %d", mc.fetched.Load(), 2)
	}
	if mc.stored.Load() != 2 {
		t.Errorf("Group.Render() mockCache stored = %d, want %d", mc.stored.Load(), 2)
	}
	err = g.Render(&buf)
	if err != nil {
		t.Fatalf("Group.Render() second call with mock cache error = %v", err)
	}
	if mc.fetched.Load() != 4 {
		t.Errorf("Group.Render() second call mockCache fetched = %d, want %d", mc.fetched.Load(), 4)
	}
	if mc.stored.Load() != 4 {
		t.Errorf("Group.Render() second call mockCache stored = %d, want %d", mc.stored.Load(), 4)
	}

	buf.Reset()
	g.Append(&Container{
		Nodes: []any{struct{ ID string }{ID: "no"}},
	})
	err = g.Render(&buf)
	if err == nil {
		t.Fatalf("Group.Render() with invalid node type error = nil, want non-nil")
	}
	want = "hx.Container.Render: unsupported node type struct { ID string }: {ID:no}"
	if err.Error() != want {
		t.Errorf("Group.Render() with invalid node type error = %q, want %q", err.Error(), want)
	}
}

func TestCacheLoad(t *testing.T) {
	SetDefaultConfig(Config{CacheDisable: false})
	c := Cache{KeyPrefix: "test-", TTL: time.Second * 10}
	key := makeCacheKey(c.KeyPrefix, "value1", 123)

	v, ok := cacheLoad(c, key)
	if ok {
		t.Errorf("cacheLoad() miss ok = true, want false")
	}
	if v != nil {
		t.Errorf("cacheLoad() miss value = %v, want nil", v)
	}

	s := "cached value"
	cachePut(c, key, &s)
	v, ok = cacheLoad(c, key)
	if !ok {
		t.Errorf("cacheLoad() hit ok = false, want true")
	}
	if v == nil || *v != s {
		t.Errorf("cacheLoad() hit value = %v, want %q", v, s)
	}

	SetDefaultConfig(Config{CacheDisable: true})
	v, ok = cacheLoad(c, key)
	if ok {
		t.Errorf("cacheLoad() with disabled cache ok = true, want false")
	}
	if v != nil {
		t.Errorf("cacheLoad() with disabled cache value = %v, want nil", v)
	}

	c.Disable = true
	v, ok = cacheLoad(c, key)
	if ok {
		t.Errorf("cacheLoad() with disabled cache ok = true, want false")
	}
	if v != nil {
		t.Errorf("cacheLoad() with disabled cache value = %v, want nil", v)
	}
}

func TestCachePut(t *testing.T) {
	SetDefaultConfig(Config{CacheDisable: false})
	c := Cache{KeyPrefix: "test-", TTL: time.Second * 10}
	key := makeCacheKey(c.KeyPrefix, "value2", 456)
	s := "another cached value"
	cachePut(c, key, &s)

	v, ok := cacheLoad(c, key)
	if !ok {
		t.Errorf("cacheLoad() after put ok = false, want true")
	}
	if v == nil || *v != s {
		t.Errorf("cacheLoad() after put value = %v, want %q", v, s)
	}

	SetDefaultConfig(Config{CacheDisable: true})
	key2 := makeCacheKey(c.KeyPrefix, "value3", 789)
	s2 := "cached value when disabled"
	cachePut(c, key2, &s2)

	v, ok = cacheLoad(c, key2)
	if ok {
		t.Errorf("cacheLoad() after put with disabled cache ok = true, want false")
	}
	if v != nil {
		t.Errorf("cacheLoad() after put with disabled cache value = %v, want nil", v)
	}

	c.Disable = true
	key3 := makeCacheKey(c.KeyPrefix, "value4", 101112)
	s3 := "cached value when cache struct disabled"
	cachePut(c, key3, &s3)

	v, ok = cacheLoad(c, key3)
	if ok {
		t.Errorf("cacheLoad() after put with disabled cache ok = true, want false")
	}
	if v != nil {
		t.Errorf("cacheLoad() after put with disabled cache value = %v, want nil", v)
	}
}
