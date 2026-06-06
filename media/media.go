package media

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type MediaInfo struct {
	Duration float64
	Format   string
}

func GetDuration(filePath string) (float64, error) {
	ext := filepath.Ext(filePath)
	ext = filepath.Ext(ext)
	if ext != "" {
		ext = ext[1:]
	}

	probePath, err := exec.LookPath("ffprobe")
	if err == nil {
		return getDurationWithFFprobe(probePath, filePath)
	}

	return estimateDuration(filePath, ext)
}

func getDurationWithFFprobe(probePath, filePath string) (float64, error) {
	cmd := exec.Command(probePath,
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		filePath,
	)

	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe 执行失败：%w", err)
	}

	var result struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}

	if err := json.Unmarshal(output, &result); err != nil {
		return 0, fmt.Errorf("解析 ffprobe 输出失败：%w", err)
	}

	duration, err := strconv.ParseFloat(result.Format.Duration, 64)
	if err != nil {
		return 0, fmt.Errorf("解析时长失败：%w", err)
	}

	return duration, nil
}

var bitratePatterns = map[string]float64{
	"mp3":  128.0,
	"wav":  1411.2,
	"m4a":  128.0,
	"aac":  128.0,
	"ogg":  128.0,
	"wma":  128.0,
	"flac": 800.0,
	"mp4":  2000.0,
	"avi":  1500.0,
	"mov":  2000.0,
	"mkv":  2000.0,
	"flv":  1000.0,
	"wmv":  1500.0,
	"webm": 1500.0,
}

func estimateDuration(filePath string, format string) (float64, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return 0, fmt.Errorf("获取文件信息失败：%w", err)
	}

	fileSizeKB := float64(info.Size()) / 1024

	bitrate, ok := bitratePatterns[format]
	if !ok {
		bitrate = 1000.0
	}

	duration := (fileSizeKB * 8) / bitrate

	return duration, nil
}

func FormatDuration(seconds float64) string {
	hours := int(seconds) / 3600
	minutes := (int(seconds) % 3600) / 60
	secs := int(seconds) % 60

	if hours > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, secs)
	}
	return fmt.Sprintf("%02d:%02d", minutes, secs)
}

func GetMediaInfo(filePath string) (*MediaInfo, error) {
	ext := filepath.Ext(filePath)
	ext = strings.TrimPrefix(ext, ".")

	duration, err := GetDuration(filePath)
	if err != nil {
		return nil, err
	}

	return &MediaInfo{
		Duration: duration,
		Format:   ext,
	}, nil
}

func IsVideoFile(ext string) bool {
	videoExts := map[string]bool{
		"mp4": true, "avi": true, "mov": true, "mkv": true,
		"flv": true, "wmv": true, "webm": true,
	}
	ext = strings.TrimPrefix(ext, ".")
	return videoExts[ext]
}

func IsAudioFile(ext string) bool {
	audioExts := map[string]bool{
		"mp3": true, "wav": true, "m4a": true, "aac": true,
		"ogg": true, "wma": true, "flac": true,
	}
	ext = strings.TrimPrefix(ext, ".")
	return audioExts[ext]
}

func RemoveExt(filename string) string {
	return filename[:len(filename)-len(filepath.Ext(filename))]
}

func GetExt(filename string) string {
	return filepath.Ext(filename)
}
