package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

func checkSite(client *http.Client, url string) {
	start := time.Now()
	resp, err := client.Get(url)

	duration := time.Since(start)

	if err != nil {
		fmt.Println("down: ", err)
		return
	}

	defer resp.Body.Close()

	fmt.Printf("URL: %s | Status : %s | Status Code: %d | Time: %v\n", url, resp.Status, resp.StatusCode, duration)
}

func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: pony <url> <url>")
		os.Exit(1)
	}

	client := &http.Client{Timeout: 10 * time.Second}

	var wg sync.WaitGroup

	for _, url := range os.Args[1:] {
		wg.Go(func() {
			checkSite(client, url)
		})
	}
	wg.Wait()
}
