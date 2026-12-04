package main

import (
	"fmt"
	"net/http"
	"sync"
)

// Stats — агрегована статистика моніторингу.
type Stats struct {
	Total     int // усього перевірено адрес
	Connected int // отримано HTTP-відповідь (будь-який статус)
	OK        int // відповідей зі статусом 200 OK
	Errors    int // мережевих помилок
}

// Add враховує один результат у статистиці.
func (s *Stats) Add(r CheckResult) {
	s.Total++
	if r.Err != nil {
		s.Errors++
		return
	}
	s.Connected++
	if r.StatusCode == http.StatusOK {
		s.OK++
	}
}

// SafeStats — статистика, захищена м'ютексом для конкурентного оновлення.
type SafeStats struct {
	mu    sync.Mutex
	stats Stats
}

// Add потокобезпечно враховує результат.
func (s *SafeStats) Add(r CheckResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stats.Add(r)
}

// Snapshot повертає копію поточної статистики.
func (s *SafeStats) Snapshot() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stats
}

// RunSequential — Рівень 1: послідовне опитування в одному потоці.
func RunSequential(c Checker, urls []string) Stats {
	var stats Stats
	for _, url := range urls {
		res := c.Check(url)
		fmt.Println(res)
		stats.Add(res)
	}
	return stats
}

// RunWithMutex — Рівень 2: горутини + WaitGroup + спільна статистика під Mutex.
func RunWithMutex(c Checker, urls []string) Stats {
	var (
		wg    sync.WaitGroup
		stats SafeStats
		outMu sync.Mutex // щоб рядки виводу не перемішувались
	)

	for _, url := range urls {
		wg.Add(1)           // збільшуємо лічильник ДО запуску горутини
		go func(u string) { // адресу передаємо аргументом — без замикання змінної циклу
			defer wg.Done()
			res := c.Check(u)

			outMu.Lock()
			fmt.Println(res)
			outMu.Unlock()

			stats.Add(res) // критична секція всередині SafeStats.Add
		}(url)
	}

	wg.Wait()
	return stats.Snapshot()
}

// RunWithChannel — Рівень 3: горутини відправляють результати в канал,
// координатор закриває канал після wg.Wait(), головний потік вичитує через range.
func RunWithChannel(c Checker, urls []string) Stats {
	var wg sync.WaitGroup
	resultsChan := make(chan CheckResult, len(urls))

	for _, url := range urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			resultsChan <- c.Check(u)
		}(url)
	}

	// Горутина-координатор: дочекатися всіх відправників і закрити канал.
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Дані належать лише головній горутині — м'ютекс не потрібен.
	var stats Stats
	for res := range resultsChan {
		fmt.Println(res)
		stats.Add(res)
	}
	return stats
}
