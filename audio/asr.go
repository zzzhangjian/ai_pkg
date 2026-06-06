package audio

// Sentence represents a single transcribed sentence with timing info.
type Sentence struct {
	BeginTime       int     `json:"BeginTime"`
	ChannelId       int     `json:"ChannelId"`
	EmotionValue    float64 `json:"EmotionValue"`
	EndTime         int     `json:"EndTime"`
	SilenceDuration int     `json:"SilenceDuration"`
	SpeakerId       string  `json:"SpeakerId"`
	SpeechRate      int     `json:"SpeechRate"`
	Text            string  `json:"Text"`
}

// TranscribeData holds the detailed transcription result.
type TranscribeData struct {
	Sentences []Sentence `json:"Sentences"`
}

// TranscribeResult wraps the ASR task result with task metadata.
type TranscribeResult struct {
	TaskId string          `json:"task_id"`
	Status string          `json:"status"`
	Result *TranscribeData `json:"result"`
}

// GetText concatenates all transcribed sentence texts.
func (r *TranscribeResult) GetText() string {
	if r.Result == nil || r.Result.Sentences == nil {
		return "语音转写失败!"
	}
	var text string
	for _, s := range r.Result.Sentences {
		text += s.Text
	}
	return text
}

// GetDuration returns the total audio duration in milliseconds.
func (r *TranscribeResult) GetDuration() int {
	if r.Result == nil || r.Result.Sentences == nil {
		return 0
	}
	var duration int
	for _, s := range r.Result.Sentences {
		t := s.EndTime - s.BeginTime
		duration += t
	}
	return duration
}
