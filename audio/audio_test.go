package audio

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mockRoundTripper implements http.RoundTripper for testing.
type mockRoundTripper struct {
	responses []mockResponse
	callCount int
}

type mockResponse struct {
	statusCode int
	body       string
	headers    map[string]string
}

func (m *mockRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if m.callCount >= len(m.responses) {
		return nil, io.EOF
	}
	resp := m.responses[m.callCount]
	m.callCount++

	body := io.NopCloser(strings.NewReader(resp.body))
	httpResp := &http.Response{
		StatusCode: resp.statusCode,
		Body:       body,
		Header:     make(http.Header),
	}
	for k, v := range resp.headers {
		httpResp.Header.Set(k, v)
	}
	httpResp.Header.Set("Content-Type", "application/json")
	return httpResp, nil
}

func newMockClient(responses []mockResponse) *DashscopeClient {
	rt := &mockRoundTripper{responses: responses}
	return NewDashscopeClient(
		"test-api-key",
		"https://dashscope.aliyuncs.com/api/v1",
		"qwen3-tts-flash",
		"Cherry",
		WithHTTPClient(&http.Client{Transport: rt}),
	)
}

func TestNewDashscopeClient(t *testing.T) {
	client := NewDashscopeClient("key", "https://example.com", "model", "voice")
	if client.apiKey != "key" {
		t.Errorf("Expected apiKey 'key', got '%s'", client.apiKey)
	}
	if client.baseURL != "https://example.com" {
		t.Errorf("Expected baseURL 'https://example.com', got '%s'", client.baseURL)
	}
	if client.model != "model" {
		t.Errorf("Expected model 'model', got '%s'", client.model)
	}
	if client.voice != "voice" {
		t.Errorf("Expected voice 'voice', got '%s'", client.voice)
	}
}

func TestNewDashscopeClient_Options(t *testing.T) {
	client := NewDashscopeClient("key", "url", "model", "voice",
		WithUploadDir("/tmp/test"),
	)
	if client.uploadDir != "/tmp/test" {
		t.Errorf("Expected uploadDir '/tmp/test', got '%s'", client.uploadDir)
	}
}

func TestDashscopeClient_TTSSynthesize_MissingAPIKey(t *testing.T) {
	client := NewDashscopeClient("", "url", "model", "voice")
	_, err := client.TTSSynthesize(context.Background(), "test")
	if err == nil {
		t.Error("Expected error for missing API key, got nil")
	}
}

func TestDashscopeClient_TTSSynthesize_Success_Base64(t *testing.T) {
	audioBytes := []byte("fake-mp3-data")
	encoded := base64.StdEncoding.EncodeToString(audioBytes)

	respBody := dashscopeTTSResp{}
	respBody.Output.Audio.Data = encoded
	bodyBytes, _ := json.Marshal(respBody)

	client := newMockClient([]mockResponse{
		{statusCode: 200, body: string(bodyBytes)},
	})

	data, err := client.TTSSynthesize(context.Background(), "测试文本")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if string(data) != string(audioBytes) {
		t.Errorf("Expected audio data '%s', got '%s'", string(audioBytes), string(data))
	}
}

func TestDashscopeClient_TTSSynthesize_APIError(t *testing.T) {
	client := newMockClient([]mockResponse{
		{statusCode: 500, body: `{"message": "internal error"}`},
	})

	_, err := client.TTSSynthesize(context.Background(), "test")
	if err == nil {
		t.Error("Expected error for API failure, got nil")
	}
}

func TestTextToSpeech_EmptyText(t *testing.T) {
	testCfg := Config{
		DashscopeAPIKey:   "test_key",
		DashscopeBaseURL:  "https://dashscope.aliyuncs.com/api/v1",
		DashscopeModel:    "qwen3-tts-flash",
		DashscopeTTSVoice: "Cherry",
		UploadDir:         t.TempDir(),
	}
	Init(testCfg)

	_, err := TextToSpeech("")
	if err == nil {
		t.Error("Expected error when text is empty, got nil")
	}
	if !strings.Contains(err.Error(), "文本内容为空") {
		t.Errorf("Expected error message containing '文本内容为空', got '%s'", err.Error())
	}
}

func TestInit(t *testing.T) {
	testCfg := Config{
		DashscopeAPIKey:   "test_key",
		DashscopeBaseURL:  "https://test.dashscope.com/api/v1",
		DashscopeModel:    "test-model",
		DashscopeTTSVoice: "test-voice",
		UploadDir:         t.TempDir(),
	}

	Init(testCfg)

	if defaultClient == nil {
		t.Error("Expected defaultClient to be initialized, got nil")
	}
}

func TestSaveAudioFile(t *testing.T) {
	tempDir := t.TempDir()

	testData := []byte("fake audio data")

	filePath, err := saveAudioFile(testData, tempDir)
	if err != nil {
		t.Fatalf("Failed to save audio file: %v", err)
	}

	expectedDir := filepath.Join(tempDir, "audio")
	if filepath.Dir(filePath) != expectedDir {
		t.Errorf("Expected file in directory '%s', got '%s'", expectedDir, filepath.Dir(filePath))
	}

	if filepath.Ext(filePath) != ".mp3" {
		t.Errorf("Expected .mp3 file, got '%s'", filepath.Ext(filePath))
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Error("Expected file to exist, but it doesn't")
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}

	if string(content) != string(testData) {
		t.Errorf("Expected content '%s', got '%s'", string(testData), string(content))
	}
}

func TestTranscribeResult_GetText(t *testing.T) {
	result := &TranscribeResult{
		TaskId: "test-task",
		Status: "SUCCESS",
		Result: &TranscribeData{
			Sentences: []Sentence{
				{Text: "Hello ", BeginTime: 0, EndTime: 500},
				{Text: "World", BeginTime: 500, EndTime: 1000},
			},
		},
	}

	text := result.GetText()
	expected := "Hello World"
	if text != expected {
		t.Errorf("Expected text '%s', got '%s'", expected, text)
	}
}

func TestTranscribeResult_GetText_Empty(t *testing.T) {
	result := &TranscribeResult{
		TaskId: "test-task",
		Status: "FAILED",
		Result: nil,
	}

	text := result.GetText()
	if text != "语音转写失败!" {
		t.Errorf("Expected fallback text, got '%s'", text)
	}
}

func TestTranscribeResult_GetDuration(t *testing.T) {
	result := &TranscribeResult{
		TaskId: "test-task",
		Status: "SUCCESS",
		Result: &TranscribeData{
			Sentences: []Sentence{
				{BeginTime: 0, EndTime: 500},
				{BeginTime: 1000, EndTime: 1500},
			},
		},
	}

	duration := result.GetDuration()
	if duration != 1000 {
		t.Errorf("Expected duration 1000, got %d", duration)
	}
}
