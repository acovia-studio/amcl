package core

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Client struct {
	HTTP    *http.Client
	Config  func() Config
	DataDir string

	modsMu sync.Mutex
}

func NewClient(dataDir string, config func() Config) *Client {
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          64,
		MaxIdleConnsPerHost:   32,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
	}
	return &Client{
		HTTP:    &http.Client{Transport: transport},
		Config:  config,
		DataDir: dataDir,
	}
}

func (c *Client) mirrorURL(raw string) string {
	mirror := strings.ToLower(strings.TrimSpace(c.Config().Download.Mirror))
	if mirror == "" || mirror == DefaultDownloadMirror {
		return raw
	}
	for _, route := range mirrorRoutes[mirror] {
		if strings.HasPrefix(raw, route.prefix) {
			return route.base + strings.TrimPrefix(raw, route.prefix)
		}
	}
	return raw
}

func (c *Client) get(ctx context.Context, rawURL string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.mirrorURL(rawURL), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", userAgent)
	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		_ = response.Body.Close()
		return nil, fmt.Errorf("HTTP %d: %s", response.StatusCode, rawURL)
	}
	return response, nil
}

func (c *Client) attempts() int {
	retries := c.Config().Download.Retries
	if retries < 1 {
		return 1
	}
	return retries
}

func (c *Client) fetchJSON(ctx context.Context, rawURL, cachePath string, ttl time.Duration, force bool) ([]byte, error) {
	if !force && cachePath != "" && ttl > 0 {
		if info, err := os.Stat(cachePath); err == nil && time.Since(info.ModTime()) < ttl {
			if data, err := os.ReadFile(cachePath); err == nil && len(data) > 0 {
				return data, nil
			}
		}
	}

	var lastErr error
	attempts := c.attempts()
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * 700 * time.Millisecond):
			}
		}
		data, err := c.fetchJSONOnce(ctx, rawURL)
		if err != nil {
			lastErr = err
			continue
		}
		if cachePath != "" {
			if err := writeFileAtomic(cachePath, data, 0o644); err != nil {
				lastErr = err
				continue
			}
		}
		return data, nil
	}
	return nil, lastErr
}

func (c *Client) fetchJSONOnce(ctx context.Context, rawURL string) ([]byte, error) {
	response, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	var check any
	if err := json.Unmarshal(data, &check); err != nil {
		return nil, fmt.Errorf("invalid JSON from %s: %w", rawURL, err)
	}
	return data, nil
}

type Download struct {
	URL  string
	SHA1 string
	Size int64
}

type downloadTask struct {
	Download
	Dest string
	Skip bool
}

type Progress struct {
	Stage       string  `json:"stage"`
	Message     string  `json:"message,omitempty"`
	Done        int64   `json:"done"`
	Total       int64   `json:"total"`
	FilesDone   int     `json:"files_done"`
	FilesTotal  int     `json:"files_total"`
	BytesPerSec float64 `json:"bytes_per_sec,omitempty"`
	Percent     float64 `json:"percent"`
}

type Reporter func(Progress)

func report(reporter Reporter, progress Progress) {
	if reporter == nil {
		return
	}
	if progress.Total > 0 {
		progress.Percent = float64(progress.Done) * 100 / float64(progress.Total)
		if progress.Percent > 100 {
			progress.Percent = 100
		}
	} else if progress.FilesTotal > 0 {
		progress.Percent = float64(progress.FilesDone) * 100 / float64(progress.FilesTotal)
	}
	reporter(progress)
}

func (c *Client) downloadFile(ctx context.Context, task downloadTask, onProgress func(int64)) error {
	if task.Skip {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(task.Dest), 0o755); err != nil {
		return err
	}

	var lastErr error
	attempts := c.attempts()
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * 800 * time.Millisecond):
			}
		}
		err := c.downloadOnce(ctx, task, onProgress)
		if err == nil {
			return nil
		}
		lastErr = err
	}
	return lastErr
}

