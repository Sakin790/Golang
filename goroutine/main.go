package main

import (
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"
)

func checkURL(url string, wg *sync.WaitGroup, logger *slog.Logger) {
	defer wg.Done()

	start := time.Now()
	client := http.Client{
		Timeout: 3 * time.Second,
	}

	resp, err := client.Get(url)
	latency := time.Since(start)

	if err != nil {
		// Error লেভেলে structured লগ প্রিন্ট
		logger.Error("Service is DOWN",
			"url", url,
			"latency", latency.String(),
			"error", err,
		)
		return
	}
	defer resp.Body.Close()

	// Info লেভেলে structured লগ প্রিন্ট
	logger.Info("Service is UP",
		"url", url,
		"status", resp.StatusCode,
		"latency", latency.String(),
	)
}

func main() {
	// ১. সুন্দর টেক্সট ফরম্যাটে লগার সেটআপ (JSON চাইলে NewJSONHandler ব্যবহার করবেন)
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	urls := []string{
		"https://go.dev",
		"https://pkg.go.dev",
		"https://github.com",
		"https://httpstat.us/503",
	}

	var wg sync.WaitGroup
	totalStart := time.Now()

	logger.Info("Starting health checks", "total_urls", len(urls))

	for _, u := range urls {
		wg.Add(1)
		go checkURL(u, &wg, logger)
	}

	wg.Wait()
	logger.Info("All checks completed", "total_duration", time.Since(totalStart).String())
}
