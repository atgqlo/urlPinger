package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	urls := []string{
		"https://google.com",
		"https://github.com",
		"https://stackoverflow.com",
		"https://music.yandex.ru",
		"https://www.youtube.com",
	}

	tasks := make(chan string, len(urls))

	results := make(chan Results, len(urls))

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go worker(tasks, results, &wg)
	}

	for _, url := range urls {
		tasks <- url
	}
	close(tasks)

	go func() {
		wg.Wait()
		close(results)
	}()

	for results := range results {
		fmt.Println(results)
	}

}

type Results struct {
	url        string
	statusCode int
	totalTime  time.Duration
	err        error
}

func worker(tasks <-chan string, results chan Results, wg *sync.WaitGroup) {
	defer wg.Done()
	for url := range tasks {
		start := time.Now()
		resp, err := http.Get(url)
		if err != nil {
			results <- Results{
				url: url,
				err: err,
			}
			continue
		}
		defer resp.Body.Close()
		time := time.Since(start)
		results <- Results{
			url:        url,
			totalTime:  time,
			statusCode: resp.StatusCode,
		}
	}

}
