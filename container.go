package hx

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/shayanderson/hx/attr"
)

// Cache holds container caching configuration
type Cache struct {
	Disable   bool          // disable caching for this container
	KeyPrefix string        // prefix to add to cache keys
	TTL       time.Duration // time-to-live duration for cached items, 0 means no expiration
}

// Renderer represents a container that can render itself to an io.Writer
type Renderer interface {
	// Render writes the rendered output to the provided io.Writer
	Render(io.Writer) error
}

// Container represents a container that can hold nodes
type Container struct {
	Cache // caching configuration
	Nodes []any
}

// Append adds nodes to the container
func (c *Container) Append(v ...any) *Container {
	c.Nodes = append(c.Nodes, v...)
	return c
}

// Render writes the rendered output of the container to the provided io.Writer
func (c Container) Render(w io.Writer) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("hx.Container.Render: %v", r)
		}
	}()

	var s string
	k := makeCacheKey(c.Cache.KeyPrefix, c.Nodes)
	if v, ok := cacheLoad(c.Cache, k); ok {
		s = *v
	} else {
		var b strings.Builder
		for _, v := range c.Nodes {
			b.WriteString(makeString(v, true))
		}
		s = b.String()
		cachePut(c.Cache, k, &s)
	}
	_, err = w.Write([]byte(s))
	return err
}

// Doc represents an HTML document container
type Doc struct {
	Cache            // caching configuration
	Attrs attr.Attrs // document attributes
	Body  Body       // document body
	Head  Head       // document head
}

// Append adds nodes to the document body
func (d *Doc) Append(v ...any) *Doc {
	d.Body = append(d.Body, v...)
	return d
}

// Render writes the rendered output of the document to the provided io.Writer
func (d Doc) Render(w io.Writer) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("hx.Doc.Render: %v", r)
		}
	}()

	var s string
	k := makeCacheKey(d.Cache.KeyPrefix, d.Attrs, d.Head, d.Body)
	if v, ok := cacheLoad(d.Cache, k); ok {
		s = *v
	} else {
		r := []any{}
		for _, a := range d.Attrs {
			r = append(r, a)
		}
		r = append(r, d.Head, d.Body)
		s = Element{
			Nodes: r,
			Tag: Tag{
				Name:    "html",
				prepend: "<!DOCTYPE html>",
			},
		}.String()
		cachePut(d.Cache, k, &s)
	}
	_, err = w.Write([]byte(s))
	return err
}

// Group represents a group of renderers
type Group []Renderer

// Append adds a renderer to the group
func (g *Group) Append(r Renderer) Group {
	*g = append(*g, r)
	return *g
}

// Render writes the rendered output of the group to the provided io.Writer
func (g *Group) Render(w io.Writer) error {
	for _, r := range *g {
		if r == nil {
			continue
		}
		if err := r.Render(w); err != nil {
			return err
		}
	}
	return nil
}

// cacheLoad attempts to load a cached value for the given key
// returns the cached value and true if found, otherwise nil and false
// respects the container's caching configuration and global cache settings
func cacheLoad(c Cache, key string) (*string, bool) {
	cfg := defaultConfig.get()
	if cfg.CacheDisable || c.Disable {
		return nil, false
	}
	if v, ok := cfg.Cacher.Get(key); ok {
		return &v.Value, true
	}
	return nil, false
}

// cachePut stores a value in the cache with the given key
// respects the container's caching configuration and global cache settings
func cachePut(c Cache, key string, value *string) {
	cfg := defaultConfig.get()
	if cfg.CacheDisable || c.Disable {
		return
	}
	var ttl time.Duration
	if c.TTL > 0 { // specific ttl is priority
		ttl = c.TTL
	} else { // default ttl is fallback
		ttl = cfg.CacheTTL
	}
	defaultConfig.get().Cacher.Set(&CacheItem{
		Key:   key,
		TTL:   ttl,
		Value: *value,
	})
}
