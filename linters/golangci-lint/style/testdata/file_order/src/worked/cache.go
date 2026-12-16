package worked

import "time"

// NewCache allocates a cache.
func NewCache(n int) *Cache { return &Cache{entries: make(map[string]int, n)} } // want "constructor NewCache belongs after type Cache"

type Cache struct{ entries map[string]int }

// The maximum number of entries.
const maxEntries = 100 // want "const block belongs at the top of the file"

func (c *Cache) Get(k string) (int, bool) {
	_ = hash(k)
	v, ok := c.entries[k]
	return v, ok
}

// hash selects a bucket.
func hash(k string) uint64 { return uint64(len(k)) } // want "shared helper hash belongs at the end of the file"

func (c *Cache) evict() { clear(c.entries) } // want "helper evict belongs directly after Put"

func (c *Cache) Put(k string, v int) {
	_ = hash(k)
	if len(c.entries) >= maxEntries {
		c.evict()
	}
	c.entries[k] = v
}

type entry struct{ key string }

const defaultTTL = time.Minute // want "const block belongs in the single const declaration"