func (c *Client) downloadOnce(ctx context.Context, task downloadTask, onProgress func(int64)) error {
	response, err := c.get(ctx, task.URL)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	dir := filepath.Dir(task.Dest)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(task.Dest)+".part-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}()

	hash := sha1.New()
	writer := io.Writer(io.MultiWriter(tmp, hash))
	if onProgress != nil {
		writer = &progressWriter{writer: writer, onWrite: onProgress}
	}
	written, err := io.Copy(writer, response.Body)
	if err != nil {
		return err
	}
	if task.Size > 0 && written != task.Size {
		return fmt.Errorf("size mismatch: %s (want %d, got %d)", filepath.Base(task.Dest), task.Size, written)
	}
	if task.SHA1 != "" {
		got := hex.EncodeToString(hash.Sum(nil))
		if !strings.EqualFold(got, task.SHA1) {
			return fmt.Errorf("SHA1 mismatch: %s", filepath.Base(task.Dest))
		}
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return replaceFile(tmpName, task.Dest)
}

func fileSHA1(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha1.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func fileSHA1Matches(path, expected string) bool {
	got, err := fileSHA1(path)
	return err == nil && strings.EqualFold(got, expected)
}

func shouldSkip(task downloadTask, quick bool) bool {
	if task.Skip {
		return true
	}
	return regularFile(task.Dest, task.Size) &&
		(quick || task.SHA1 == "" || fileSHA1Matches(task.Dest, task.SHA1))
}

func (c *Client) downloadOne(ctx context.Context, download Download, dest, stage string, reporter Reporter, quick bool) error {
	return c.downloadMany(ctx, []downloadTask{{Download: download, Dest: dest}}, 1, stage, reporter, quick)
}

func (c *Client) downloadMany(ctx context.Context, tasks []downloadTask, concurrency int, stage string, reporter Reporter, quick bool) error {
	if len(tasks) == 0 {
		report(reporter, Progress{Stage: stage, Message: "up to date"})
		return nil
	}
	if concurrency <= 0 {
		concurrency = DefaultConcurrency
	}
	if concurrency > len(tasks) {
		concurrency = len(tasks)
	}

	filesTotal := len(tasks)
	for index := range tasks {
		tasks[index].Skip = shouldSkip(tasks[index], quick)
	}
	var total int64
	for index := range tasks {
		if !tasks[index].Skip && tasks[index].Size > 0 {
			total += tasks[index].Size
		}
	}

	fileBytes := make([]int64, len(tasks))
	var filesDone int64
	start := time.Now()
	var lastReport time.Time
	var reportMu sync.Mutex

	reportProgress := func(force bool) {
		reportMu.Lock()
		if !force && time.Since(lastReport) < 80*time.Millisecond {
			reportMu.Unlock()
			return
		}
		lastReport = time.Now()
		var done int64
		for index := range tasks {
			done += atomic.LoadInt64(&fileBytes[index])
		}
		elapsed := time.Since(start).Seconds()
		speed := float64(0)
		if elapsed > 0 {
			speed = float64(done) / elapsed
		}
		report(reporter, Progress{
			Stage:       stage,
			Done:        done,
			Total:       total,
			FilesDone:   int(atomic.LoadInt64(&filesDone)),
			FilesTotal:  filesTotal,
			BytesPerSec: speed,
		})
		reportMu.Unlock()
	}

	reportProgress(true)
	run := func(jobIndex int) error {
		task := tasks[jobIndex]
		if task.Skip {
			atomic.StoreInt64(&fileBytes[jobIndex], max(task.Size, 0))
			atomic.AddInt64(&filesDone, 1)
			reportProgress(true)
			return nil
		}
		err := c.downloadFile(ctx, task, func(written int64) {
			atomic.StoreInt64(&fileBytes[jobIndex], written)
			reportProgress(false)
		})
		if err != nil {
			return err
		}
		if task.Size > 0 {
			atomic.StoreInt64(&fileBytes[jobIndex], task.Size)
		}
		atomic.AddInt64(&filesDone, 1)
		reportProgress(true)
		return nil
	}

	index := int64(-1)
	errs := make(chan error, concurrency)
	var wait sync.WaitGroup
	for worker := 0; worker < concurrency; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for {
				current := int(atomic.AddInt64(&index, 1))
				if current >= len(tasks) {
					return
				}
				if err := run(current); err != nil {
					errs <- err
					return
				}
			}
		}()
	}
	wait.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			return err
		}
	}

	var finished int64
	for index := range fileBytes {
		finished += atomic.LoadInt64(&fileBytes[index])
	}
	report(reporter, Progress{
		Stage:      stage,
		Message:    "Done",
		Done:       finished,
		Total:      total,
		FilesDone:  filesTotal,
		FilesTotal: filesTotal,
		Percent:    100,
	})
	return nil
}

type progressWriter struct {
	writer  io.Writer
	onWrite func(int64)
	written int64
}

func (w *progressWriter) Write(data []byte) (int, error) {
	n, err := w.writer.Write(data)
	if n > 0 {
		w.written += int64(n)
		w.onWrite(w.written)
	}
	return n, err
}
