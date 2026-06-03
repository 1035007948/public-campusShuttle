package utils

import (
	"fmt"
	"strings"
	"time"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func SuccessResponse(data interface{}) Response {
	return Response{
		Code:    200,
		Message: "success",
		Data:    data,
	}
}

func ErrorResponse(code int, message string) Response {
	return Response{
		Code:    code,
		Message: message,
	}
}

func Paginate(items interface{}, total int64, page, pageSize int) map[string]interface{} {
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}
	
	return map[string]interface{}{
		"items":      items,
		"total":      total,
		"page":       page,
		"page_size":  pageSize,
		"total_pages": totalPages,
		"has_next":   page < totalPages,
		"has_prev":   page > 1,
	}
}

func FormatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

func ParseTime(timeStr string) (time.Time, error) {
	return time.Parse("2006-01-02 15:04:05", timeStr)
}

func FormatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

func ParseDate(dateStr string) (time.Time, error) {
	return time.Parse("2006-01-02", dateStr)
}

func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func RemoveDuplicates(slice []string) []string {
	seen := make(map[string]bool)
	result := []string{}
	
	for _, item := range slice {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	
	return result
}

func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func NormalizeCode(code string) string {
	code = strings.TrimSpace(code)
	code = strings.ToUpper(code)
	return code
}

func GenerateBatchKey(entityType string, id uint) string {
	return fmt.Sprintf("%s_%d_%d", entityType, id, time.Now().Unix())
}
