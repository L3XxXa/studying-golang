# Функции

## Базовый синтаксис функции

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

## Передача аргументов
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

## Возвращение ошибок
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

## Именнованные возвращаемые значения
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

## Variadic functions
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

## Функции как значения
Функцию можно сохранить как переменную и передать в другую функцию, как значение.

```go
func sum(a, b int) int {
    return a + b
}

func main() {
    sumVar := sum
    fmt.Println(sumVar(10, 20)) // 30
    fmt.Printf("%T\n", sumVar) // func(int, int) int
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
    fmt.Println(performOperation(10, 20, sum)) // 30
}
```

## Анонимные функции

```go
func main() {
    multiply := func (a int, b int) int {
        return a * b
    }
}
```
