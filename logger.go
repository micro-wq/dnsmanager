package dnsmanager

import (
	"fmt"
	"log"
)

// Logger 日志接口
type Logger interface {
	Debug(msg string, fields ...interface{})
	Info(msg string, fields ...interface{})
	Warn(msg string, fields ...interface{})
	Error(msg string, fields ...interface{})
}

// DefaultLogger 默认日志实现（使用标准log包）
type DefaultLogger struct {
	level LogLevel
}

// LogLevel 日志级别
type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// NewDefaultLogger 创建默认日志器
func NewDefaultLogger(level LogLevel) *DefaultLogger {
	return &DefaultLogger{level: level}
}

func (l *DefaultLogger) Debug(msg string, fields ...interface{}) {
	if l.level <= LogLevelDebug {
		log.Printf("[DEBUG] %s %v\n", msg, fields)
	}
}

func (l *DefaultLogger) Info(msg string, fields ...interface{}) {
	if l.level <= LogLevelInfo {
		log.Printf("[INFO] %s %v\n", msg, fields)
	}
}

func (l *DefaultLogger) Warn(msg string, fields ...interface{}) {
	if l.level <= LogLevelWarn {
		log.Printf("[WARN] %s %v\n", msg, fields)
	}
}

func (l *DefaultLogger) Error(msg string, fields ...interface{}) {
	if l.level <= LogLevelError {
		log.Printf("[ERROR] %s %v\n", msg, fields)
	}
}

// NoOpLogger 空日志实现（不输出任何日志）
type NoOpLogger struct{}

func (l *NoOpLogger) Debug(msg string, fields ...interface{}) {}
func (l *NoOpLogger) Info(msg string, fields ...interface{})  {}
func (l *NoOpLogger) Warn(msg string, fields ...interface{})  {}
func (l *NoOpLogger) Error(msg string, fields ...interface{}) {}

// ZeroLogger go-zero日志适配器
type ZeroLogger struct {
	prefix string
}

// NewZeroLogger 创建go-zero日志适配器
func NewZeroLogger(prefix string) *ZeroLogger {
	return &ZeroLogger{prefix: prefix}
}

func (l *ZeroLogger) Debug(msg string, fields ...interface{}) {
	// 可以在这里集成go-zero的logx包
	fmt.Printf("[DEBUG][%s] %s %v\n", l.prefix, msg, fields)
}

func (l *ZeroLogger) Info(msg string, fields ...interface{}) {
	fmt.Printf("[INFO][%s] %s %v\n", l.prefix, msg, fields)
}

func (l *ZeroLogger) Warn(msg string, fields ...interface{}) {
	fmt.Printf("[WARN][%s] %s %v\n", l.prefix, msg, fields)
}

func (l *ZeroLogger) Error(msg string, fields ...interface{}) {
	fmt.Printf("[ERROR][%s] %s %v\n", l.prefix, msg, fields)
}
