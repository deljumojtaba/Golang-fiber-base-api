package logger

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

var log *logrus.Logger

// Init initializes the global logger. Call once at program start.
func Init() {
	if log != nil {
		return
	}
	log = logrus.New()
	log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: time.RFC3339,
	})
	log.SetLevel(logrus.InfoLevel)
}

// Get returns the underlying logger. Init must be called first.
func Get() *logrus.Logger {
	return log
}

// Infof logs an info message using the global logger.
func Infof(format string, args ...interface{}) {
	if log == nil {
		Init()
	}
	log.Infof(format, args...)
}

// Errorf logs an error message using the global logger.
func Errorf(format string, args ...interface{}) {
	if log == nil {
		Init()
	}
	log.Errorf(format, args...)
}

// Middleware returns a Fiber middleware that logs requests using the logger.
func Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if log == nil {
			Init()
		}
		start := time.Now()
		err := c.Next()
		stop := time.Now()
		latency := stop.Sub(start)

		entry := log.WithFields(logrus.Fields{
			"method":  c.Method(),
			"path":    c.OriginalURL(),
			"status":  c.Response().StatusCode(),
			"latency": latency.String(),
			"ip":      c.IP(),
		})

		if err != nil {
			entry = entry.WithField("error", err.Error())
			entry.Error("request completed with error")
		} else {
			entry.Info("request completed")
		}

		return err
	}
}
