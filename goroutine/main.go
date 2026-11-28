package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func checkURL(url string, wg *sync.WaitGroup) {
	defer wg.Done()

	client := http.Client{
		Timeout: 3 * time.Second, // কোনো সার্ভার স্লো হলে ৩ সেকেন্ড পর ছেড়ে দেবে
	}

	resp, err := client.Get(url)
	if err != nil {
		fmt.Printf("[DOWN] %s -> Error: %v\n", url, err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("[UP]   %s -> Status: %s\n", url, resp.Status)
}

func main() {
	urls := []string{
		"https://go.dev",
		"https://pkg.go.dev",
		"https://github.com",
		"https://httpstat.us/503", // ইচ্ছাকৃতভাবে একটি error/down status দেখার জন্য
	}

	var wg sync.WaitGroup
	start := time.Now()

	for _, u := range urls {
		wg.Add(1)
		go checkURL(u, &wg)
	}

	wg.Wait()
	fmt.Printf("\nসব চেক শেষ হতে সময় লেগেছে: %v\n", time.Since(start))
}
