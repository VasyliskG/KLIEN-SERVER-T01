package main

import (
	"fmt"
	"net/http"
	"time"
)

// CheckResult зберігає результат опитування однієї адреси.
type CheckResult struct {
	URL        string        // URL-адреса ресурсу
	StatusCode int           // HTTP-статус код відповіді (0, якщо з'єднання не вдалося)
	Duration   time.Duration // тривалість виконання запиту
	Err        error         // помилка з'єднання (nil, якщо відповідь отримано)
}

// String форматує результат для виведення у термінал.
func (r CheckResult) String() string {
	if r.Err != nil {
		return fmt.Sprintf("-> %s: Помилка (%v) (час: %v)", r.URL, r.Err, r.Duration.Round(time.Millisecond))
	}
	return fmt.Sprintf("-> %s: Status %d %s (час: %v)",
		r.URL, r.StatusCode, http.StatusText(r.StatusCode), r.Duration.Round(time.Millisecond))
}

// Checker — контракт перевірки ресурсу. Будь-який тип із методом
// Check(string) CheckResult неявно задовольняє цей інтерфейс.
type Checker interface {
	Check(url string) CheckResult
}

// HTTPChecker перевіряє доступність адрес через HTTP GET.
type HTTPChecker struct {
	client *http.Client
}

// NewHTTPChecker створює перевіряльник із заданим таймаутом.
// Кожен перевіряльник має власний Transport (пул з'єднань), тому різні
// режими прогону не перевикористовують «теплі» TCP/TLS-з'єднання один одного
// і порівняння швидкодії залишається чесним.
func NewHTTPChecker(timeout time.Duration) *HTTPChecker {
	return &HTTPChecker{client: &http.Client{
		Timeout:   timeout,
		Transport: http.DefaultTransport.(*http.Transport).Clone(),
	}}
}

// Check виконує GET-запит і вимірює його тривалість.
func (c *HTTPChecker) Check(url string) CheckResult {
	start := time.Now()
	resp, err := c.client.Get(url)
	duration := time.Since(start)

	if err != nil {
		return CheckResult{URL: url, Duration: duration, Err: err}
	}
	defer resp.Body.Close()

	return CheckResult{URL: url, StatusCode: resp.StatusCode, Duration: duration}
}

// Компілятор перевіряє, що *HTTPChecker реалізує Checker.
var _ Checker = (*HTTPChecker)(nil)
