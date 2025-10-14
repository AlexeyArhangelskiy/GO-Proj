package main

import (
	"fmt"
	"sync"
	"time"
)

// Интерфейс кеша, который нужно реализовать
//type Cache interface {
//	Set(key string, value any)
//	Get(key string) (any, bool)
//}

type item struct {
	value     any
	createdAt time.Time
}

type cache struct {
	mu     sync.RWMutex
	data   map[string]item
	ttl    time.Duration
	stopCh chan struct{}
}

// NewTTLCache создает новый кэш с заданным TTL временем жизни элементов и интервалом очистки
func NewTTLCache(ttl time.Duration, cleanupInterval time.Duration) *cache {
	c := &cache{
		data:   make(map[string]item),
		ttl:    ttl,
		stopCh: make(chan struct{}),
	}

	go c.cleanup(cleanupInterval)

	return c
}

func (c *cache) Set(key string, value any) {
	c.mu.Lock()
	c.data[key] = item{
		value:     value,
		createdAt: time.Now(),
	}
	c.mu.Unlock()
}

func (c *cache) Get(key string) (any, bool) {
	c.mu.RLock()
	//значение нет - nil false
	t, ok := c.data[key]
	if !ok {
		c.mu.RUnlock()
		return nil, false
	}

	if c.ttl <= 0 {
		val := t.value
		c.mu.RUnlock()
		return val, true
	}

	if c.ttl <= 0 || time.Since(t.createdAt) <= c.ttl {
		val := t.value
		c.mu.RUnlock()
		return val, true
	}
	return nil, false
}

func (c *cache) Close() {
	close(c.stopCh)
}

func (c *cache) cleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			c.mu.Lock()
			for key, t := range c.data {
				if time.Since(t.createdAt) > c.ttl {
					delete(c.data, key)
				}
			}
			c.mu.Unlock()
			fmt.Println("cleanup done")
		case <-c.stopCh:
			return
		}
	}
}

// значение просрочено - смотрим на время жизни (сравниваем с текущим) значит ->
//Добавляем клинап которым почистим за собой просроченные записи с каким то временем
// используй RWMutex

func main() {
	c := NewTTLCache(2*time.Second, 2*time.Second)

	c.Set("foo", "bar")

	time.Sleep(3 * time.Second) 

	v, ok := c.Get("foo")
	fmt.Println("после истечения:", v, ok) //  <nil>, false

	c.Close() 
	fmt.Println("Кэш завершён")
}
