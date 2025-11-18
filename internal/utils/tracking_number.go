package utils

import (
	"fmt"
	"math/rand"
	"time"
)

// GenerateTrackingNumber generates a unique tracking number
// Format: FX{YYYYMMDD}{SEQUENCE}{RANDOM}
// Example: FX20251113000001ABC
func GenerateTrackingNumber(sequence int64) string {
	now := time.Now()
	date := now.Format("20060102")
	
	// Random suffix (3 alphanumeric characters)
	randSuffix := generateRandomSuffix(3)
	
	// Format: FX + date + sequence (6 digits) + random suffix
	trackingNumber := fmt.Sprintf("FX%s%06d%s", date, sequence, randSuffix)
	return trackingNumber
}

// generateRandomSuffix generates a random alphanumeric string
func generateRandomSuffix(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// ValidateTrackingNumber validates tracking number format
func ValidateTrackingNumber(trackingNumber string) bool {
	if len(trackingNumber) != 20 {
		return false
	}
	if trackingNumber[0:2] != "FX" {
		return false
	}
	return true
}