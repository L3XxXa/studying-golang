# Область видимости
## Основные области видимости (Scope)

| Область         | Что доступно                                                |
|-----------------|-------------------------------------------------------------|
| Universe scope  | Встроенные типы, функции и идентификаторы: `int`, `len`, `nil`, `true` |
| Package scope   | Объявления на уровне пакета                                 |
| File scope      | Импортированные пакеты                                      |
| Function body   | Параметры и локальные переменные функции                     |
| Block scope     | Переменные, объявленные внутри блока кода                    |
```go
package main

import "fmt"

var appName = "Data Platform" // package scope

func main() {
    port := 8080 // function body

    if port > 0 {
        status := "Running" // block scope

        fmt.Println(appName)
        fmt.Println(port)
        fmt.Println(status)
    }

    // fmt.Println(status) — ошибка
}
```
![scopes](image.png)

## Затененение переменных
```go
func main() {
    number := 10

    if true {
        number := 20

        fmt.Println(number) // 20
    }

    fmt.Println(number) // 10
}
```
Внутри if была создана новая переменная с таким же именем. Она временно затенила внешнюю переменную.
