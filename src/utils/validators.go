package utils

import (
	"time"
	"errors"
)

func ValidateDateRange(startDate, endDate string) (time.Time, time.Time, error) {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("invalid start date format, expected YYYY-MM-DD")
	}
	
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("invalid end date format, expected YYYY-MM-DD")
	}
	
	if end.Before(start) {
		return time.Time{}, time.Time{}, errors.New("end date must be after start date")
	}
	
	return start, end, nil
}

func ValidateTimeFormat(timeStr string) error {
	_, err := time.Parse("15:04", timeStr)
	if err != nil {
		return errors.New("invalid time format, expected HH:MM")
	}
	return nil
}

func ValidateStatus(status string) error {
	validStatuses := map[string]bool{
		"draft":             true,
		"pending_review":    true,
		"pending_supplement": true,
		"confirmed":        true,
		"archived":         true,
		"rejected":         true,
		"active":           true,
		"inactive":         true,
		"pending":          true,
		"handled":          true,
		"completed":        true,
		"cancelled":        true,
		"recorded":         true,
	}
	
	if !validStatuses[status] {
		return errors.New("invalid status value")
	}
	return nil
}

func ValidateCode(code string) error {
	if len(code) < 2 || len(code) > 50 {
		return errors.New("code length must be between 2 and 50")
	}
	return nil
}

func ValidateName(name string) error {
	if len(name) < 2 || len(name) > 100 {
		return errors.New("name length must be between 2 and 100")
	}
	return nil
}

func ValidateCapacity(capacity int) error {
	if capacity <= 0 {
		return errors.New("capacity must be greater than 0")
	}
	if capacity > 200 {
		return errors.New("capacity must be less than 200")
	}
	return nil
}

func ValidateQueueCount(count int) error {
	if count < 0 {
		return errors.New("queue count cannot be negative")
	}
	return nil
}
