package crawler

import "time"

// Task represents a single unit of work queued in the frontier for a worker to fetch.
type Task struct {
	URL   string
	Depth int
}

// CrawlResult captures the outcome of fetching and parsing a single URL.
type CrawlResult struct {
	URL        string        `json:"url"`
	Depth      int           `json:"depth"`
	StatusCode int           `json:"status_code"`
	Title      string        `json:"title"`
	Links      []string      `json:"links"`
	Duration   time.Duration `json:"duration_ms"`
	Error      string        `json:"error,omitempty"`
}