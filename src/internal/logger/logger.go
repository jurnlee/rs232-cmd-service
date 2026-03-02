package logger

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	once    sync.Once
	initErr error
)

func Init(path string) error {
	once.Do(func() {
		w, err := newDailyFileWriter(path, 7)
		if err != nil {
			initErr = err
			return
		}
		log.SetOutput(w)
		log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	})
	return initErr
}

type dailyFileWriter struct {
	dir        string
	baseName   string
	ext        string
	retainDays int

	mu          sync.Mutex
	currentDate string
	file        *os.File
}

func newDailyFileWriter(path string, retainDays int) (*dailyFileWriter, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create log dir failed: %w", err)
	}

	base := filepath.Base(path)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	if name == "" {
		name = "service"
	}
	if ext == "" {
		ext = ".log"
	}
	if retainDays <= 0 {
		retainDays = 7
	}

	w := &dailyFileWriter{
		dir:        dir,
		baseName:   name,
		ext:        ext,
		retainDays: retainDays,
	}
	if err := w.rotate(time.Now()); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *dailyFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	today := time.Now().Format("2006-01-02")
	if w.file == nil || w.currentDate != today {
		if err := w.rotate(time.Now()); err != nil {
			return 0, err
		}
	}
	return w.file.Write(p)
}

func (w *dailyFileWriter) rotate(now time.Time) error {
	date := now.Format("2006-01-02")
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}

	path := filepath.Join(w.dir, fmt.Sprintf("%s-%s%s", w.baseName, date, w.ext))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("open log file failed: %w", err)
	}
	w.file = f
	w.currentDate = date
	w.cleanupOld(now)
	return nil
}

func (w *dailyFileWriter) cleanupOld(now time.Time) {
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return
	}

	cutoff := now.AddDate(0, 0, -(w.retainDays - 1)).Format("2006-01-02")
	prefix := w.baseName + "-"

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, w.ext) {
			continue
		}
		datePart := strings.TrimSuffix(strings.TrimPrefix(name, prefix), w.ext)
		if len(datePart) != len("2006-01-02") {
			continue
		}
		if datePart < cutoff {
			_ = os.Remove(filepath.Join(w.dir, name))
		}
	}
}
