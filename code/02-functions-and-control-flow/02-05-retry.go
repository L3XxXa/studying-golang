package main

/*
# Задание №5. Retry Mechanism

Реализуй механизм повторных попыток выполнения операции.
Функция должна вызывать переданную операцию до тех пор, пока она не вернёт
true или не закончится допустимое количество попыток.

# Сигнатура

	func retry(maxAttempts int, operation func() bool) bool

# Требования

Проверь также сценарии, когда:

  - операция всегда завершается неудачей;
  - операция успешна с первого раза;
  - количество попыток равно нулю.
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
