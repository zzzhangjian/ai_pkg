package audio

import (
	"fmt"
)

type Config struct {
	DashscopeAPIKey   string
	DashscopeBaseURL  string
	DashscopeModel    string
	DashscopeTTSVoice string
	UploadDir         string
}

// defaultClient is the package-level client used by backward-compat functions.
var defaultClient *DashscopeClient

// Init initializes the audio service with the given configuration.
// This is the legacy initialization function; prefer creating a DashscopeClient directly.
func Init(c Config) {
	defaultClient = NewDashscopeClient(
		c.DashscopeAPIKey,
		c.DashscopeBaseURL,
		c.DashscopeModel,
		c.DashscopeTTSVoice,
		WithUploadDir(c.UploadDir),
	)
}

// TextToSpeech is a backward-compatible wrapper that delegates to the default client.
func TextToSpeech(text string) (*TTSResult, error) {
	if defaultClient == nil {
		return nil, fmt.Errorf("音频服务未初始化")
	}
	return defaultClient.TextToSpeech(text)
}

// TranscribeFromURL is a backward-compatible wrapper that delegates to the default client.
func TranscribeFromURL(fileLink string) (*TranscribeResult, error) {
	if defaultClient == nil {
		return nil, fmt.Errorf("音频服务未初始化")
	}
	return defaultClient.TranscribeFromURL(fileLink)
}
