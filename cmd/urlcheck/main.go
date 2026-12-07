// urlcheck reads URLs from a file and reports each one's HTTP status.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

type result struct {
	URL    string
	Status string
	Err    error
}

func main() {
	file := flag.String("file", "urls.txt", "file with one URL per line")
	workers := flag.Int("workers", 5, "number of concurrent workers")
	timeout := flag.Duration("timeout", 10*time.Second, "timeout for the whole run")
	sequential := flag.Bool("sequential", false, "check URLs one by one (baseline)")
	flag.Parse()

	urls, err := readURLs(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if *workers < 1 {
		fmt.Fprintln(os.Stderr, "error: -workers must be at least 1")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	start := time.Now()
	var results []result
	if *sequential {
		results = checkSequential(ctx, urls)
	} else {
		results = checkConcurrent(ctx, urls, *workers)
	}
	elapsed := time.Since(start)

	printSummary(results)
	mode := fmt.Sprintf("%d workers", *workers)
	if *sequential {
		mode = "sequential"
	}
	fmt.Printf("checked %d URLs in %v (%s)\n", len(results), elapsed.Round(time.Millisecond), mode)
}

// readURLs returns the non-empty lines of the file.
func readURLs(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var urls []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" {
			urls = append(urls, line)
		}
	}
	return urls, sc.Err()
}

// check requests one URL; the context carries the run's deadline.
func check(ctx context.Context, url string) result {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return result{URL: url, Err: err}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return result{URL: url, Err: err}
	}
	defer resp.Body.Close()
	return result{URL: url, Status: resp.Status}
}

func checkSequential(ctx context.Context, urls []string) []result {
	results := make([]result, 0, len(urls))
	for _, u := range urls {
		results = append(results, check(ctx, u))
	}
	return results
}

// checkConcurrent runs a pool of workers over a jobs channel.
func checkConcurrent(ctx context.Context, urls []string, workers int) []result {
	jobs := make(chan string)
	out := make(chan result)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				out <- check(ctx, u)
			}
		}()
	}

	go func() {
		for _, u := range urls {
			jobs <- u
		}
		close(jobs)
	}()

	// Close the results channel only after every worker has finished.
	go func() {
		wg.Wait()
		close(out)
	}()

	results := make([]result, 0, len(urls))
	for r := range out {
		results = append(results, r)
	}
	return results
}

func describe(r result) string {
	switch {
	case r.Err == nil:
		return r.Status
	case errors.Is(r.Err, context.DeadlineExceeded):
		return "timed out"
	default:
		return "error: " + r.Err.Error()
	}
}

// printSummary prints every result, sorted by URL.
func printSummary(results []result) {
	slices.SortFunc(results, func(a, b result) int { return strings.Compare(a.URL, b.URL) })
	for _, r := range results {
		fmt.Printf("%-40s %s\n", r.URL, describe(r))
	}
}
