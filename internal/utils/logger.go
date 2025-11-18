package utils

import (
	"log"
	"os"
)

var (
	InfoLogger  = log.New(os.Stdout, "INFO: ", log.LstdFlags)
	ErrorLogger = log.New(os.Stderr, "ERROR: ", log.LstdFlags)
	DebugLogger = log.New(os.Stdout, "DEBUG: ", log.LstdFlags)
)

// LogInfo logs info messages
func LogInfo(msg string, args ...interface{}) {
	InfoLogger.Printf(msg, args...)
}

// LogError logs error messages
func LogError(msg string, args ...interface{}) {
	ErrorLogger.Printf(msg, args...)
}

// LogDebug logs debug messages
func LogDebug(msg string, args ...interface{}) {
	DebugLogger.Printf(msg, args...)
}