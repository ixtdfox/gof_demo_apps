package logx

import (
	"fmt"
	"sync"
)

// Singleton logger
type Logger struct {
	mu   sync.Mutex
	logs []string
}

var (
	instance *Logger
	once     sync.Once
)

func Get() *Logger {
	once.Do(func() { instance = &Logger{} })
	return instance
}

func (l *Logger) Add(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.logs = append(l.logs, msg)
	fmt.Println("[LOG]", msg)
}

func (l *Logger) All() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]string, len(l.logs))
	copy(out, l.logs)
	return out
}
