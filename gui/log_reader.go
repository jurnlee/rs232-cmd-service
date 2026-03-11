package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// LogWatcher watches a log file for changes
type LogWatcher struct {
	ctx     context.Context
	cancel  context.CancelFunc
	file    *os.File
	running bool
}

// NewLogWatcher creates a new LogWatcher
func NewLogWatcher(ctx context.Context) *LogWatcher {
	return &LogWatcher{ctx: ctx}
}

// Start starts watching the log file
func (w *LogWatcher) Start(filePath string, onLine func(string)) {
	if w.running {
		return
	}

	ctx, cancel := context.WithCancel(w.ctx)
	w.cancel = cancel
	w.running = true

	go w.watch(ctx, filePath, onLine)
}

// Stop stops watching the log file
func (w *LogWatcher) Stop() {
	if w.cancel != nil {
		w.cancel()
	}
	if w.file != nil {
		w.file.Close()
	}
	w.running = false
}

func (w *LogWatcher) watch(ctx context.Context, filePath string, onLine func(string)) {
	defer w.Stop()

	// Wait for file to exist
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		f, err := os.Open(filePath)
		if err == nil {
			w.file = f
			break
		}
		// Use select with time.After for interruptible sleep
		select {
		case <-ctx.Done():
			return
		case <-time.After(1 * time.Second):
		}
	}

	// Seek to end
	_, _ = w.file.Seek(0, io.SeekEnd)

	reader := bufio.NewReader(w.file)

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				// Use select with time.After for interruptible sleep
				select {
				case <-ctx.Done():
					return
				case <-time.After(100 * time.Millisecond):
				}
				continue
			}
			// File might have been rotated, try to reopen
			w.file.Close()

			select {
			case <-ctx.Done():
				return
			case <-time.After(500 * time.Millisecond):
			}

			f, err := os.Open(filePath)
			if err != nil {
				select {
				case <-ctx.Done():
					return
				case <-time.After(1 * time.Second):
				}
				continue
			}
			w.file = f
			_, _ = w.file.Seek(0, io.SeekEnd)
			reader = bufio.NewReader(w.file)
			continue
		}

		line = strings.TrimRight(line, "\r\n")
		if line != "" {
			onLine(line)
		}
	}
}

// readLastLines reads the last N lines from a file
func readLastLines(filePath string, n int) ([]string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开日志文件失败: %w", err)
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return nil, err
	}

	size := stat.Size()
	if size == 0 {
		return []string{}, nil
	}

	// Read from end of file
	buf := make([]byte, min(4096, int(size)))
	lines := make([]string, 0, n)
	pos := size

	for pos > 0 && len(lines) < n {
		readSize := int64(len(buf))
		if pos < readSize {
			readSize = pos
		}
		pos -= readSize

		_, err := f.Seek(pos, io.SeekStart)
		if err != nil {
			break
		}

		_, err = io.ReadFull(f, buf[:readSize])
		if err != nil {
			break
		}

		// Find newlines in reverse
		chunk := string(buf[:readSize])
		for i := len(chunk) - 1; i >= 0 && len(lines) < n; i-- {
			if chunk[i] == '\n' {
				// This is a newline, the next part is a line
			}
		}

		// Simplified: just read all and split
	}

	// Simplified approach: read entire file if small, else use scanner
	f.Seek(0, io.SeekStart)
	scanner := bufio.NewScanner(f)
	allLines := make([]string, 0)
	for scanner.Scan() {
		allLines = append(allLines, scanner.Text())
	}

	if len(allLines) <= n {
		return allLines, nil
	}

	return allLines[len(allLines)-n:], nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}