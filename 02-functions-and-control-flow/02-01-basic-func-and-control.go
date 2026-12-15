package main

import (
	"math"
)

/*
Реализуй variadic-функцию. Функция принимает время выполнения запросов в миллисекундах.
Фугкция возвращает минимальное, максимальное и среднее значение.
min, max, avg := calculateStats(120, 350, 80, 210, 90)

Ожидаемый результат:
Min: 80
Max: 350
Average: 170.00

Если аргументов нет, верни три нуля. Не используй готовые функции поиска минимума и максимума.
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

/*
Задание №2. HTTP Status Classifier
func classifyStatus(code int) string

Диапазон	Результат
100–199	Informational
200–299	Success
300–399	Redirection
400–499	Client Error
500–599	Server Error
Остальные	Invalid
Используй switch без выражения.
*/
func classifyStatus(code int) string {
	switch {
	case code >= 100 && code <= 199:
		return "Informational"
	case code >= 200 && code <= 299:
		return "Success"
	case code >= 300 && code <= 399:
		return "Redirection"
	case code >= 400 && code <= 499:
		return "Client Error"
	case code >= 500 && code <= 599:
		return "Server Error"
	default:
		return "Invalid"
	}

}

/*
Задание №3. Счётчик событий
Реализуй замыкание: func createCounter(start, step int) func() int
Создай два независимых счётчика с разными параметрами и проверь их работу.
*/
func createCounter(start, step int) func() int {
	counter := start

	return func() int {
		counter += step

		return counter
	}
}

/*
Задание №4. Анализ строки
func analyzeString(s string) (
    bytes int,
    runes int,
    ascii int,
    nonASCII int,
)


Функция должна возвращать количество байтов, кодовых точек Unicode, ASCII-символов и остальных кодовых точек.
ASCII имеет диапазон от 0 до 127.

Входные данные:
analyzeString("GoПривет🚀")

Для подсчёта кодовых точек используй range, а не преобразование в []rune.
*/

func analyzeString(s string) (bytes int, runes int, ascii int, nonASCII int) {
	bytes = len(s)
	for _, char := range s {
		runes++

		if char <= 127 {
			ascii++
		} else {
			nonASCII++
		}
	}
	return
}

/*
Задание №5. Retry Mechanism
Реализуй механизм повторных попыток выполнения операции.
func retry(

	maxAttempts int,
	operation func() bool,

) bool

Функция должна вызывать переданную операцию до тех пор, пока она не вернёт true или не закончится допустимое количество попыток.
Проверь также сценарии, когда операция всегда завершается неудачей, успешна с первого раза или количество попыток равно нулю.
*/
func retry(maxAttempts int, operation func() bool) bool {
	for range maxAttempts {
		operationResult := operation()
		if operationResult {
			return true
		}
	}
	return false
}
