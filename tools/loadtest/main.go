package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type config struct {
	baseURL     string
	duration    time.Duration
	concurrency int
	timeout     time.Duration
	outputPath  string
}

type result struct {
	Method   string        `json:"method"`
	Path     string        `json:"path"`
	Status   int           `json:"status"`
	Duration time.Duration `json:"duration"`
	Err      string        `json:"error,omitempty"`
}

type summary struct {
	BaseURL       string         `json:"base_url"`
	Duration      string         `json:"duration"`
	Concurrency   int            `json:"concurrency"`
	StartedAt     time.Time      `json:"started_at"`
	FinishedAt    time.Time      `json:"finished_at"`
	TotalRequests int            `json:"total_requests"`
	Successes     int            `json:"successes"`
	Failures      int            `json:"failures"`
	RequestsPerS  float64        `json:"requests_per_second"`
	Latency       latencySummary `json:"latency"`
	StatusCodes   map[int]int    `json:"status_codes"`
	Errors        map[string]int `json:"errors,omitempty"`
}

type latencySummary struct {
	Min string `json:"min"`
	P50 string `json:"p50"`
	P95 string `json:"p95"`
	P99 string `json:"p99"`
	Max string `json:"max"`
	Avg string `json:"avg"`
}

type apiEnvelope struct {
	Data struct {
		ID string `json:"id"`
	} `json:"data"`
}

func main() {
	cfg := parseConfig()
	if err := run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func parseConfig() config {
	var cfg config
	flag.StringVar(&cfg.baseURL, "base-url", getenv("LOAD_BASE_URL", "http://localhost:8080"), "API base URL")
	flag.DurationVar(&cfg.duration, "duration", durationFromEnv("LOAD_DURATION", 30*time.Second), "load test duration")
	flag.IntVar(&cfg.concurrency, "concurrency", intFromEnv("LOAD_CONCURRENCY", 8), "number of concurrent workers")
	flag.DurationVar(&cfg.timeout, "timeout", durationFromEnv("LOAD_TIMEOUT", 5*time.Second), "request timeout")
	flag.StringVar(&cfg.outputPath, "output", getenv("LOAD_OUTPUT", ""), "optional JSON summary output path")
	flag.Parse()

	cfg.baseURL = strings.TrimRight(cfg.baseURL, "/")
	if cfg.concurrency < 1 {
		cfg.concurrency = 1
	}
	return cfg
}

func run(cfg config) error {
	client := &http.Client{Timeout: cfg.timeout}
	if err := waitForHealth(client, cfg.baseURL); err != nil {
		return err
	}

	startedAt := time.Now().UTC()
	ctx, cancel := context.WithTimeout(context.Background(), cfg.duration)
	defer cancel()

	results := make(chan result, cfg.concurrency*16)
	var sequence atomic.Uint64
	var wg sync.WaitGroup

	for workerID := 0; workerID < cfg.concurrency; workerID++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			worker(ctx, client, cfg.baseURL, id, &sequence, results)
		}(workerID)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	collected := make([]result, 0)
	for res := range results {
		collected = append(collected, res)
	}

	finishedAt := time.Now().UTC()
	report := summarize(cfg, startedAt, finishedAt, collected)
	printSummary(report)
	if cfg.outputPath != "" {
		return writeSummary(cfg.outputPath, report)
	}
	return nil
}

func worker(ctx context.Context, client *http.Client, baseURL string, workerID int, sequence *atomic.Uint64, results chan<- result) {
	random := rand.New(rand.NewSource(time.Now().UnixNano() + int64(workerID)))
	for ctx.Err() == nil {
		taskID, ok := createTask(ctx, client, baseURL, workerID, sequence.Add(1), results)
		listTasks(ctx, client, baseURL, results)
		if ok {
			getTask(ctx, client, baseURL, taskID, results)
			updateTask(ctx, client, baseURL, taskID, results)
			if random.Intn(100) < 80 {
				deleteTask(ctx, client, baseURL, taskID, results)
			}
		}
	}
}

func waitForHealth(client *http.Client, baseURL string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	var lastErr error
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("health check failed before load test started: %w", lastErr)
		case <-ticker.C:
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/healthz", nil)
			if err != nil {
				return err
			}
			resp, err := client.Do(req)
			if err != nil {
				lastErr = err
				continue
			}
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
			lastErr = fmt.Errorf("health status %d", resp.StatusCode)
		}
	}
}

func createTask(ctx context.Context, client *http.Client, baseURL string, workerID int, seq uint64, results chan<- result) (string, bool) {
	payload := map[string]string{
		"title":       fmt.Sprintf("load-task-%d-%d", workerID, seq),
		"description": "created by tools/loadtest",
		"assignee":    fmt.Sprintf("load-worker-%d", workerID),
	}
	body, _ := json.Marshal(payload)
	res, responseBody := doRequest(ctx, client, http.MethodPost, baseURL+"/tasks", bytes.NewReader(body))
	results <- res
	if res.Err != "" || res.Status != http.StatusCreated {
		return "", false
	}

	var envelope apiEnvelope
	if err := json.Unmarshal(responseBody, &envelope); err != nil || envelope.Data.ID == "" {
		return "", false
	}
	return envelope.Data.ID, true
}

func listTasks(ctx context.Context, client *http.Client, baseURL string, results chan<- result) {
	res, _ := doRequest(ctx, client, http.MethodGet, baseURL+"/tasks?page=1&page_size=20", nil)
	results <- res
}

