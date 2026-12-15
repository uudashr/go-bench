package bench_test

import (
	"io"
	"testing"
	"time"

	"log/slog"

	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	gokitlog "github.com/go-kit/log"
	"github.com/go-kit/log/level"
)

func BenchmarkLog_LogrusDebugLevel(b *testing.B) {
	logger := setupLogrusLogger()

	for b.Loop() {
		logger.WithFields(logrus.Fields{
			"name": "Nuruddin Ashr",
		}).Info("Hello, World!")

		logger.WithFields(logrus.Fields{
			"name": "Nuruddin Ashr",
		}).Debug("Hello, World!")
	}
}
func BenchmarkLog_LogrusInfoLevel(b *testing.B) {
	logger := setupLogrusLogger()
	logger.SetLevel(logrus.InfoLevel)

	for b.Loop() {
		logger.WithFields(logrus.Fields{
			"name": "Nuruddin Ashr",
		}).Info("Hello, World!")

		logger.WithFields(logrus.Fields{
			"name": "Nuruddin Ashr",
		}).Debug("Hello, World!")
	}
}

func BenchmarkLog_GokitDebugLevel(b *testing.B) {
	logger := setupGokitLogger()

	for b.Loop() {
		level.Info(logger).Log(
			"msg", "Hello, World!",
			"name", "Nuruddin Ashr",
		)

		level.Debug(logger).Log(
			"msg", "Hello, World!",
			"name", "Nuruddin Ashr",
		)
	}
}

func BenchmarkLog_GokitInfoLevel(b *testing.B) {
	logger := setupGokitLogger()

	logger = level.NewFilter(logger, level.AllowInfo())

	for b.Loop() {
		level.Info(logger).Log(
			"msg", "Hello, World!",
			"name", "Nuruddin Ashr",
		)

		level.Debug(logger).Log(
			"msg", "Hello, World!",
			"name", "Nuruddin Ashr",
		)
	}
}

func BenchmarkLog_SlogDebugLevel(b *testing.B) {
	logger := setupSlogLogger(&slog.HandlerOptions{Level: slog.LevelDebug})

	for b.Loop() {
		logger.Info("Hello, World!", slog.String("name", "Nuruddin Ashr"))
		logger.Debug("Hello, World!", slog.String("name", "Nuruddin Ashr"))
	}
}

func BenchmarkLog_SlogInfoLevel(b *testing.B) {
	logger := setupSlogLogger(&slog.HandlerOptions{Level: slog.LevelInfo})

	for b.Loop() {
		logger.Info("Hello, World!", slog.String("name", "Nuruddin Ashr"))
		logger.Debug("Hello, World!", slog.String("name", "Nuruddin Ashr"))
	}
}

func BenchmarkLog_ZapDebugLevel(b *testing.B) {
	logger := setupZapLogger(zap.DebugLevel)

	for b.Loop() {
		logger.Info("Hello, World!", zap.String("name", "Nuruddin Ashr"))
		logger.Debug("Hello, World!", zap.String("name", "Nuruddin Ashr"))
		// logger.Sync()
	}
}

func BenchmarkLog_ZapInfoLevel(b *testing.B) {
	logger := setupZapLogger(zap.InfoLevel)

	for b.Loop() {
		logger.Info("Hello, World!", zap.String("name", "Nuruddin Ashr"))
		logger.Debug("Hello, World!", zap.String("name", "Nuruddin Ashr"))
		// logger.Sync()
	}
}

func setupLogrusLogger() *logrus.Logger {
	logger := logrus.New()
	logger.SetOutput(io.Discard)
	logger.SetLevel(logrus.DebugLevel)
	logger.SetFormatter(&logrus.JSONFormatter{})

	return logger
}

func setupGokitLogger() gokitlog.Logger {
	logger := gokitlog.NewJSONLogger(io.Discard)
	logger = gokitlog.With(logger, "time", gokitlog.TimestampFormat(time.Now, time.RFC3339))
	return logger
}

func setupSlogLogger(opts *slog.HandlerOptions) *slog.Logger {
	handler := slog.NewJSONHandler(io.Discard, opts)
	logger := slog.New(handler)
	return logger
}

func setupZapLogger(level zapcore.Level) *zap.Logger {
	ec := zap.NewProductionEncoderConfig()
	ec.EncodeTime = zapcore.ISO8601TimeEncoder

	jsonEncoder := zapcore.NewJSONEncoder(ec)
	core := zapcore.NewTee(
		zapcore.NewCore(jsonEncoder, zapcore.AddSync(io.Discard), level),
	)

	logger := zap.New(core)
	return logger
}
