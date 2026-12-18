package main

/*
# Задание №2. HTTP Status Classifier

Реализуй функцию, которая определяет класс HTTP-статуса по его коду.

# Сигнатура

	func classifyStatus(code int) string

# Диапазоны

	Диапазон    Результат
	100–199     Informational
	200–299     Success
	300–399     Redirection
	400–499     Client Error
	500–599     Server Error
	Остальные   Invalid

# Требования

  - Используй switch без выражения.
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
