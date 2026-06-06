package audio

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// TTSResult holds the result of a text-to-speech conversion.
type TTSResult struct {
	AudioURL  string `json:"audio_url"`
	AudioPath string `json:"audio_path"`
	Format    string `json:"format"`
}

// saveAudioFile writes audio data to a file in the upload directory.
func saveAudioFile(audioData []byte, uploadDir string) (string, error) {
	dir := filepath.Join(uploadDir, "audio")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	filename := fmt.Sprintf("tts_%d.%s", time.Now().UnixNano(), ttsDefaultFormat)
	filePath := filepath.Join(dir, filename)

	if err := os.WriteFile(filePath, audioData, 0644); err != nil {
		return "", err
	}

	return filePath, nil
}
