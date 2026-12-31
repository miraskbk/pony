package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"charm.land/lipgloss/v2"
)

type Output struct {
	url      string
	status   string
	timeTook time.Duration
	err      error
	code     int
}

func checkSite(client *http.Client, url string) Output {
	start := time.Now()
	resp, err := client.Get(url)

	duration := time.Since(start)

	if err != nil {
		return Output{url: url, timeTook: duration, err: err}
	}

	defer resp.Body.Close()

	return Output{url: url, timeTook: duration, status: resp.Status, code: resp.StatusCode}
}

func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: pony <url> <url>")
		os.Exit(1)
	}

	client := &http.Client{Timeout: 10 * time.Second}

	results := make([]Output, len(os.Args[1:]))

	var wg sync.WaitGroup

	for i, url := range os.Args[1:] {
		wg.Go(func() {
			results[i] = checkSite(client, url)
		})
	}
	wg.Wait()

	var upVisual = lipgloss.NewStyle().Foreground(lipgloss.Color("#50FA7B"))
	var warnVisual = lipgloss.NewStyle().Foreground(lipgloss.Color("#F1FA8C"))
	var downVisual = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5555"))

	var box = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)

	var urlColumn = lipgloss.NewStyle().Width(50)
	var statusColumn = lipgloss.NewStyle().Width(20)

	text := ""

	for _, result := range results {
		if result.err != nil {
			text += fmt.Sprintln(downVisual.Render("●"), urlColumn.Render(result.url), downVisual.Render("down"))
		} else if result.code >= 400 {
			text += fmt.Sprintln(warnVisual.Render("●"), urlColumn.Render(result.url), statusColumn.Render(result.status), result.timeTook.Round(time.Millisecond))
		} else {
			text += fmt.Sprintln(upVisual.Render("●"), urlColumn.Render(result.url), statusColumn.Render(result.status), result.timeTook.Round(time.Millisecond))
		}
	}

	fmt.Println(box.Render(strings.TrimSpace(text)))
}
