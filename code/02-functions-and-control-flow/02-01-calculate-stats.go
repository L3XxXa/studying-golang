package main

import (
	"math"
)

/*
# Задание №1. Статистика времени запросов

Реализуй variadic-функцию. Она принимает время выполнения запросов
в миллисекундах и возвращает минимальное, максимальное и среднее значение.

# Сигнатура

	func calculateStats(values ...int) (min int, max int, avg float64)

# Пример

	min, max, avg := calculateStats(120, 350, 80, 210, 90)

Ожидаемый результат:

	Min: 80
	Max: 350
	Average: 170.00

# Требования

  - Если аргументов нет, верни три нуля.
  - Не используй готовые функции поиска минимума и максимума.
*/
func calculateStats(values ...int) (min int, max int, avg float64) {
	if len(values) == 0 {
		return 0, 0, 0.00
	}
	min, max, sum := math.MaxInt, 0, 0
	for _, value := range values {
		if value <= min {
			min = value
		}
		if value >= max {
			max = value
		}
		sum += value
	}
	return min, max, float64(sum) / float64(len(values))
}
