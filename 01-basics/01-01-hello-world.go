/*
	==========Хэллоу ворлд==========
*/

// Каждый файл в го принадлежит какому-то пакету
package main

// Factored import statement - предпочтительный вариант
import (
	"fmt"
	"math/rand"
)

// Обычный импорт.

func main() {
	fmt.Println("Hello, L3xxxxxxa!")
	fmt.Printf("rand int: %d\n", rand.Int())
}

/*
	Запуск: go run .
	Компиляция: go build .
	Тесты: go test
	Форматирование: go fmt
	Проверка на ошибки go vet
	Зависимости модуля в порядок: go mod
	Кросс-компиляция, например под линух: GOOS=linux GOARCH=amd64 go build -o app-linux .
*/
