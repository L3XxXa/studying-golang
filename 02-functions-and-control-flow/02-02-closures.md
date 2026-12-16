# Замыкания (хай классический собес на фронта)
Замыкание — функция, которая сохраняет доступ к переменным из окружающей области видимости.
```go
func counter() func () int {
    count := 0
    return func () int {
        count++
        return count
    }
}

counterFunc := counter()
counterFunc()
```
