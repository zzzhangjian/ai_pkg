package audio

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"time"
)

const (
	dashscopeTTSEndpoint = "/services/aigc/multimodal-generation/generation"
	dashscopeASREndpoint = "/services/aigc/audio-to-text/transcription"
	asrDefaultModel      = "paraformer-v1"
	ttsDefaultFormat     = "mp3"
	ttsDefaultSampleRate = 16000
	ttsDefaultLanguage   = "Chinese"

	defaultASRMaxWait      = 120 * time.Second
	defaultASRPollInterval = 5 * time.Second
)

// HTTPDoer is the interface for HTTP clients, enabling test mocking.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// AudioService is the public interface for audio operations.
type AudioService interface {
	TextToSpeech(text string) (*TTSResult, error)
	TranscribeFromURL(fileURL string) (*TranscribeResult, error)
}

// ASRConfig holds configuration for ASR polling behavior.
type ASRConfig struct {
	MaxWaitTime  time.Duration
	PollInterval time.Duration
}

// DashscopeClient is a client for the DashScope TTS and ASR APIs.
type DashscopeClient struct {
	apiKey     string
	baseURL    string
	model      string
	voice      string
	uploadDir  string
	httpClient HTTPDoer
	asrConfig  ASRConfig
}

// DashscopeOption configures a DashscopeClient.
type DashscopeOption func(*DashscopeClient)

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(c HTTPDoer) DashscopeOption {
	return func(cl *DashscopeClient) { cl.httpClient = c }
}

// WithASRMaxWait sets the maximum wait time for ASR polling.
func WithASRMaxWait(d time.Duration) DashscopeOption {
	return func(cl *DashscopeClient) { cl.asrConfig.MaxWaitTime = d }
}

// WithASRPollInterval sets the polling interval for ASR tasks.
func WithASRPollInterval(d time.Duration) DashscopeOption {
	return func(cl *DashscopeClient) { cl.asrConfig.PollInterval = d }
}

// WithUploadDir sets the directory for saving TTS audio files.
func WithUploadDir(dir string) DashscopeOption {
	return func(cl *DashscopeClient) { cl.uploadDir = dir }
}

