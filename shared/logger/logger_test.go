package logger

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	logger := New()
	assert.NotNil(t, logger)
}

func TestLogger_Info(t *testing.T) {
	var buf bytes.Buffer
	l := &logger{
		infoLogger: log.New(&buf, "INFO: ", 0),
	}

	l.Info("test message")

	output := buf.String()
	assert.Contains(t, output, "INFO:")
	assert.Contains(t, output, "test message")
}

func TestLogger_Error(t *testing.T) {
	var buf bytes.Buffer
	l := &logger{
		errorLogger: log.New(&buf, "ERROR: ", 0),
	}

	l.Error("error message")

	output := buf.String()
	assert.Contains(t, output, "ERROR:")
	assert.Contains(t, output, "error message")
}

func TestLogger_Debug(t *testing.T) {
	var buf bytes.Buffer
	l := &logger{
		debugLogger: log.New(&buf, "DEBUG: ", 0),
	}

	l.Debug("debug message")

	output := buf.String()
	assert.Contains(t, output, "DEBUG:")
	assert.Contains(t, output, "debug message")
}

func TestLogger_Warn(t *testing.T) {
	var buf bytes.Buffer
	l := &logger{
		warnLogger: log.New(&buf, "WARN: ", 0),
	}

	l.Warn("warning message")

	output := buf.String()
	assert.Contains(t, output, "WARN:")
	assert.Contains(t, output, "warning message")
}

func TestLogger_WithArgs(t *testing.T) {
	var buf bytes.Buffer
	l := &logger{
		infoLogger: log.New(&buf, "INFO: ", 0),
	}

	l.Info("user %s logged in with id %d", "john", 123)

	output := buf.String()
	assert.True(t, strings.Contains(output, "user john logged in with id 123"))
}
