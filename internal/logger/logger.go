package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/abhaysharma3021/go-template/internal/config"
	"go.opentelemetry.io/otel/trace"
)

type Logger struct {
	slog    *slog.Logger
	logFile *os.File
	cfg     *config.Config
}

func NewLogger(cfg *config.Config) (*Logger, error) {
	logDir := cfg.Log.Directory
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log dir: %w", err)
	}

	logFile, err := createLogFile(logDir)
	if err != nil {
		return nil, err
	}

	multiWriter := io.MultiWriter(os.Stdout, &rotateWriter{
		file:      logFile,
		logDir:    logDir,
		maxSizeMB: cfg.Log.MaxSizeMB,
	})
	level := slog.LevelInfo
	switch cfg.Log.Level {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	logger := slog.New(slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{
		Level: level,
	}))

	return &Logger{
		slog:    logger,
		logFile: logFile,
		cfg:     cfg,
	}, nil
}

// createLogFile creates or opens the log file for today's date
func createLogFile(logDir string) (*os.File, error) {
	filename := filepath.Join(logDir, time.Now().Format("2006-01-02")+".log")
	return os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
}

// rotateWriter wraps the file writer to handle rotation
type rotateWriter struct {
	file      *os.File
	logDir    string
	maxSizeMB int64
}

func (rw *rotateWriter) Write(p []byte) (n int, err error) {
	info, err := rw.file.Stat()
	if err == nil && info.Size() >= rw.maxSizeMB*1024*1024 {
		rw.file.Close()
		oldName := filepath.Join(rw.logDir, time.Now().Format("2006-01-02")+".log")
		newName := filepath.Join(rw.logDir, fmt.Sprintf("%s-%s.log",
			time.Now().Format("2006-01-02"), time.Now().Format("15-04-05")))
		os.Rename(oldName, newName)
		rw.file, _ = createLogFile(rw.logDir)
	}
	return rw.file.Write(p)
}

func (l *Logger) Info(msg string, args ...any) {
	l.slog.Info(msg, args...)
}

func (l *Logger) Error(msg string, args ...any) {
	l.slog.Error(msg, args...)
}

func (l *Logger) Close() error {
	return l.logFile.Close()
}

// InjectTraceLogs adds trace context into log fields
func (l *Logger) WithTrace(ctx context.Context, msg string, args ...any) {
	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.HasTraceID() {
		args = append(args, "trace_id", spanCtx.TraceID().String(), "span_id", spanCtx.SpanID().String())
	}
	l.Info(msg, args...)
}
