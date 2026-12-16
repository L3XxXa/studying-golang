package main

/*
# Задание №3. Счётчик событий

Реализуй замыкание.

# Сигнатура

	func createCounter(start, step int) func() int

# Требования

  - Создай два независимых счётчика с разными параметрами и проверь их работу.
*/
func createCounter(start, step int) func() int {
	counter := start

	return func() int {
		counter += step

		return counter
	}
}
