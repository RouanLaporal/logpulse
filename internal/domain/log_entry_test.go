package domain

import (
	"testing"
	"time"
)

func TestLogLevelConstants(t *testing.T) {
	expected := "INFO"
	if LevelInfo != LogLevel(expected) {
		t.Errorf("Log level info : %s; attendu %s", LevelInfo, expected)
	}

	expected = "WARN"
	if LevelWarn != LogLevel(expected) {
		t.Errorf("Log level warn : %s; attendu %s", LevelWarn, expected)
	}

	expected = "ERROR"
	if LevelError != LogLevel(expected) {
		t.Errorf("Log level error : %s; attendu %s", LevelError, expected)
	}
}

func TestCreateLogEntry(t *testing.T) {
	expectedTimestamp := time.Date(2026, time.December, 9, 12, 00, 00, 00, time.UTC)
	expectedLevel := LevelInfo
	expectedMessage := "test"

	logEntry := LogEntry{
		Timestamp: expectedTimestamp,
		Level:     expectedLevel,
		Message:   expectedMessage,
	}

	if logEntry.Timestamp != expectedTimestamp {
		t.Errorf("timestamp : %v; expected %v", logEntry.Timestamp, expectedTimestamp)
	}

	if logEntry.Level != expectedLevel {
		t.Errorf("log level: %s; expected %s", logEntry.Level, expectedLevel)
	}

	if logEntry.Message != expectedMessage {
		t.Errorf("message : %s; expected %s", logEntry.Message, expectedMessage)
	}
}
