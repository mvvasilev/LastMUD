package log

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogLevelString(t *testing.T) {
	tests := []struct {
		level    LogLevel
		expected string
	}{
		{DBG, ColorWhite + "Debug" + ColorReset},
		{INF, ColorCyan + "Info" + ColorReset},
		{WRN, ColorYellow + "Warn" + ColorReset},
		{ERR, ColorRed + "Error" + ColorReset},
		{LogLevel(10), ColorWhite + "10" + ColorReset}, // Test unknown level
	}

	for _, test := range tests {
		result := test.level.String()
		if result != test.expected {
			t.Errorf("LogLevel(%d).String() = %q, expected %q", test.level, result, test.expected)
		}
	}
}

func TestNewLoggerWithoutFile(t *testing.T) {
	logger := NewLogger("test-", DBG, INF, "")

	if logger.fileLogger != nil {
		t.Error("Expected fileLogger to be nil when no file path is provided")
	}
	if logger.consoleLogger == nil {
		t.Error("Expected consoleLogger to be non-nil")
	}
	if logger.maxFileLevel != DBG {
		t.Errorf("Expected maxFileLevel to be %v, got %v", DBG, logger.maxFileLevel)
	}
	if logger.maxConsoleLevel != INF {
		t.Errorf("Expected maxConsoleLevel to be %v, got %v", INF, logger.maxConsoleLevel)
	}
}

func TestNewLoggerWithFile(t *testing.T) {
	// Create a temporary directory for test logs
	tempDir, err := os.MkdirTemp("", "logging_test")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	logPath := filepath.Join(tempDir, "test.log")
	logger := NewLogger("test-", INF, WRN, logPath)

	if logger.fileLogger == nil {
		t.Error("Expected fileLogger to be non-nil when file path is provided")
	}
	if logger.consoleLogger == nil {
		t.Error("Expected consoleLogger to be non-nil")
	}
	if logger.maxFileLevel != INF {
		t.Errorf("Expected maxFileLevel to be %v, got %v", INF, logger.maxFileLevel)
	}
	if logger.maxConsoleLevel != WRN {
		t.Errorf("Expected maxConsoleLevel to be %v, got %v", WRN, logger.maxConsoleLevel)
	}

	// Check if log file was created (with timestamp)
	files, err := os.ReadDir(tempDir)
	if err != nil {
		t.Fatalf("Failed to read temp directory: %v", err)
	}
	if len(files) == 0 {
		t.Error("Expected log file to be created")
	}
}

func TestLoggerMethods(t *testing.T) {
	// Redirect stdout to capture console output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Create logger with console level set to INFO
	logger := NewLogger("", INF, INF, "")

	// Test Debug (should not appear in console)
	logger.Debug("debug message")

	// Test Info (should appear)
	logger.Info("info message")

	// Test Warn (should appear)
	logger.Warn("warn message")

	// Test Error (should appear)
	logger.Error("error message")

	// Restore stdout and get captured output
	w.Close()
	os.Stdout = oldStdout
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Debug should not appear since console level is INFO
	if strings.Contains(output, "debug message") {
		t.Error("Debug message should not appear in output when console level is INFO")
	}

	// Info, Warn, and Error should appear
	if !strings.Contains(output, "info message") {
		t.Error("Info message should appear in output")
	}
	if !strings.Contains(output, "warn message") {
		t.Error("Warn message should appear in output")
	}
	if !strings.Contains(output, "error message") {
		t.Error("Error message should appear in output")
	}
}

func TestFileWriter(t *testing.T) {
	// Create a temporary file
	tempFile, err := os.CreateTemp("", "filewriter_test")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	// Create a fileWriter
	writer := createFileWriter(tempFile)

	// Write a string with ANSI color codes
	coloredText := ColorRed + "This is red" + ColorReset + " and this is normal"
	_, err = writer.Write([]byte(coloredText))
	if err != nil {
		t.Fatalf("Failed to write to fileWriter: %v", err)
	}

	// Read the file content
	tempFile.Seek(0, 0)
	content, err := io.ReadAll(tempFile)
	if err != nil {
		t.Fatalf("Failed to read temp file: %v", err)
	}

	// Check that color codes were removed
	expected := "This is red and this is normal"
	if string(content) != expected {
		t.Errorf("Expected %q, got %q", expected, string(content))
	}
}

func TestGlobalLogFunctions(t *testing.T) {
	// Save the original DefaultLogger
	originalLogger := DefaultLogger

	// Redirect stdout to capture console output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Create a new DefaultLogger with all levels enabled
	DefaultLogger = NewLogger("", DBG, DBG, "")

	// Test global functions
	Debug("global debug")
	Info("global info")
	Warn("global warn")
	Error("global error")
	Log(INF, "global log at info level")

	// Restore stdout and DefaultLogger
	w.Close()
	os.Stdout = oldStdout
	DefaultLogger = originalLogger

	// Get captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Check that all messages appear
	messages := []string{"global debug", "global info", "global warn", "global error", "global log at info level"}
	for _, msg := range messages {
		if !strings.Contains(output, msg) {
			t.Errorf("Expected output to contain %q", msg)
		}
	}
}

func TestLoggerWithInvalidFilePath(t *testing.T) {
	// Create a logger with an invalid file path (directory that doesn't exist and can't be created)
	// On most systems, /proc/invalid is a path that can't be written to
	logger := NewLogger("", DBG, DBG, "/proc/invalid/test.log")

	// The logger should still be created
	if logger == nil {
		t.Error("Expected logger to be created even with invalid file path")
	}

	// The fileLogger should be nil since the file couldn't be created
	if logger.fileLogger != nil {
		t.Error("Expected fileLogger to be nil when file path is invalid")
	}

	// The consoleLogger should still be created
	if logger.consoleLogger == nil {
		t.Error("Expected consoleLogger to be non-nil even with invalid file path")
	}

	// Verify that logging doesn't panic
	// We're not capturing output here, just making sure it doesn't crash
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Logging with invalid file path caused panic: %v", r)
			}
		}()
		logger.Info("test message")
	}()
}
