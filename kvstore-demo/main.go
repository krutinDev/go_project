package main

import (
	"fmt"
)

// demo показывает работу с любым хранилищем, соответствующим интерфейсу Storage.
func demo(s Storage) {
	fmt.Println("=== Демонстрация Storage через интерфейс ===")

	// 1) Запишем несколько значений
	_ = s.Set("user:1", "Alice")
	_ = s.Set("user:2", "Bob")
	_ = s.Set("app:env", "prod")

	// 2) Получим значение
	if v, ok := s.Get("user:1"); ok {
		fmt.Println("user:1 =", v)
	}

	// 3) Проверим существование ключа
	fmt.Println("Has(user:2)?", s.Has("user:2"))

	// 4) Посмотрим список ключей
	fmt.Println("Все ключи:", s.Keys())

	// 5) Удалим один ключ
	deleted := s.Delete("user:2")
	fmt.Println("Удалён user:2?", deleted)

	// 6) Повторно проверим ключи
	fmt.Println("Ключи после удаления:", s.Keys())

	// 7) Очистим хранилище
	s.Clear()
	fmt.Println("Ключи после Clear():", s.Keys())
}

func main() {
	// Подставляем любую реализацию интерфейса Storage.
	// Сейчас — in-memory хранилище.
	store := NewMemoryStore()

	// Передаём реализацию в функцию, работающую через интерфейс.
	demo(store)

	// При желании можно создать другие реализации (например, файловую, Redis, BoltDB)
	// и просто подставить их сюда без изменений в demo().
}
