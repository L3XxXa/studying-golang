package main

import (
	"fmt"
	"unsafe"
)

/*
Задание №1. Исследование типов
Создай переменные типов int, int8, int64, uint8, float32, float64, bool, string, byte и rune.
Выведи значение и тип каждой переменной с помощью fmt.Printf.
Дополнительно изучи unsafe.Sizeof и попробуй вывести размер каждого значения в байтах. Учти, что для строки эта функция показывает размер самого строкового значения, а не всех данных строки.
*/
func exploreTypes() {
	// int, int8, int64, uint8, float32, float64, bool, string, byte и rune
	var intVar int = 120000
	var int8Var int8 = 24
	var int64Var int64 = 2000000000
	var uint8Var uint8 = 255
	var float32Var float32 = 13.37
	var float64Var float64 = 21212121.23
	var boolVar bool = false
	var runeVar rune = 32

	fmt.Printf("intvar type: %T\n", intVar)
	fmt.Printf("int8Var type: %T\n", int8Var)
	fmt.Printf("int64Var type: %T\n", int64Var)
	fmt.Printf("uint8Var type: %T\n", uint8Var)
	fmt.Printf("float32Var type: %T\n", float32Var)
	fmt.Printf("float64Var type: %T\n", float64Var)
	fmt.Printf("boolVar type: %T\n", boolVar)
	fmt.Printf("runeVar type: %T\n", runeVar)

	fmt.Printf("runeVar sizeof: %d\n", unsafe.Sizeof(runeVar))
	fmt.Printf("boolVar sizeof: %d\n", unsafe.Sizeof(boolVar))
	fmt.Printf("float64Var sizeof: %d\n", unsafe.Sizeof(float64Var))
	fmt.Printf("float32Var sizeof: %d\n", unsafe.Sizeof(float32Var))
	fmt.Printf("uint8Var sizeof: %d\n", unsafe.Sizeof(uint8Var))
	fmt.Printf("int64Var sizeof: %d\n", unsafe.Sizeof(int64Var))
	fmt.Printf("int8Var sizeof: %d\n", unsafe.Sizeof(int8Var))
	fmt.Printf("intvar sizeof: %d\n", unsafe.Sizeof(intVar))
}

/*
Задание №2. Конвертер температуры

Объяви переменную с температурой в градусах Цельсия. Рассчитай температуру в градусах Фаренгейта и Кельвина.
Выведи результаты с двумя знаками после точки.
*/
func temperatureConverter() {
	const temperature = 12.2

	var farenheits = temperature*9/5 + 32
	var kelvins = temperature + 273.15

	fmt.Printf("Farenheits: %0.2f\n", farenheits)
	fmt.Printf("Kelvins: %0.2f\n", kelvins)
}

/*
Задание №3. Расчёт нагрузки на сервер

Представь, что сервис получает 10 000 событий в секунду. Размер каждого события — 256 байт.
Рассчитай объём поступающих данных за секунду, минуту, час, сутки и 30 дней. Выведи значения в байтах и гигабайтах.
Самостоятельно выбери подходящие типы переменных.
*/

func calculateDataVolume() {
	const rps = 10000
	const eventSize = 256

	var sizePerSeconds uint32 = uint32(rps) * uint32(eventSize)
	var sizePerMinute uint32 = sizePerSeconds * 60
	var sizePerHour uint64 = uint64(sizePerMinute) * 60
	var sizePerDay uint64 = sizePerHour * 24
	var sizePerMonth uint64 = sizePerDay * 30

	fmt.Printf("Size per seconds: %d bytes, %f gigabytes\n", sizePerSeconds, converBytesToGigabytes(int(sizePerSeconds)))
	fmt.Printf("Size per minute: %d bytes, %f gigabytes\n", sizePerMinute, converBytesToGigabytes(int(sizePerMinute)))
	fmt.Printf("Size per hour: %d bytes, %f gigabytes\n", sizePerHour, converBytesToGigabytes(int(sizePerHour)))
	fmt.Printf("Size per day: %d bytes, %f gigabytes\n", sizePerDay, converBytesToGigabytes(int(sizePerDay)))
	fmt.Printf("Size per month: %d bytes, %f gigabytes\n", sizePerMonth, converBytesToGigabytes(int(sizePerMonth)))
}

func converBytesToGigabytes(bytes int) float64 {
	return float64(bytes) / 1_000_000
}

/*
Задание №5. Статусы фоновых задач

Используя iota, создай пять констант: Pending, Running, Completed, Failed, Cancelled.
Выведи значения каждой константы.
*/

const (
	Pending = iota
	Running
	Completed
	Failed
	Canceled
)

func printStatusValue() {
	fmt.Printf("Pending: %d\n", Pending)
	fmt.Printf("Running: %d\n", Running)
	fmt.Printf("Completed: %d\n", Completed)
	fmt.Printf("Failed: %d\n", Failed)
	fmt.Printf("Canceled: %d\n", Canceled)
}
