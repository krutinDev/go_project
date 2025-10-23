package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
)

// Dimensions — вложенная структура с размерами в сантиметрах.
type Dimensions struct {
	WidthCM  float64 `json:"width_cm"`
	HeightCM float64 `json:"height_cm"`
	DepthCM  float64 `json:"depth_cm"`
}

// Publisher — вложенная структура с данными издателя.
type Publisher struct {
	Name    string `json:"name"`
	Country string `json:"country"`
}

// Book — основная структура с вложенными полями и методами.
type Book struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Author     string     `json:"author"`
	PriceCents int        `json:"price_cents"`    // цена в копейках/центах
	InStock    int        `json:"in_stock"`       // остаток на складе
	Tags       []string   `json:"tags,omitempty"` // omitempty — не писать пустой массив
	Dimensions Dimensions `json:"dimensions"`
	Publisher  Publisher  `json:"publisher"`
}

// PriceWithTax возвращает цену с учетом налога (в процентах), округляя до ближайшей копейки/цента.
func (b Book) PriceWithTax(taxPct float64) int {
	return int(math.Round(float64(b.PriceCents) * (1 + taxPct/100)))
}

// ApplyDiscount применяет скидку в процентах к цене.
func (b *Book) ApplyDiscount(discountPct float64) {
	if discountPct < 0 {
		return
	}
	newPrice := float64(b.PriceCents) * (1 - discountPct/100)
	if newPrice < 0 {
		newPrice = 0
	}
	b.PriceCents = int(math.Round(newPrice))
}

// Sell списывает указанное количество с остатка.
func (b *Book) Sell(qty int) error {
	if qty <= 0 {
		return errors.New("количество для продажи должно быть больше нуля")
	}
	if b.InStock < qty {
		return fmt.Errorf("недостаточно на складе: есть %d, нужно %d", b.InStock, qty)
	}
	b.InStock -= qty
	return nil
}

// String — удобный человекочитаемый вывод.
func (b Book) String() string {
	return fmt.Sprintf(
		"Book[%s] %q by %s | price: %d¢ | stock: %d | size: %.1fx%.1fx%.1f cm | publisher: %s (%s)",
		b.ID, b.Title, b.Author, b.PriceCents, b.InStock,
		b.Dimensions.WidthCM, b.Dimensions.HeightCM, b.Dimensions.DepthCM,
		b.Publisher.Name, b.Publisher.Country,
	)
}

func main() {
	// 1) Создаем книгу
	book := Book{
		ID:         "bk-001",
		Title:      "The Go Programming Journey",
		Author:     "Jane Doe",
		PriceCents: 1599, // 15.99
		InStock:    10,
		Tags:       []string{"programming", "go", "bestseller"},
		Dimensions: Dimensions{
			WidthCM:  15.0,
			HeightCM: 23.0,
			DepthCM:  3.0,
		},
		Publisher: Publisher{
			Name:    "Gopher Press",
			Country: "USA",
		},
	}

	fmt.Println("— Исходные данные —")
	fmt.Println(book)
	fmt.Printf("Цена с НДС 20%%: %d¢\n\n", book.PriceWithTax(20))

	// 2) Применяем скидку 10%
	book.ApplyDiscount(10)
	fmt.Println("— После скидки 10% —")
	fmt.Println(book)
	fmt.Printf("Цена с НДС 20%%: %d¢\n\n", book.PriceWithTax(20))

	// 3) Продаем 2 экземпляра
	if err := book.Sell(2); err != nil {
		fmt.Println("Ошибка продажи:", err)
	} else {
		fmt.Println("— После продажи 2 шт. —")
		fmt.Println(book)
		fmt.Println()
	}

	// 4) Сериализация в JSON (в память)
	jsonBytes, err := json.MarshalIndent(book, "", "  ")
	if err != nil {
		fmt.Println("Ошибка сериализации в JSON:", err)
		return
	}
	fmt.Println("— JSON (pretty) —")
	fmt.Println(string(jsonBytes))

	// 5) Запись JSON в файл
	filename := "book.json"
	if err := os.WriteFile(filename, jsonBytes, 0o644); err != nil {
		fmt.Println("Ошибка записи файла:", err)
		return
	}
	fmt.Println("\nJSON сохранен в файл:", filename)

	// 6) Чтение из файла и десериализация обратно в структуру
	readBytes, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Ошибка чтения файла:", err)
		return
	}
	var bookFromFile Book
	if err := json.Unmarshal(readBytes, &bookFromFile); err != nil {
		fmt.Println("Ошибка десериализации JSON:", err)
		return
	}
	fmt.Println("\n— Данные после чтения из файла —")
	fmt.Println(bookFromFile)
}
