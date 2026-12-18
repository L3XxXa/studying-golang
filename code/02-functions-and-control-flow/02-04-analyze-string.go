package main

/*
# Задание №4. Анализ строки

Функция должна возвращать количество байтов, кодовых точек Unicode,
ASCII-символов и остальных кодовых точек.
ASCII имеет диапазон от 0 до 127.

# Сигнатура

	func analyzeString(s string) (bytes int, runes int, ascii int, nonASCII int)

# Пример

Входные данные:

	analyzeString("GoПривет🚀")

# Требования

  - Для подсчёта кодовых точек используй range, а не преобразование в []rune.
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
