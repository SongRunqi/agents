package logger

import (
	"bytes"
	"strings"
	"testing"
)

func TestLevel_String(t *testing.T) {
	tests := []struct {
		name  string
		level Level
		want  string
	}{
		{"Debug", LevelDebug, "DEBUG"},
		{"Info", LevelInfo, "INFO"},
		{"Warn", LevelWarn, "WARN"},
		{"Error", LevelError, "ERROR"},
		{"Unknown negative", Level(-1), "UNKNOWN"},
		{"Unknown too high", Level(100), "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.level.String(); got != tt.want {
				t.Errorf("Level.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseLevel(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Level
	}{
		{"debug lowercase", "debug", LevelDebug},
		{"debug uppercase", "DEBUG", LevelDebug},
		{"info lowercase", "info", LevelInfo},
		{"info uppercase", "INFO", LevelInfo},
		{"warn lowercase", "warn", LevelWarn},
		{"warn uppercase", "WARN", LevelWarn},
		{"warning lowercase", "warning", LevelWarn},
		{"warning uppercase", "WARNING", LevelWarn},
		{"error lowercase", "error", LevelError},
		{"error uppercase", "ERROR", LevelError},
		{"invalid defaults to info", "invalid", LevelInfo},
		{"empty defaults to info", "", LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseLevel(tt.input); got != tt.want {
				t.Errorf("ParseLevel(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestNew(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(LevelInfo, buf)

	if logger == nil {
		t.Fatal("New() returned nil")
	}
	if logger.level != LevelInfo {
		t.Errorf("logger.level = %v, want %v", logger.level, LevelInfo)
	}
	if logger.logger == nil {
		t.Error("logger.logger is nil")
	}
	if logger.fields == nil {
		t.Error("logger.fields is nil")
	}
}

func TestLogger_Debug(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(LevelDebug, buf)

	logger.Debug("test message")

	output := buf.String()
	if !strings.Contains(output, "DEBUG") {
		t.Errorf("output doesn't contain DEBUG: %s", output)
	}
	if !strings.Contains(output, "test message") {
		t.Errorf("output doesn't contain message: %s", output)
	}
}

func TestLogger_Info(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(LevelInfo, buf)

	logger.Info("info message")

	output := buf.String()
	if !strings.Contains(output, "INFO") {
		t.Errorf("output doesn't contain INFO: %s", output)
	}
	if !strings.Contains(output, "info message") {
		t.Errorf("output doesn't contain message: %s", output)
	}
}

func TestLogger_Warn(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(LevelWarn, buf)

	logger.Warn("warning message")

	output := buf.String()
	if !strings.Contains(output, "WARN") {
		t.Errorf("output doesn't contain WARN: %s", output)
	}
	if !strings.Contains(output, "warning message") {
		t.Errorf("output doesn't contain message: %s", output)
	}
}

func TestLogger_Error(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(LevelError, buf)

	logger.Error("error message")

	output := buf.String()
	if !strings.Contains(output, "ERROR") {
		t.Errorf("output doesn't contain ERROR: %s", output)
	}
	if !strings.Contains(output, "error message") {
		t.Errorf("output doesn't contain message: %s", output)
	}
}

func TestLogger_LevelFiltering(t *testing.T) {
	tests := []struct {
		name       string
		logLevel   Level
		logMethod  string
		shouldLog  bool
	}{
		{"Debug logs when level is Debug", LevelDebug, "Debug", true},
		{"Debug doesn't log when level is Info", LevelInfo, "Debug", false},
		{"Debug doesn't log when level is Warn", LevelWarn, "Debug", false},
		{"Debug doesn't log when level is Error", LevelError, "Debug", false},
		{"Info logs when level is Debug", LevelDebug, "Info", true},
		{"Info logs when level is Info", LevelInfo, "Info", true},
		{"Info doesn't log when level is Warn", LevelWarn, "Info", false},
		{"Info doesn't log when level is Error", LevelError, "Info", false},
		{"Warn logs when level is Debug", LevelDebug, "Warn", true},
		{"Warn logs when level is Info", LevelInfo, "Warn", true},
		{"Warn logs when level is Warn", LevelWarn, "Warn", true},
		{"Warn doesn't log when level is Error", LevelError, "Warn", false},
		{"Error always logs", LevelDebug, "Error", true},
		{"Error always logs at Info", LevelInfo, "Error", true},
		{"Error always logs at Warn", LevelWarn, "Error", true},
		{"Error always logs at Error", LevelError, "Error", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			logger := New(tt.logLevel, buf)

			// Call the appropriate log method
			switch tt.logMethod {
			case "Debug":
				logger.Debug("test")
			case "Info":
				logger.Info("test")
			case "Warn":
				logger.Warn("test")
			case "Error":
				logger.Error("test")
			}

			output := buf.String()
			hasOutput := len(output) > 0

			if hasOutput != tt.shouldLog {
				t.Errorf("shouldLog = %v, but hasOutput = %v, output: %s", tt.shouldLog, hasOutput, output)
			}
		})
	}
}

func TestLogger_WithField(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(LevelInfo, buf)

	logger2 := logger.WithField("key", "value")
	logger2.Info("test message")

	output := buf.String()
	if !strings.Contains(output, "key=value") {
		t.Errorf("output doesn't contain field: %s", output)
	}
	if !strings.Contains(output, "test message") {
		t.Errorf("output doesn't contain message: %s", output)
	}
}

func TestLogger_WithFields(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(LevelInfo, buf)

	fields := map[string]interface{}{
		"key1": "value1",
		"key2": 42,
		"key3": true,
	}

	logger2 := logger.WithFields(fields)
	logger2.Info("test message")

	output := buf.String()
	if !strings.Contains(output, "key1=value1") {
		t.Errorf("output doesn't contain key1: %s", output)
	}
	if !strings.Contains(output, "key2=42") {
		t.Errorf("output doesn't contain key2: %s", output)
	}
	if !strings.Contains(output, "key3=true") {
		t.Errorf("output doesn't contain key3: %s", output)
	}
}

func TestLogger_WithField_DoesNotMutateOriginal(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(LevelInfo, buf)

	logger2 := logger.WithField("key", "value")

	// Original logger should not have the field
	logger.Info("original")
	output1 := buf.String()
	if strings.Contains(output1, "key=value") {
		t.Errorf("original logger was mutated: %s", output1)
	}

	// New logger should have the field
	buf.Reset()
	logger2.Info("new")
	output2 := buf.String()
	if !strings.Contains(output2, "key=value") {
		t.Errorf("new logger doesn't have field: %s", output2)
	}
}

func TestLogger_SetLevel(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(LevelInfo, buf)

	// Initially at Info level, Debug should not log
	logger.Debug("should not appear")
	if buf.Len() > 0 {
		t.Error("Debug message logged when it shouldn't")
	}

	// Change to Debug level
	logger.SetLevel(LevelDebug)
	logger.Debug("should appear")
	if buf.Len() == 0 {
		t.Error("Debug message not logged when it should")
	}
}

func TestLogger_GetLevel(t *testing.T) {
	logger := New(LevelWarn, &bytes.Buffer{})

	if got := logger.GetLevel(); got != LevelWarn {
		t.Errorf("GetLevel() = %v, want %v", got, LevelWarn)
	}

	logger.SetLevel(LevelDebug)
	if got := logger.GetLevel(); got != LevelDebug {
		t.Errorf("GetLevel() after SetLevel = %v, want %v", got, LevelDebug)
	}
}

func TestLogger_Formatting(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(LevelInfo, buf)

	logger.Info("formatted: %s %d", "test", 42)

	output := buf.String()
	if !strings.Contains(output, "formatted: test 42") {
		t.Errorf("formatting didn't work: %s", output)
	}
}

func TestGlobalLogger(t *testing.T) {
	// Test that global logger exists
	global := GetGlobal()
	if global == nil {
		t.Fatal("global logger is nil")
	}

	// Test SetGlobal
	buf := &bytes.Buffer{}
	newGlobal := New(LevelDebug, buf)
	SetGlobal(newGlobal)

	if GetGlobal() != newGlobal {
		t.Error("SetGlobal didn't set the global logger")
	}
}

func TestGlobalLogger_SetLevel(t *testing.T) {
	// Save original level
	originalLevel := GetLevel()
	defer SetLevel(originalLevel)

	SetLevel(LevelError)
	if GetLevel() != LevelError {
		t.Errorf("SetLevel didn't work, got %v, want %v", GetLevel(), LevelError)
	}
}

func TestGlobalLogger_ConvenienceFunctions(t *testing.T) {
	// Save original global logger
	originalGlobal := GetGlobal()
	defer SetGlobal(originalGlobal)

	// Set up a new global logger with a buffer
	buf := &bytes.Buffer{}
	newGlobal := New(LevelDebug, buf)
	SetGlobal(newGlobal)

	// Test Debug
	buf.Reset()
	Debug("debug test")
	if !strings.Contains(buf.String(), "DEBUG") || !strings.Contains(buf.String(), "debug test") {
		t.Errorf("Debug() didn't work: %s", buf.String())
	}

	// Test Info
	buf.Reset()
	Info("info test")
	if !strings.Contains(buf.String(), "INFO") || !strings.Contains(buf.String(), "info test") {
		t.Errorf("Info() didn't work: %s", buf.String())
	}

	// Test Warn
	buf.Reset()
	Warn("warn test")
	if !strings.Contains(buf.String(), "WARN") || !strings.Contains(buf.String(), "warn test") {
		t.Errorf("Warn() didn't work: %s", buf.String())
	}

	// Test Error
	buf.Reset()
	Error("error test")
	if !strings.Contains(buf.String(), "ERROR") || !strings.Contains(buf.String(), "error test") {
		t.Errorf("Error() didn't work: %s", buf.String())
	}
}

func TestGlobalLogger_WithField(t *testing.T) {
	// Save original global logger
	originalGlobal := GetGlobal()
	defer SetGlobal(originalGlobal)

	// Set up a new global logger with a buffer
	buf := &bytes.Buffer{}
	newGlobal := New(LevelInfo, buf)
	SetGlobal(newGlobal)

	logger := WithField("key", "value")
	logger.Info("test")

	output := buf.String()
	if !strings.Contains(output, "key=value") {
		t.Errorf("WithField() didn't work: %s", output)
	}
}

func TestGlobalLogger_WithFields(t *testing.T) {
	// Save original global logger
	originalGlobal := GetGlobal()
	defer SetGlobal(originalGlobal)

	// Set up a new global logger with a buffer
	buf := &bytes.Buffer{}
	newGlobal := New(LevelInfo, buf)
	SetGlobal(newGlobal)

	fields := map[string]interface{}{
		"field1": "value1",
		"field2": 123,
	}
	logger := WithFields(fields)
	logger.Info("test")

	output := buf.String()
	if !strings.Contains(output, "field1=value1") {
		t.Errorf("WithFields() didn't include field1: %s", output)
	}
	if !strings.Contains(output, "field2=123") {
		t.Errorf("WithFields() didn't include field2: %s", output)
	}
}

func TestLogger_ThreadSafety(t *testing.T) {
	// This is a basic smoke test for thread safety
	// It's not exhaustive but catches obvious issues
	buf := &bytes.Buffer{}
	logger := New(LevelInfo, buf)

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			logger.Info("message %d", id)
			logger.SetLevel(LevelDebug)
			logger.Debug("debug %d", id)
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Just verify we didn't crash and got some output
	if buf.Len() == 0 {
		t.Error("no output from concurrent logging")
	}
}
