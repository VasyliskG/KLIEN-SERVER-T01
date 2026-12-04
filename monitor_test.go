package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// fakeChecker неявно реалізує Checker — демонстрація качиної типізації.
type fakeChecker struct {
	delay time.Duration
}

func (f fakeChecker) Check(url string) CheckResult {
	time.Sleep(f.delay)
	switch url {
	case "ok":
		return CheckResult{URL: url, StatusCode: http.StatusOK, Duration: f.delay}
	case "notfound":
		return CheckResult{URL: url, StatusCode: http.StatusNotFound, Duration: f.delay}
	default:
		return CheckResult{URL: url, Duration: f.delay, Err: errors.New("no such host")}
	}
}

var testURLs = []string{"ok", "ok", "notfound", "bad"}
var want = Stats{Total: 4, Connected: 3, OK: 2, Errors: 1}

func TestRunnersProduceSameStats(t *testing.T) {
	c := fakeChecker{delay: 10 * time.Millisecond}
	runners := map[string]func(Checker, []string) Stats{
		"sequential": RunSequential,
		"mutex":      RunWithMutex,
		"channel":    RunWithChannel,
	}
	for name, run := range runners {
		if got := run(c, testURLs); got != want {
			t.Errorf("%s: got %+v, want %+v", name, got, want)
		}
	}
}

func TestConcurrentIsFaster(t *testing.T) {
	c := fakeChecker{delay: 100 * time.Millisecond}

	start := time.Now()
	RunSequential(c, testURLs)
	seq := time.Since(start)

	start = time.Now()
	RunWithChannel(c, testURLs)
	conc := time.Since(start)

	if conc*2 > seq {
		t.Errorf("concurrent %v not much faster than sequential %v", conc, seq)
	}
}

func TestHTTPChecker(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewHTTPChecker(2 * time.Second)

	if r := c.Check(srv.URL); r.Err != nil || r.StatusCode != http.StatusOK || r.Duration <= 0 {
		t.Errorf("ok: unexpected %+v", r)
	}
	if r := c.Check(srv.URL + "/missing"); r.Err != nil || r.StatusCode != http.StatusNotFound {
		t.Errorf("missing: unexpected %+v", r)
	}
	if r := c.Check("http://127.0.0.1:1"); r.Err == nil {
		t.Errorf("expected connection error, got %+v", r)
	}
}
