package utils

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"time"
)

func GenerateToken(username string) string {
	timestamp := time.Now().Unix()
	input := fmt.Sprintf("%s%d", username, timestamp)
	hash := md5.Sum([]byte(input))
	return hex.EncodeToString(hash[:])
}

func HashPassword(password string) string {
	hash := md5.Sum([]byte(password))
	return hex.EncodeToString(hash[:])
}

func VerifyPassword(password, hash string) bool {
	return HashPassword(password) == hash
}

func GenerateUniqueID() string {
	return fmt.Sprintf("%d%d", time.Now().Unix(), time.Now().Nanosecond())
}
