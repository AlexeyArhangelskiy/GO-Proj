package main

import (
    "fmt"
    "sync"
    "time"
)

// Интерфейс кеша, который нужно реализовать
type Cache interface {
    Set(key string, value any)
    Get(key string) (any, bool)
}

type item struct {
    value      any
    expiration time.Time
}

type cache struct {
    mu   sync.Mutex
    data map[string]item
    ttl  time.Duration
}

// NewTTLCache создает новый кэш с заданным TTL временем жизни элементов и интервалом очистки
func NewTTLCache(ttl time.Duration, cleanupInterval time.Duration) cache {
    c := cache{
        data: make(map[string]item),
        ttl:  ttl,
    }


    go func() {
        ticker := time.NewTicker(cleanupInterval)
        defer ticker.Stop()

        for range ticker.C {
            c.cleanup()
        }
    }()

    return c
}

func (c cache) Set(key string, value any) {
    c.mu.Lock()
    defer c.mu.Unlock()

    c.data[key] = item{
        value:      value,
        expiration: time.Now().Add(c.ttl),
    }
}


func (c cache) Get(key string) (any, bool) {
    c.mu.Lock()
    defer c.mu.Unlock()

    it, ok := c.data[key]
    if !ok {
        return nil, false
    }

    if time.Now().After(it.expiration) {
        delete(c.data, key)
        return nil, false
    }

    return it.value, true
}


func (c cache) cleanup() {
    c.mu.Lock()
    defer c.mu.Unlock()

    now := time.Now()
    for k, it := range c.data {
        if now.After(it.expiration) {
            delete(c.data, k)
        }
    }
}


func main() {
    c := NewTTLCache(2*time.Second, 1*time.Second)

    c.Set("foo", "bar")

    if v, ok := c.Get("foo"); ok {
        fmt.Println("found:", v)
    }

    time.Sleep(3 * time.Second)

    if v, ok := c.Get("foo"); ok {
        fmt.Println("found:", v)
    } else {
        fmt.Println("not found (expired)")
    }
}