// NewDashscopeClient creates a new DashscopeClient.
func NewDashscopeClient(apiKey, baseURL, model, voice string, opts ...DashscopeOption) *DashscopeClient {
	c := &DashscopeClient{
		apiKey:     apiKey,
		baseURL:    baseURL,
		model:      model,
		voice:      voice,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		asrConfig: ASRConfig{
			MaxWaitTime:  defaultASRMaxWait,
			PollInterval: defaultASRPollInterval,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// doRequest executes an HTTP request with common headers.
func (c *DashscopeClient) doRequest(ctx context.Context, method, url string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	}
	return c.httpClient.Do(req)
}

// TTSSynthesize calls the DashScope TTS API and returns raw audio bytes.
func (c *DashscopeClient) TTSSynthesize(ctx context.Context, text string) ([]byte, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("DashScope API Key 未配置")
	}

	payload := map[string]interface{}{
		"model": c.model,
		"input": map[string]interface{}{
			"text":          text,
			"voice":         c.voice,
			"language_type": ttsDefaultLanguage,
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, c.baseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("DashScope TTS API 返回错误: %d, %s", resp.StatusCode, string(bodyBytes))
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应内容失败: %w", err)
	}

	var dashResp dashscopeTTSResp
	if err := json.Unmarshal(bodyBytes, &dashResp); err != nil {
		return nil, fmt.Errorf("解析 DashScope 响应失败: %w", err)
	}

	var audioData []byte

	if dashResp.Output.Audio.Data != "" {
		audioData, err = base64.StdEncoding.DecodeString(dashResp.Output.Audio.Data)
		if err != nil {
			return nil, fmt.Errorf("解码音频数据失败: %w", err)
		}
	} else if dashResp.Output.Audio.URL != "" {
		audioResp, err := http.Get(dashResp.Output.Audio.URL)
		if err != nil {
			return nil, fmt.Errorf("下载音频文件失败: %w", err)
		}
		defer audioResp.Body.Close()

		if audioResp.StatusCode != http.StatusOK {
			io.ReadAll(audioResp.Body)
			return nil, fmt.Errorf("获取音频文件失败: %d", audioResp.StatusCode)
		}

		audioData, err = io.ReadAll(audioResp.Body)
		if err != nil {
			return nil, fmt.Errorf("读取音频文件失败: %w", err)
		}
	} else {
		return nil, fmt.Errorf("DashScope API 未返回音频数据")
	}

	return audioData, nil
}

// submitASRTask submits an ASR transcription task and returns the task ID.
func (c *DashscopeClient) submitASRTask(ctx context.Context, fileURL string) (string, error) {
	url := fmt.Sprintf("%s%s", c.baseURL, dashscopeASREndpoint)

	payload := map[string]interface{}{
		"model": asrDefaultModel,
		"input": map[string]interface{}{
			"audio_url": fileURL,
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("提交ASR任务失败: %d, %s", resp.StatusCode, string(bodyBytes))
	}

	var submitResp asrSubmitResp
	if err := json.NewDecoder(resp.Body).Decode(&submitResp); err != nil {
		return "", fmt.Errorf("解析ASR任务提交响应失败: %w", err)
	}

	return submitResp.Output.TaskID, nil
}

// pollASRResult polls for an ASR task result until success, failure, or timeout.
func (c *DashscopeClient) pollASRResult(ctx context.Context, taskID string) (*TranscribeData, error) {
	url := fmt.Sprintf("%s%s/%s", c.baseURL, dashscopeASREndpoint, taskID)

	startTime := time.Now()
	for time.Since(startTime) < c.asrConfig.MaxWaitTime {
		resp, err := c.doRequest(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}

		if resp.StatusCode != http.StatusOK {
			bodyBytes, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return nil, fmt.Errorf("获取ASR结果失败: %d, %s", resp.StatusCode, string(bodyBytes))
		}

		var resultResp asrResultResp
		if err := json.NewDecoder(resp.Body).Decode(&resultResp); err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("解析ASR结果响应失败: %w", err)
		}
		resp.Body.Close()

		if resultResp.Output.Status == "SUCCEEDED" {
			if len(resultResp.Output.Results) == 0 {
				return nil, fmt.Errorf("ASR任务成功但没有结果")
			}

			transcriptionURL := resultResp.Output.Results[0].TranscriptionURL
			if transcriptionURL == "" {
				return nil, fmt.Errorf("ASR任务成功但没有 transcription_url")
			}

			transcribeResp, err := http.Get(transcriptionURL)
			if err != nil {
				return nil, fmt.Errorf("下载转写结果失败: %w", err)
			}

			if transcribeResp.StatusCode != http.StatusOK {
				io.ReadAll(transcribeResp.Body)
				transcribeResp.Body.Close()
				return nil, fmt.Errorf("获取转写结果失败: %d", transcribeResp.StatusCode)
			}

			var transcriptionResult transcriptionJSON
			if err := json.NewDecoder(transcribeResp.Body).Decode(&transcriptionResult); err != nil {
				transcribeResp.Body.Close()
				return nil, fmt.Errorf("解析转写结果失败: %w", err)
			}
			transcribeResp.Body.Close()

			var transcribeData TranscribeData
			for _, sentence := range transcriptionResult.Sentences {
				transcribeData.Sentences = append(transcribeData.Sentences, Sentence{
					Text:      sentence.Text,
					BeginTime: sentence.StartTime,
					EndTime:   sentence.EndTime,
				})
			}

			return &transcribeData, nil

		} else if resultResp.Output.Status == "FAILED" {
			return nil, fmt.Errorf("ASR任务失败")
		}

		time.Sleep(c.asrConfig.PollInterval)
	}

	return nil, fmt.Errorf("ASR任务超时")
}

// TextToSpeech implements the AudioService interface.
func (c *DashscopeClient) TextToSpeech(text string) (*TTSResult, error) {
	if text == "" {
		return nil, fmt.Errorf("文本内容为空")
	}

	audioData, err := c.TTSSynthesize(context.Background(), text)
	if err != nil {
		return nil, fmt.Errorf("调用 TTS API 失败: %w", err)
	}

	audioPath, err := saveAudioFile(audioData, c.uploadDir)
	if err != nil {
		return nil, fmt.Errorf("保存音频文件失败: %w", err)
	}

	return &TTSResult{
		AudioURL:  "/audio/" + filepath.Base(audioPath),
		AudioPath: audioPath,
		Format:    ttsDefaultFormat,
	}, nil
}

// TranscribeFromURL implements the AudioService interface.
func (c *DashscopeClient) TranscribeFromURL(fileURL string) (*TranscribeResult, error) {
	taskID, err := c.submitASRTask(context.Background(), fileURL)
	if err != nil {
		return nil, fmt.Errorf("提交转写任务失败：%w", err)
	}

	result, err := c.pollASRResult(context.Background(), taskID)
	if err != nil {
		return nil, fmt.Errorf("获取转写结果失败：%w", err)
	}

	return &TranscribeResult{
		TaskId: taskID,
		Status: "SUCCESS",
		Result: result,
	}, nil
}
