package fileutil

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var AllowedExtsMap = map[string][]string{
	"voice": {".wav", ".mp3", ".m4a", ".aac", ".ogg", ".wma", ".flac"},
	"video": {".mp4", ".avi", ".mov", ".mkv", ".flv", ".wmv", ".webm"},
	"image": {".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".svg"},
}

type UploadResult struct {
	File     *UploadFileInfo
	Filename string
}

type UploadFileInfo struct {
	Filename string
	FileSize int64
}

func ValidateAndSaveFile(c *gin.Context, uploadDir string, mediaType string) (*UploadFileInfo, string, error) {
	file, err := c.FormFile("file")
	if err != nil {
		return nil, "", err
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == "" {
		ext = ".aac"
	}
	userID, _ := c.Get("user_id")
	filename := fmt.Sprintf("%d_%d%s", time.Now().UnixNano(), userID.(uint), ext)
	os.MkdirAll(uploadDir, 0755)
	dst := filepath.Join(uploadDir, filename)

	if err := c.SaveUploadedFile(file, dst); err != nil {
		return nil, "", err
	}

	return &UploadFileInfo{
		Filename: file.Filename,
		FileSize: file.Size,
	}, filename, nil
}

func GetFileExt(filename string) string {
	ext := filepath.Ext(filename)
	return strings.ToLower(ext)
}

func FormatFileSize(size int64) string {
	return strconv.FormatInt(size, 10)
}