func getTask(ctx context.Context, client *http.Client, baseURL string, taskID string, results chan<- result) {
	res, _ := doRequest(ctx, client, http.MethodGet, baseURL+"/tasks/"+taskID, nil)
	results <- res
}

func updateTask(ctx context.Context, client *http.Client, baseURL string, taskID string, results chan<- result) {
	body := strings.NewReader(`{"status":"completed"}`)
	res, _ := doRequest(ctx, client, http.MethodPatch, baseURL+"/tasks/"+taskID, body)
	results <- res
}

func deleteTask(ctx context.Context, client *http.Client, baseURL string, taskID string, results chan<- result) {
	res, _ := doRequest(ctx, client, http.MethodDelete, baseURL+"/tasks/"+taskID, nil)
	results <- res
}

func doRequest(ctx context.Context, client *http.Client, method string, url string, body io.Reader) (result, []byte) {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return result{Method: method, Path: pathOnly(url), Duration: time.Since(start), Err: err.Error()}, nil
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", fmt.Sprintf("loadtest-%d", time.Now().UnixNano()))

	resp, err := client.Do(req)
	if err != nil {
		return result{Method: method, Path: pathOnly(url), Duration: time.Since(start), Err: err.Error()}, nil
	}
	defer resp.Body.Close()
	responseBody, readErr := io.ReadAll(resp.Body)
	errText := ""
	if readErr != nil {
		errText = readErr.Error()
	}

	return result{
		Method:   method,
		Path:     pathOnly(url),
		Status:   resp.StatusCode,
		Duration: time.Since(start),
		Err:      errText,
	}, responseBody
}

func pathOnly(rawURL string) string {
	index := strings.Index(rawURL, "/tasks")
	if index >= 0 {
		return rawURL[index:]
	}
	index = strings.Index(rawURL, "/healthz")
	if index >= 0 {
		return rawURL[index:]
	}
	return rawURL
}

func summarize(cfg config, startedAt time.Time, finishedAt time.Time, results []result) summary {
	statusCodes := make(map[int]int)
	errorsByText := make(map[string]int)
	latencies := make([]time.Duration, 0, len(results))
	successes := 0
	failures := 0

	for _, res := range results {
		latencies = append(latencies, res.Duration)
		if res.Status > 0 {
			statusCodes[res.Status]++
		}
		if res.Err != "" {
			errorsByText[res.Err]++
			failures++
			continue
		}
		if res.Status >= 200 && res.Status < 400 {
			successes++
		} else {
			failures++
		}
	}

	elapsed := finishedAt.Sub(startedAt).Seconds()
	requestsPerSecond := 0.0
	if elapsed > 0 {
		requestsPerSecond = float64(len(results)) / elapsed
	}

	return summary{
		BaseURL:       cfg.baseURL,
		Duration:      cfg.duration.String(),
		Concurrency:   cfg.concurrency,
		StartedAt:     startedAt,
		FinishedAt:    finishedAt,
		TotalRequests: len(results),
		Successes:     successes,
		Failures:      failures,
		RequestsPerS:  requestsPerSecond,
		Latency:       summarizeLatency(latencies),
		StatusCodes:   statusCodes,
		Errors:        errorsByText,
	}
}

func summarizeLatency(latencies []time.Duration) latencySummary {
	if len(latencies) == 0 {
		return latencySummary{}
	}
	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	var total time.Duration
	for _, latency := range latencies {
		total += latency
	}

	return latencySummary{
		Min: latencies[0].String(),
		P50: percentile(latencies, 50).String(),
		P95: percentile(latencies, 95).String(),
		P99: percentile(latencies, 99).String(),
		Max: latencies[len(latencies)-1].String(),
		Avg: (total / time.Duration(len(latencies))).String(),
	}
}

func percentile(values []time.Duration, p int) time.Duration {
	if len(values) == 0 {
		return 0
	}
	index := (len(values)*p + 99) / 100
	if index < 1 {
		index = 1
	}
	if index > len(values) {
		index = len(values)
	}
	return values[index-1]
}

func printSummary(report summary) {
	fmt.Printf("Load test summary\\n")
	fmt.Printf("  base_url: %s\\n", report.BaseURL)
	fmt.Printf("  duration: %s\\n", report.Duration)
	fmt.Printf("  concurrency: %d\\n", report.Concurrency)
	fmt.Printf("  total_requests: %d\\n", report.TotalRequests)
	fmt.Printf("  successes: %d\\n", report.Successes)
	fmt.Printf("  failures: %d\\n", report.Failures)
	fmt.Printf("  requests_per_second: %.2f\\n", report.RequestsPerS)
	fmt.Printf("  latency p50/p95/p99: %s / %s / %s\\n", report.Latency.P50, report.Latency.P95, report.Latency.P99)
	fmt.Printf("  status_codes: %v\\n", report.StatusCodes)
	if len(report.Errors) > 0 {
		fmt.Printf("  errors: %v\\n", report.Errors)
	}
}

func writeSummary(path string, report summary) error {
	if err := os.MkdirAll(parentDir(path), 0o755); err != nil {
		return err
	}
	content, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(content, '\n'), 0o600)
}

func parentDir(path string) string {
	if index := strings.LastIndex(path, "/"); index >= 0 {
		return path[:index]
	}
	return "."
}

func getenv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func durationFromEnv(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func intFromEnv(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	var parsed int
	if _, err := fmt.Sscanf(value, "%d", &parsed); err != nil || parsed < 1 {
		return fallback
	}
	return parsed
}
