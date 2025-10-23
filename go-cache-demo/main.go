package main

import (
	"fmt"
	"sync"
	"time"
)

// Cache — простой потокобезопасный кэш в памяти.
// Хранит пары ключ/значение (строки для простоты).
type Cache struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewCache() *Cache {
	return &Cache{data: make(map[string]string)}
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	c.data[key] = value
	c.mu.Unlock()
}

func (c *Cache) Clear() {
	c.mu.Lock()
	c.data = make(map[string]string)
	c.mu.Unlock()
}

// StartAutoClear запускает периодическую очистку кэша с помощью time.Ticker.
// Каждые interval кэш будет полностью очищаться.
// Завершение — по сигналу в stop.
func (c *Cache) StartAutoClear(interval time.Duration, stop <-chan struct{}) {
	ticker := time.NewTicker(interval)
	go func() {
		for {
			select {
			case <-ticker.C:
				fmt.Println("[CLEANER] Clearing whole cache...")
				c.Clear()
			case <-stop:
				fmt.Println("[CLEANER] Stopping cleaner.")
				ticker.Stop()
				return
			}
		}
	}()
}

// ClearAfter очищает кэш один раз по истечении d (one-shot) с помощью time.Timer.
// Возвращает канал done, который закрывается после очистки.
func ClearAfter(c *Cache, d time.Duration) <-chan struct{} {
	done := make(chan struct{})
	timer := time.NewTimer(d)
	go func() {
		<-timer.C
		fmt.Println("[TIMER] One-shot clear: time's up, clearing cache once.")
		c.Clear()
		close(done)
	}()
	return done
}

// Симуляция "дорогого" вычисления/загрузки.
func expensiveCall() string {
	time.Sleep(900 * time.Millisecond)
	return time.Now().Format(time.RFC3339Nano)
}

func main() {
	cache := NewCache()

	// Запускаем периодическую очистку (Ticker) каждые 5 секунд.
	stopCleaner := make(chan struct{})
	cache.StartAutoClear(5*time.Second, stopCleaner)

	// Демонстрация работы кэша: три обращения с интервалом 2 секунды.
	for i := 1; i <= 3; i++ {
		key := "user:42"
		if v, ok := cache.Get(key); ok {
			fmt.Printf("[%d] Cache HIT: %s\n", i, v)
		} else {
			fmt.Printf("[%d] Cache MISS: computing...\n", i)
			v = expensiveCall()
			cache.Set(key, v)
			fmt.Printf("[%d] Saved to cache: %s\n", i, v)
		}
		time.Sleep(2 * time.Second)
	}

	// Ждём, чтобы тикер хотя бы раз сработал и очистил кэш.
	fmt.Println("Waiting to see periodic auto-clear...")
	time.Sleep(7 * time.Second)

	// Проверяем, что кэш очистился.
	if _, ok := cache.Get("user:42"); !ok {
		fmt.Println("Cache is empty after periodic auto-clear (expected).")
	} else {
		fmt.Println("Unexpected: value still in cache.")
	}

	// Демонстрация one-shot очистки (Timer): очистим один раз через 3 секунды.
	cache.Set("temp", "123")
	fmt.Println("Set temp=123, will clear cache once in 3s using Timer...")
	done := ClearAfter(cache, 3*time.Second)
	<-done

	if _, ok := cache.Get("temp"); !ok {
		fmt.Println("One-shot Timer cleared the cache (temp gone).")
	} else {
		fmt.Println("Unexpected: temp still present.")
	}

	// Останавливаем периодический клинер и выходим.
	close(stopCleaner)
	fmt.Println("Done.")
}
