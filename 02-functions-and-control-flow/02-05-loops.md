# Циклы
В Go существует одна конструкция для создания циклов — for, но у неё несколько форм.

## fori
```go
for i := 0; i < n; i++ {
    fmt.Println(i) // 0, 1, 2, 3, 4, 
}
```
Классический цикл с счетчиком.

## for + условие
```go
counter := 0

for counter < 5 {
    fmt.Println(counter) // 0, 1, 2, 3, 4
    counter++
}
```

## Бесконечный цикл
```go
for {
    fmt.Println("endless loop...")
}
```

## Перебор диапазона
```go
for i := range 5 {
    fmt.Println(i) // 0, 1, 2, 3, 4
}
```

Также можно перебирать коллекции.

```go
someCollection := []string{"Chudliki", "Bubliki"}

for index, value := range someCollection {
    fmt.Printf("Index: %d, Value: %s\n", index, value)
}
```

## Особенности в итерации по строкам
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

for i := 0; i < len(someString); i++ {
    fmt.Printf("%d: %08b\n", i, someString[i])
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

## Метки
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
