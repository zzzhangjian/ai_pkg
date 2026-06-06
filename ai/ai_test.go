package ai

import (
	"encoding/json"
	"testing"
)

func TestBuildIndicatorPrompt(t *testing.T) {
	indicators := []IndicatorInfo{
		{ID: 1, ParentID: 0, Level: 1, Code: "STEER_001", Name: "转向力", Description: "测试车辆转向力", IsLeaf: true},
		{ID: 2, ParentID: 0, Level: 1, Code: "STEER_002", Name: "驻车机动", Description: "测试驻车机动性能", IsLeaf: true},
	}

	result := buildIndicatorPrompt(indicators)

	expected := "指标ID | 指标(包含层级) | 指标说明 | \n- 1 | 转向力 | 测试车辆转向力 \n- 2 | 驻车机动 | 测试驻车机动性能 \n"
	if result != expected {
		t.Errorf("buildIndicatorPrompt() = %q, want %q", result, expected)
	}
}

func TestExtractJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "json with code block",
			input:    "```json\n{\"success\": true}\n```",
			expected: "{\"success\": true}",
		},
		{
			name:     "json without code block",
			input:    "{\"success\": true}",
			expected: "{\"success\": true}",
		},
		{
			name:     "json with triple backticks",
			input:    "```\n{\"success\": true}\n```",
			expected: "{\"success\": true}",
		},
		{
			name:     "json with leading/trailing spaces",
			input:    "   {\"success\": true}   ",
			expected: "{\"success\": true}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractJSON(tt.input)
			if result != tt.expected {
				t.Errorf("extractJSON(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestLLMResponseParsing(t *testing.T) {
	jsonStr := `{
		"success": true,
		"items": [
			{
				"indicator": "静止时转向力",
				"score": 7.25,
				"hierarchy": {
					"l1": "转向",
					"l2": "驻车机动",
					"l3": "转向力",
					"l4": "静态"
				}
			}
		]
	}`

	var resp LLMResponse
	err := json.Unmarshal([]byte(jsonStr), &resp)
	if err != nil {
		t.Fatalf("Failed to unmarshal LLMResponse: %v", err)
	}

	if !resp.Success {
		t.Error("Expected Success to be true")
	}

	if len(resp.Items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(resp.Items))
	}

	if resp.Items[0].Indicator != "静止时转向力" {
		t.Errorf("Expected indicator '静止时转向力', got %q", resp.Items[0].Indicator)
	}

	if resp.Items[0].Score != 7.25 {
		t.Errorf("Expected score 7.25, got %f", resp.Items[0].Score)
	}

	if resp.Items[0].Hierarchy["l1"] != "转向" {
		t.Errorf("Expected l1 '转向', got %q", resp.Items[0].Hierarchy["l1"])
	}
}

func TestAnalyzeVoiceTextWithoutAPI(t *testing.T) {
	indicators := []IndicatorInfo{
		{ID: 1, Code: "STEER_001", Name: "转向力", Description: "测试车辆转向力"},
	}

	_, err := AnalyzeVoiceText("静止时转向力7.25分", indicators)
	if err == nil {
		t.Error("Expected error when API key is not configured")
	}

	expectedErr := "OpenAI client not configured"
	if err.Error() != expectedErr {
		t.Errorf("Expected error %q, got %q", expectedErr, err.Error())
	}
}

func TestFindIndicatorByName(t *testing.T) {
	indicators := []IndicatorInfo{
		{ID: 1, Code: "STEER_001", Name: "转向力", Description: "测试车辆转向力"},
		{ID: 2, Code: "STEER_002", Name: "驻车机动", Description: "测试驻车机动性能"},
	}

	tests := []struct {
		name      string
		hierarchy map[string]string
		expected  string
	}{
		{
			name:      "match l3",
			hierarchy: map[string]string{"l3": "转向力", "l4": "静态"},
			expected:  "转向力",
		},
		{
			name:      "match l4 only",
			hierarchy: map[string]string{"l3": "不存在", "l4": "驻车机动"},
			expected:  "驻车机动",
		},
		{
			name:      "no match",
			hierarchy: map[string]string{"l3": "不存在的指标", "l4": "静态"},
			expected:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := findIndicatorByName(indicators, tt.hierarchy)
			if tt.expected == "" {
				if result != nil {
					t.Errorf("Expected nil, got %v", result)
				}
			} else {
				if result == nil {
					t.Error("Expected non-nil result")
				} else if result.Name != tt.expected {
					t.Errorf("Expected name %q, got %q", tt.expected, result.Name)
				}
			}
		})
	}
}

func TestItemResultWithMultipleScores(t *testing.T) {
	jsonStr := `{
		"success": true,
		"items": [
			{
				"indicator": "静止时转向力",
				"score": 7.25,
				"hierarchy": {"l1": "转向", "l2": "驻车机动", "l3": "转向力", "l4": "静态"}
			},
			{
				"indicator": "慢速行驶时转向力",
				"score": 8,
				"hierarchy": {"l1": "转向", "l2": "驻车机动", "l3": "转向力", "l4": "动态"}
			}
		]
	}`

	var resp LLMResponse
	err := json.Unmarshal([]byte(jsonStr), &resp)
	if err != nil {
		t.Fatalf("Failed to unmarshal LLMResponse: %v", err)
	}

	if len(resp.Items) != 2 {
		t.Errorf("Expected 2 items, got %d", len(resp.Items))
	}

	if resp.Items[0].Score != 7.25 {
		t.Errorf("Expected first score 7.25, got %f", resp.Items[0].Score)
	}

	if resp.Items[1].Score != 8 {
		t.Errorf("Expected second score 8, got %f", resp.Items[1].Score)
	}
}

func TestAnalyzeResultStructure(t *testing.T) {
	evaluations := []IndicatorEvaluation{
		{
			IndicatorID:   1,
			IndicatorName: "转向力",
			Score:         7.25,
			Remark:        "AI自动评分",
			Reason:        "基于语音分析自动提取",
		},
	}

	summary := "【AI分析】识别到 1 个评分项"

	result := AnalyzeResult{
		Evaluations: evaluations,
		Summary:     summary,
	}

	if len(result.Evaluations) != 1 {
		t.Errorf("Expected 1 evaluation, got %d", len(result.Evaluations))
	}

	if result.Summary != summary {
		t.Errorf("Expected summary %q, got %q", summary, result.Summary)
	}

	jsonBytes, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal AnalyzeResult: %v", err)
	}

	var unmarshaled AnalyzeResult
	err = json.Unmarshal(jsonBytes, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal AnalyzeResult: %v", err)
	}

	if len(unmarshaled.Evaluations) != 1 {
		t.Errorf("Unmarshaled result has wrong evaluation count")
	}
}
