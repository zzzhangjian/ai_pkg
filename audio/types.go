package audio

// dashscopeTTSResp is the JSON response from the DashScope TTS API.
type dashscopeTTSResp struct {
	Output struct {
		Audio struct {
			Data    string `json:"data"`
			URL     string `json:"url"`
			ID      string `json:"id"`
			Expires int64  `json:"expires_at"`
		} `json:"audio"`
		FinishReason string `json:"finish_reason"`
	} `json:"output"`
	Usage struct {
		Characters int `json:"characters"`
	} `json:"usage"`
	RequestID string `json:"request_id"`
}

// asrSubmitResp is the JSON response when submitting an ASR task.
type asrSubmitResp struct {
	StatusCode int    `json:"status_code"`
	RequestID  string `json:"request_id"`
	Output     struct {
		TaskID string `json:"task_id"`
	} `json:"output"`
}

// asrResultResp is the JSON response when polling an ASR task result.
type asrResultResp struct {
	StatusCode int    `json:"status_code"`
	RequestID  string `json:"request_id"`
	Output     struct {
		Status  string `json:"status"`
		Results []struct {
			TranscriptionURL string `json:"transcription_url"`
		} `json:"results"`
	} `json:"output"`
}

// transcriptionJSON is the detailed transcription result from the transcription URL.
type transcriptionJSON struct {
	Sentences []struct {
		Text       string  `json:"text"`
		StartTime  int     `json:"start_time"`
		EndTime    int     `json:"end_time"`
		Confidence float64 `json:"confidence"`
	} `json:"sentences"`
}
