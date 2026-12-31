package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: go run . <url>")
		os.Exit(1)
	}

	url := os.Args[1]
	client := &http.Client{Timeout: 10 * time.Second}

	start := time.Now()
	resp, err := client.Get(url)

	duration := time.Since(start)

	if err != nil {
		fmt.Println("down: ", err)
		os.Exit(1)
	}

	defer resp.Body.Close()

	fmt.Printf("Status : %s | Status Code: %d | Time: %v\n", resp.Status, resp.StatusCode, duration)

}
