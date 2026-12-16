# Условные конструкции
## if/else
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

### Инициализация в if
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

## switch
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
