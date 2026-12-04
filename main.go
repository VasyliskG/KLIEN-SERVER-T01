package main

import (
	"fmt"
	"strings"
	"time"
)

var urls = []string{
	"https://go.dev",
	"https://github.com",
	"https://www.google.com",
	"https://httpbin.org/status/404",
	"https://invalid-fake-host-test.org",
}

func main() {
	const timeout = 10 * time.Second

	fmt.Println("=== HTTP URL Health Checker ===")

	fmt.Println("\n[Рівень 1. Послідовна перевірка адрес...]")
	start := time.Now()
	seqStats := RunSequential(NewHTTPChecker(timeout), urls)
	seqTime := time.Since(start)
	printReport(seqStats, seqTime)

	fmt.Println("\n[Рівень 2. Конкурентна перевірка: горутини + WaitGroup + Mutex...]")
	start = time.Now()
	mutexStats := RunWithMutex(NewHTTPChecker(timeout), urls)
	mutexTime := time.Since(start)
	printReport(mutexStats, mutexTime)

	fmt.Println("\n[Рівень 3. Конкурентна перевірка: горутини + канал...]")
	start = time.Now()
	chanStats := RunWithChannel(NewHTTPChecker(timeout), urls)
	chanTime := time.Since(start)

	line := strings.Repeat("=", 42)
	fmt.Println()
	fmt.Println(line)
	fmt.Println("ПІДСУМКОВИЙ ЗВІТ МОНІТОРИНГУ:")
	fmt.Printf("- Усього перевірено адрес: %d\n", chanStats.Total)
	fmt.Printf("- Успішних з'єднань: %d (з них 200 OK: %d)\n", chanStats.Connected, chanStats.OK)
	fmt.Printf("- Мережевих помилок: %d\n", chanStats.Errors)
	fmt.Printf("- Загальний час роботи: %v (проти %v у послідовному режимі)\n",
		chanTime.Round(time.Millisecond), seqTime.Round(time.Millisecond))
	if chanTime > 0 {
		fmt.Printf("- Прискорення: x%.2f\n", float64(seqTime)/float64(chanTime))
	}
	fmt.Println(line)
}

func printReport(s Stats, d time.Duration) {
	fmt.Printf("   Усього: %d | З'єднань: %d | 200 OK: %d | Помилок: %d | Час: %v\n",
		s.Total, s.Connected, s.OK, s.Errors, d.Round(time.Millisecond))
}
