package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

type Logger struct {
	level  LogLevel
	output io.Writer
	prefix string
}

func main() {
	level := flag.String("level", "info", "log level")
	prefix := flag.String("prefix", "", "log prefix")
	flag.Parse()

	logger := NewLogger(parseLevel(*level), os.Stdout, *prefix)

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		logger.processLine(line)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
}

func NewLogger(level LogLevel, output io.Writer, prefix string) *Logger {
	return &Logger{
		level:  level,
		output: output,
		prefix: prefix,
	}
}

func (l *Logger) processLine(line string) {
	detectedLevel := l.detectLevel(line)

	if detectedLevel >= l.level {
		if l.prefix != "" {
			fmt.Fprintf(l.output, "[%s] %s\n", l.prefix, line)
		} else {
			fmt.Fprintln(l.output, line)
		}
	}
}

func (l *Logger) detectLevel(line string) LogLevel {
	lower := strings.ToLower(line)

	if strings.Contains(lower, "fatal") || strings.Contains(lower, "panic") {
		return FATAL
	}
	if strings.Contains(lower, "error") || strings.Contains(lower, "err") {
		return ERROR
	}
	if strings.Contains(lower, "warn") || strings.Contains(lower, "warning") {
		return WARN
	}
	if strings.Contains(lower, "info") {
		return INFO
	}
	if strings.Contains(lower, "debug") || strings.Contains(lower, "trace") {
		return DEBUG
	}

	return INFO
}

func (l *Logger) Debug(msg string) {
	if l.level <= DEBUG {
		l.write("DEBUG", msg)
	}
}

func (l *Logger) Info(msg string) {
	if l.level <= INFO {
		l.write("INFO", msg)
	}
}

func (l *Logger) Warn(msg string) {
	if l.level <= WARN {
		l.write("WARN", msg)
	}
}

func (l *Logger) Error(msg string) {
	if l.level <= ERROR {
		l.write("ERROR", msg)
	}
}

func (l *Logger) Fatal(msg string) {
	l.write("FATAL", msg)
	os.Exit(1)
}

func (l *Logger) write(level, msg string) {
	if l.prefix != "" {
		fmt.Fprintf(l.output, "[%s] [%s] %s\n", l.prefix, level, msg)
	} else {
		fmt.Fprintf(l.output, "[%s] %s\n", level, msg)
	}
}

func parseLevel(s string) LogLevel {
	switch strings.ToLower(s) {
	case "debug":
		return DEBUG
	case "info":
		return INFO
	case "warn", "warning":
		return WARN
	case "error":
		return ERROR
	case "fatal":
		return FATAL
	default:
		return INFO
	}
}
