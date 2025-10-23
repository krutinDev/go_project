package main

import (
	"sort"
	"sync"
)

// Storage — интерфейс абстрактного key-value хранилища.
type Storage interface {
	// Set сохраняет значение по ключу (или перезаписывает существующее).
	Set(key string, value string) error

	// Get возвращает значение и признак наличия ключа.
	Get(key string) (string, bool)

	// Delete удаляет ключ. Возвращает true, если ключ существовал.
	Delete(key string) bool

	// Has проверяет существование ключа.
	Has(key string) bool

	// Keys возвращает срез всех ключей (отсортируем для стабильности).
	Keys() []string

	// Clear удаляет все пары ключ-значение.
	Clear()
}

// MemoryStore — простая потокобезопасная реализация Storage в памяти.
// В реальном приложении можно заменить на любую другую реализацию,
// не меняя код, который работает через интерфейс Storage.
type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]string
}

// NewMemoryStore создаёт новое пустое in-memory хранилище.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]string),
	}
}

func (m *MemoryStore) Set(key, value string) error {
	m.mu.Lock()
	m.data[key] = value
	m.mu.Unlock()
	return nil
}

func (m *MemoryStore) Get(key string) (string, bool) {
	m.mu.RLock()
	v, ok := m.data[key]
	m.mu.RUnlock()
	return v, ok
}

func (m *MemoryStore) Delete(key string) bool {
	m.mu.Lock()
	_, existed := m.data[key]
	if existed {
		delete(m.data, key)
	}
	m.mu.Unlock()
	return existed
}

func (m *MemoryStore) Has(key string) bool {
	m.mu.RLock()
	_, ok := m.data[key]
	m.mu.RUnlock()
	return ok
}

func (m *MemoryStore) Keys() []string {
	m.mu.RLock()
	keys := make([]string, 0, len(m.data))
	for k := range m.data {
		keys = append(keys, k)
	}
	m.mu.RUnlock()

	// Для наглядности отсортируем ключи
	sort.Strings(keys)
	return keys
}

func (m *MemoryStore) Clear() {
	m.mu.Lock()
	m.data = make(map[string]string)
	m.mu.Unlock()
}
