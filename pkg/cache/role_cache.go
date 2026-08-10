package cache

import (
	"sync"
	"time"

	"backend/internal/domain"
)

type RoleCache interface {
	Get(slug string) (*domain.Role, bool)
	Set(slug string, role *domain.Role)
	Invalidate(slug string)
	InvalidateAll()
}

type cacheItem struct {
	role      *domain.Role
	expiresAt time.Time
}

type inMemoryRoleCache struct {
	mu    sync.RWMutex
	items map[string]cacheItem
	ttl   time.Duration
}

func NewRoleCache(ttl time.Duration) RoleCache {
	if ttl == 0 {
		ttl = 5 * time.Minute
	}
	return &inMemoryRoleCache{
		items: make(map[string]cacheItem),
		ttl:   ttl,
	}
}

func (c *inMemoryRoleCache) Get(slug string) (*domain.Role, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, ok := c.items[slug]
	if !ok || time.Now().After(item.expiresAt) {
		return nil, false
	}
	return item.role, true
}

func (c *inMemoryRoleCache) Set(slug string, role *domain.Role) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[slug] = cacheItem{
		role:      role,
		expiresAt: time.Now().Add(c.ttl),
	}
}

func (c *inMemoryRoleCache) Invalidate(slug string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, slug)
}

func (c *inMemoryRoleCache) InvalidateAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]cacheItem)
}
