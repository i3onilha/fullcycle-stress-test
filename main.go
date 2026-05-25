package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

func main() {
	url := flag.String("url", "", "URL do serviço a ser testado")
	requests := flag.Int("requests", 0, "Número total de requisições")
	concurrency := flag.Int("concurrency", 0, "Número de chamadas simultâneas")
	flag.Parse()

	if *url == "" {
		fmt.Fprintln(os.Stderr, "erro: --url é obrigatório")
		os.Exit(1)
	}
	if *requests <= 0 {
		fmt.Fprintln(os.Stderr, "erro: --requests deve ser maior que zero")
		os.Exit(1)
	}
	if *concurrency <= 0 {
		fmt.Fprintln(os.Stderr, "erro: --concurrency deve ser maior que zero")
		os.Exit(1)
	}
	if *concurrency > *requests {
		fmt.Fprintln(os.Stderr, "erro: --concurrency não pode ser maior que --requests")
		os.Exit(1)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	statusCounts := make(map[int]int)
	var mu sync.Mutex

	jobs := make(chan struct{}, *requests)
	for i := 0; i < *requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	start := time.Now()

	var wg sync.WaitGroup
	for w := 0; w < *concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				status := doRequest(client, *url)
				mu.Lock()
				statusCounts[status]++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	elapsed := time.Since(start)

	printReport(elapsed, *requests, statusCounts)
}

func doRequest(client *http.Client, url string) int {
	resp, err := client.Get(url)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

func printReport(elapsed time.Duration, total int, statusCounts map[int]int) {
	var ok200 int
	others := make(map[int]int)

	for status, count := range statusCounts {
		if status == http.StatusOK {
			ok200 = count
		} else {
			others[status] = count
		}
	}

	fmt.Printf("Tempo total: %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("Requests realizados: %d\n", total)
	fmt.Printf("Requests com status 200: %d\n", ok200)

	if len(others) == 0 {
		return
	}

	keys := make([]int, 0, len(others))
	for status := range others {
		keys = append(keys, status)
	}
	sort.Ints(keys)

	fmt.Println("Distribuição de outros status:")
	for _, status := range keys {
		fmt.Printf("  %s: %d\n", statusLabel(status), others[status])
	}
}

func statusLabel(status int) string {
	if status == 0 {
		return "erro de rede/timeout"
	}
	return fmt.Sprintf("HTTP %d", status)
}
