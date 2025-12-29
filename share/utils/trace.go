package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// GenerateTraceID 生成追踪ID
// 格式: {timestamp}-{random_hex}
// 示例: 1703856000-a1b2c3d4e5f6
func GenerateTraceID() string {
	timestamp := time.Now().UnixMilli()
	randomBytes := make([]byte, 6)
	rand.Read(randomBytes)
	randomHex := hex.EncodeToString(randomBytes)
	return fmt.Sprintf("%d-%s", timestamp, randomHex)
}

// GenerateShortTraceID 生成短追踪ID
// 格式: {random_hex}
// 示例: a1b2c3d4e5f67890
func GenerateShortTraceID() string {
	randomBytes := make([]byte, 8)
	rand.Read(randomBytes)
	return hex.EncodeToString(randomBytes)
}
