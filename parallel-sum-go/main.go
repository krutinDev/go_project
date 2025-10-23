package main

import (
	"fmt"
	"runtime"
)

// sumSlice считает сумму элементов подмасссива и отправляет результат в канал out.
// out объявлен как chan<- int64, чтобы подчеркнуть, что мы только отправляем в канал.
func sumSlice(nums []int64, out chan<- int64) {
	var s int64
	for _, v := range nums {
		s += v
	}
	out <- s
}

func main() {
	// Подготовим данные: числа от 1 до N.
	N := 1_000_000 // миллион элементов
	data := make([]int64, N)
	for i := 0; i < N; i++ {
		data[i] = int64(i + 1)
	}

	// Количество горутин возьмём по числу логических CPU.
	workers := runtime.NumCPU()

	// Буферизованный канал для частичных сумм (буфер = числу планируемых горутин).
	results := make(chan int64, workers)

	// Разобьём данные на чанки примерно одинакового размера.
	chunkSize := (len(data) + workers - 1) / workers // округление вверх
	chunks := 0

	for start := 0; start < len(data); start += chunkSize {
		end := start + chunkSize
		if end > len(data) {
			end = len(data)
		}
		chunk := data[start:end]
		chunks++
		go sumSlice(chunk, results) // параллельный запуск подсчёта
	}

	// Соберём частичные суммы из канала.
	var total int64
	for i := 0; i < chunks; i++ {
		total += <-results
	}

	// Для проверки посчитаем ожидаемую сумму: 1 + 2 + ... + N = N*(N+1)/2
	expected := int64(N) * int64(N+1) / 2

	fmt.Printf("Длина данных: %d\n", N)
	fmt.Printf("Горутин: %d (фактических чанков: %d)\n", workers, chunks)
	fmt.Printf("Сумма (параллельно): %d\n", total)
	fmt.Printf("Сумма (ожидаемая):  %d\n", expected)
}
