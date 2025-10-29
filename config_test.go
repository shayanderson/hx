package hx

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	if defaultConfig == nil {
		t.Error("defaultConfig should not be nil")
	}
	if defaultConfig.get().Cacher == nil {
		t.Error("defaultConfig Cacher should not be nil")
	}
}

func TestSetDefaultConfig(t *testing.T) {
	cfg := Config{
		CacheDisable: true,
		CacheTTL:     10 * time.Minute,
	}

	SetDefaultConfig(cfg)

	got := defaultConfig.get()
	if got.CacheDisable != cfg.CacheDisable {
		t.Errorf("expected CacheDisable %v, got %v", cfg.CacheDisable, got.CacheDisable)
	}
	if got.CacheTTL != cfg.CacheTTL {
		t.Errorf("expected CacheTTL %v, got %v", cfg.CacheTTL, got.CacheTTL)
	}
	if got.Cacher == nil {
		t.Error("Cacher should not be nil after setting config")
	}
}
