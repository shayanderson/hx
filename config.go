package hx

import (
	"sync"
	"time"
)

// Config holds configuration settings for caching
type Config struct {
	Cacher       Cacher        // Cacher is the cache store
	CacheDisable bool          // CacheDisable indicates if caching is disabled globally
	CacheTTL     time.Duration // CacheTTL is the default time-to-live for cache items
}

// defaultConfig holds the global default configuration
var defaultConfig *config

// config is a thread-safe wrapper around Config
type config struct {
	config Config
	mu     sync.RWMutex
}

// init initializes the default configuration
func init() {
	defaultConfig = &config{
		config: Config{
			Cacher: newCache(),
		},
	}
}

// get retrieves the current configuration
func (c *config) get() Config {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.config
}

// set sets a new configuration
func (c *config) set(cfg Config) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if cfg.Cacher == nil {
		cfg.Cacher = newCache()
	}
	c.config = cfg
}

// SetDefaultConfig sets the global default configuration
func SetDefaultConfig(cfg Config) {
	defaultConfig.set(cfg)
}
