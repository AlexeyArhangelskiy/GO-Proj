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
	mu   sync.RWMutex
	data map[string]item
	ttl  time.Duration
}

// NewTTLCache создает новый кэш с заданным TTL временем жизни элементов и интервалом очистки
func NewTTLCache(ttl time.Duration) *cache {
	return &cache{
		data: make(map[string]item),
		ttl:  ttl,
	}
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
	//значение не просрочено - true
	if time.Since(t.createdAt) <= c.ttl {
		val := t.value
		c.mu.RUnlock()
		return val, true
	} else {
		c.mu.RUnlock()
		c.mu.Lock()
		delete(c.data, key)
		c.mu.Unlock()
		return nil, false
	}

}

// значение просрочено - смотрим на время жизни (сравниваем с текущим) значит ->
//Добавляем клинап которым почистим за собой просроченные записи с каким то временем
// используй RWMutex

func main() {
	c := NewTTLCache(2 * time.Second)

	c.Set("a", 123)
	v, ok := c.Get("a")
	fmt.Println("до истечения:", v, ok) // 123 true

	time.Sleep(3 * time.Second)
	v, ok = c.Get("a")
	fmt.Println("после истечения:", v, ok) //  <nil> false


	never := NewTTLCache(0)
	never.Set("perm", "forever")
	v2, ok2 := never.Get("perm")
	fmt.Println("бессрочно:", v2, ok2) //  "forever" true
}
