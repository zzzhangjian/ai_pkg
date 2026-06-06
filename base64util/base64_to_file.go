package base64util

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const chunkSize = 300 * 1024 // 300KB 块大小

// Base64ToFile 将 Base64 字符串转换为文件
func Base64ToFile(base64Str, fileName string) (string, error) {
	// 去除 base64 前缀（如 data:audio/wav;base64,）
	if idx := strings.Index(base64Str, ","); idx != -1 {
		base64Str = base64Str[idx+1:]
	}

	// 确保输出目录存在
	dir := filepath.Dir(fileName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("创建目录失败: %w", err)
	}

	file, err := os.Create(fileName)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	totalLen := len(base64Str)
	processedLen := 0

	for processedLen < totalLen {
		end := min(processedLen+chunkSize, totalLen)
		chunk := base64Str[processedLen:end]

		// 确保 chunk 长度是 4 的倍数（Base64 要求）
		if len(chunk)%4 != 0 {
			padding := 4 - len(chunk)%4
			chunk += strings.Repeat("=", padding)
		}

		// 解码当前块
		bytes, err := base64.StdEncoding.DecodeString(chunk)
		if err != nil {
			// 如果分块解码失败，尝试一次性解码整个字符串
			return SaveBase64AsFile(base64Str, fileName)
		}

		// 写入文件
		_, err = file.Write(bytes)
		if err != nil {
			return "", fmt.Errorf("写入文件失败: %w", err)
		}

		processedLen = end
	}

	absPath, err := filepath.Abs(fileName)
	if err != nil {
		return fileName, nil
	}

	return absPath, nil
}

// SaveBase64AsFile 将 Base64 字符串一次性解码并保存为文件（备用方案）
func SaveBase64AsFile(base64Str, fileName string) (string, error) {
	bytes, err := base64.StdEncoding.DecodeString(base64Str)
	if err != nil {
		return "", fmt.Errorf("Base64 解码失败: %w", err)
	}

	err = os.WriteFile(fileName, bytes, 0644)
	if err != nil {
		return "", fmt.Errorf("写入文件失败: %w", err)
	}

	absPath, err := filepath.Abs(fileName)
	if err != nil {
		return fileName, nil
	}

	return absPath, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
