package main

import (
	"fmt"
)

// QuickSort сортирует срез целых чисел "на месте" (in-place) алгоритмом быстрой сортировки.
func QuickSort(nums []int) {
	if len(nums) < 2 {
		return
	}
	quickSort(nums, 0, len(nums)-1)
}

// Вспомогательная функция: быстрая сортировка с двухсторонним разбиением.
// Реализация использует "хвостовую рекурсию" (рекурсивно сортируем меньшую часть),
// чтобы ограничивать глубину стека и не переполнить его на больших входах.
func quickSort(a []int, left, right int) {
	for left < right {
		i, j := left, right
		pivot := a[left+(right-left)/2] // середина как опорный элемент

		// Двухуказательный проход
		for i <= j {
			for a[i] < pivot {
				i++
			}
			for a[j] > pivot {
				j--
			}
			if i <= j {
				a[i], a[j] = a[j], a[i]
				i++
				j--
			}
		}

		// Рекурсивно сортируем меньшую часть, а на большую идём циклом (tail-call elimination)
		if (j - left) < (right - i) {
			if left < j {
				quickSort(a, left, j)
			}
			left = i
		} else {
			if i < right {
				quickSort(a, i, right)
			}
			right = j
		}
	}
}

func main() {
	// Пример данных
	nums := []int{5, 1, 4, 2, 8, -3, 0, 2}
	fmt.Println("Исходный срез:", nums)
	QuickSort(nums)
	fmt.Println("Отсортированный:", nums)
}
