# Функции и управление потоком исполнения

## Функции

### Базовый синтаксис функции

```go
// Базовая функция
func sum(a int, b int) int {
	return a + b
}

func caluclate(a int, b int) (int, int, int) {
	return a + b, a - b, a * b
}

func callCalculate() {
	sum, diff, product := caluclate(10, 5)
	fmt.Println(sum)     // 15
	fmt.Println(diff)    // 5
	fmt.Println(product) // 50

	// или
	sum2, _, _ := caluclate(15, 5)
	fmt.Println(sum2) // 20
}
```

### Передача аргументов
В Go все аргументы передаются по значению.

При вызове функции её параметры получают копии переданных значений.

```go
func increment(number int) {
    number++
    fmt.Println("Inside:", number) // 11
}

func main() {
    number := 10

    increment(number)

    fmt.Println("Outside:", number) // 10
}
```
> Важно: при передаче slice, map или указателя также копируется значение, но через эту копию может быть доступна общая область данных. Поэтому копирование аргумента не всегда означает полную независимость данных.

### Возвращение ошибок
Особенно часто множественные возвращаемые значения используются для обработки ошибок.

```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("division by zero")
    }

    return a / b, nil
}

// ...

result, err := divide(10, 0)

if err != nil {
    fmt.Println(err)
    return
}

fmt.Println(result)
```

### Именнованные возвращаемые значения
Возвращаемым значениям можно присвоить имена непосредственно в сигнатуре функции.
```go
func calculate(a, b int) (sum int, product int) {
    sum = a + b
    product = a * b

    return
}
```
В этом коде проиходит следующее:
- Переменные `sum` и `product` автоматически создаются при входе в функцию и получают zero values.
- Пустой return называется `naked return`. Он возвращает текущие значения именованных результатов.

### Variadic functions
`Variadic functions` - функции с переменным количеством аргументов.
```go
func sum(numbers ...int) int {
    total := 0
    for _, number := range numbers {
        total += number
    }

    return total
}
```

### Функции как значения
Функцию можно сохранить как переменную и передать в другую функцию, как значение.

```go
func sum(a, b int) int {
    return a + b
}

func main() {
    sumVar := sum
    fmt.Println(operation(10, 20)) // 30
    fmt.Printf("%T\n", operation) // func(int, int) int
}
```

Также можно передавать функцию как аргумент другой функции.
```go
func performOperation(a int, b int, operation func(int, int) int) int {
    return operation(a, b)
}

func sum(a, b int) int {
    return a + b
}

func main() {
    fmt.Println(operation(10, 20, sum)) // 30
}
```

### Анонимные функции

```go
func main() {
    multiply := func (a int, b int) int {
        return a * b
    }
}
```

## Замыкания (хай классический собес на фронта)
Замыкание — функция, которая сохраняет доступ к переменным из окружающей области видимости.
```go
func counter() func () int {
    count := 0
    return func () int {
        count++
        return count
    }
}

const counterFunc = counter()
counterFunc()
```

## Область видимости
### Основные области видимости (Scope)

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

### Затененение переменных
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

## Условные конструкции
### if/else
```go
if temperature > 30 {
    fmt.Println("Hot")
} else if temperature >= 15 {
    fmt.Println("Norm")
} else {
    fmt.Println("Cold")
}
```
Круглые скобки необязательны.

#### Инициализация в if
```go
if result := 10 * 20; result > 100 {
    fmt.Println(result)
}
```
До точки с запятой выполняется начальное выражение, после нее проверяется условие. Переменная result доступна только внутри этой конструкции if, включая else.

Частый пример:
```go
if result, err := divide(10, 2); err != nil {
    fmt.Println(err)
} else {
    fmt.Println(result)
}
```

### switch
```go
switch status {
    case 200:
        fmt.Println("OK")
    case 400:
        fmt.Println("Bad Request")
    case 404:
        fmt.Println("Not Found")
    case 500:
        fmt.Println("Internal Server Error")
    default:
        fmt.Println("Unknown status")
}
// ИЛИ множественное
switch status {
    case 200, 201, 204:
        fmt.Println("Success")
    case 400, 401, 403, 404:
        fmt.Println("Client error")
    case 500, 502, 503:
        fmt.Println("Server error")
}

switch 1 {
    case 1:
        fmt.Println("1")
        fallthrough // Перейти к следующему кейсу.
    case 2:
        fmt.Println("2")
    case 3:
        fmt.Println("3")
}
```

## Циклы
В Go существует одна конструкция для создания циклов — for, но у неё несколько форм.

### fori
```go
for i := 0; i < n; i++ {
    fmt.Println(i) // 0, 1, 2, 3, 4, 
}
```
Классический цикл с счетчиком.

### for + условие
```go
counter := 0

for counter < 5 {
    fmt.Println(counter) // 0, 1, 2, 3, 4
    counter++
}
```

### Бесконечный цикл
```go
for {
    fmt.Println("endless loop...")
}
```

### Перебор диапазона
```go
for i := range 5 {
    fmt.Println(i) // 0, 1, 2, 3, 4, 5
}
```

Также можно перебирать коллекции.

```go
someCollection := []string{"Chudliki", "Bubliki"}

for index, value := range someCollection {
    fmt.Printf("Index: %d, Value: %s\n", index, value)
}
```

### Особенности в итерации по строкам
При итерации по строке при помощи range в индексе будет держаться **не** порядковый номер элемента в строке, а байтовое смещение от начальной точки. value при этом - декодированное значение rune. То есть
```go
someString := "GoПривет"

for index, value := range someString {
    fmt.Printf("Index: %d, Char: %c", index, value)
    // Index: 0, Char: G
    // Index: 1, Char: o
    // Index: 2, Char: П
    // Index: 4, Char: р
    // Index: 6, Char: и
    // Index: 8, Char: в
    // Index: 10, Char: е
    // Index: 12, Char: т
}
```
Также можно перебрать отдельные байты
```go
someString := "GoПривет"

for i := 0; i < len(message); i++ {
    fmt.Printf("%d: %08b\n", i, message[i])
    // 0: 01000111
    // 1: 01101111
    // 2: 11010000
    // 3: 10011111
    // 4: 11010001
    // 5: 10000000
    // 6: 11010000
    // 7: 10111000
    // 8: 11010000
    // 9: 10110010
    // 10: 11010000
    // 11: 10110101
    // 12: 11010001
    // 13: 10000010
}
```

### Метки
```go
Outer:
    for i := 0; i < 10; i++ {
        for j := 0; j < 10; j++ {
            if i == 2 && j == 3 {
                break Outer // завершает весь цикл.
            }
        }
    }
```
