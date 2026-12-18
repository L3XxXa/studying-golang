# Go: конспекты

Конспекты лежат в [notes/](notes/), задания и примеры кода — в [code/](code/).

## 01. Основы

- [Hello world](code/01-basics/01-01-hello-world.go) — первая программа: `package main`, импорты, вывод через `fmt`.
- [Модули и пакеты](notes/01-basics/01-02-modules-and-packets.md) — `go.mod` и `go.sum`, основные команды `go mod`, организация кода в пакеты.
- [Переменные и типы](notes/01-basics/01-03-variables-and-types.md) — числовые типы, строки, `bool`, переменные и константы, `iota`, zero value, приведение типов, форматированный вывод через `fmt`. Задание: [homework](code/01-basics/01-03-variables-and-types-homework.go).

## 02. Функции и управление потоком

- [Функции](notes/02-functions-and-control-flow/02-01-functions.md) — синтаксис, передача аргументов, возврат ошибок, именованные результаты, variadic, функции как значения, анонимные функции. Задание: [статистика запросов](code/02-functions-and-control-flow/02-01-calculate-stats.go).
- [Замыкания](notes/02-functions-and-control-flow/02-02-closures.md) — функция, сохраняющая доступ к переменным окружающей области. Задание: [HTTP status classifier](code/02-functions-and-control-flow/02-02-classify-status.go).
- [Область видимости](notes/02-functions-and-control-flow/02-03-scope.md) — universe, package, file и block scope, затенение переменных. Задание: [счётчик событий](code/02-functions-and-control-flow/02-03-create-counter.go).
- [Условные конструкции](notes/02-functions-and-control-flow/02-04-conditions.md) — `if/else` с инициализацией, `switch`. Задание: [анализ строки](code/02-functions-and-control-flow/02-04-analyze-string.go).
- [Циклы](notes/02-functions-and-control-flow/02-05-loops.md) — формы `for`, `range`, итерация по строкам (байты и руны), метки. Задание: [retry](code/02-functions-and-control-flow/02-05-retry.go).

## 03. Массивы и слайсы

- [Массивы](notes/03-slices-and-arrays/03-01-arrays.md) — объявление, хранение в памяти, размер и длина, копирование.
- [Слайсы](notes/03-slices-and-arrays/03-02-slices.md) — устройство слайса, len и cap, объявление, `append`, slicing и общий backing array, передача в функции, копирование, удаление элементов, типичные ошибки.
- [Слайсы: выделение памяти и внутренности](notes/03-slices-and-arrays/03-03-slices-internals.md) — алгоритм роста capacity, size classes, функции рантайма, предварительное выделение памяти, утечки через срезы, сложность операций.
