package utils

import (
	"strings"
)

// ValidateEmail validates email format
func ValidateEmail(email string) bool {
	return strings.Contains(email, "@") && len(email) > 5
}

// ValidatePassword validates password strength
func ValidatePassword(password string) bool {
	// Minimum 8 characters
	return len(password) >= 8
}

// ValidateTrackingNumberFormat validates tracking number format
func ValidateTrackingNumberFormat(trackingNumber string) error {
	if len(trackingNumber) == 0 {
		return NewAppError(400, "Tracking number is required", "")
	}
	if len(trackingNumber) > 50 {
		return NewAppError(400, "Tracking number too long", "")
	}
	return nil
}
