package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/sashabaranov/go-openai"
)

type Config struct {
	APIKey  string
	BaseURL string
	Model   string
}

type IndicatorInfo struct {
	ID          uint   `json:"id"`
	ParentID    uint   `json:"parent_id"`
	Level       int    `json:"level"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsLeaf      bool   `json:"is_leaf"`
}

type ItemResult struct {
	ID        string            `json:"id"`
	Indicator string            `json:"indicator"`
	Remark    string            `json:"remark"`
	Score     float64           `json:"score"`
	Hierarchy map[string]string `json:"hierarchy"`
}

type LLMResponse struct {
	RawResponse string       `json:"raw_response"`
	Success     bool         `json:"success"`
	Items       []ItemResult `json:"items"`
}

type AnalyzeResult struct {
	Evaluations []IndicatorEvaluation `json:"evaluations"`
	Summary     string                `json:"summary"`
	AIRawData   string                `json:"ai_raw_data"`
}

type IndicatorEvaluation struct {
	IndicatorID   uint                   `json:"indicator_id"`
	IndicatorName string                 `json:"indicator_name"`
	Score         float64                `json:"score"`
	Remark        string                 `json:"remark"`
	Reason        string                 `json:"reason"`
	Hierarchy     map[string]string      `json:"hierarchy"`
	AIHierarchy   map[string]string      `json:"ai_hierarchy"`
	AIRaw         map[string]interface{} `json:"ai_raw"`
}

var (
	openaiClient *openai.Client
	openaiModel  string
)

type disableThinkingTransport struct {
	transport http.RoundTripper
}

func (d *disableThinkingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil && req.URL.Path != "" && strings.HasSuffix(req.URL.Path, "/chat/completions") {
		bodyBytes, err := io.ReadAll(req.Body)
		req.Body.Close()
		if err != nil {
			log.Printf("Failed to read request body: %v", err)
			return d.transport.RoundTrip(req)
		}

		var payload map[string]interface{}
		if err := json.Unmarshal(bodyBytes, &payload); err != nil {
			log.Printf("Failed to unmarshal request body: %v", err)
			req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			return d.transport.RoundTrip(req)
		}

		payload["enable_thinking"] = false
		newBody, err := json.Marshal(payload)
		if err != nil {
			log.Printf("Failed to marshal request body: %v", err)
			req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			return d.transport.RoundTrip(req)
		}

		req.Body = io.NopCloser(bytes.NewReader(newBody))
		req.ContentLength = int64(len(newBody))
		req.Header.Set("Content-Length", fmt.Sprintf("%d", len(newBody)))
	}
	return d.transport.RoundTrip(req)
}

func Init(cfg Config) {
	openaiModel = cfg.Model
	if openaiModel == "" {
		openaiModel = "qwen3-max-2026-01-23"
	}

	openaiConfig := openai.DefaultConfig(cfg.APIKey)
	if cfg.BaseURL != "" {
		openaiConfig.BaseURL = cfg.BaseURL
	} else {
		openaiConfig.BaseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
	}

	openaiConfig.HTTPClient = &http.Client{
		Transport: &disableThinkingTransport{
			transport: http.DefaultTransport,
		},
	}

	openaiClient = openai.NewClientWithConfig(openaiConfig)
}

func AnalyzeVoiceText(text string, indicators []IndicatorInfo) (*AnalyzeResult, error) {
	if openaiClient == nil {
		return nil, fmt.Errorf("OpenAI client not configured")
	}

	indicatorList := buildIndicatorPrompt(indicators)
	prompt := buildPrompt(indicatorList)

	resp, err := openaiClient.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: openaiModel,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: prompt,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: text,
				},
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("call LLM failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("LLM returned empty choices")
	}

	rawContent := resp.Choices[0].Message.Content
	var result LLMResponse
	jsonContent := extractJSON(rawContent)
	if err := json.Unmarshal([]byte(jsonContent), &result); err != nil {
		log.Printf("JSON unmarshal error: %v", err)
		return nil, err
	}

	evaluations := make([]IndicatorEvaluation, 0)
	for _, item := range result.Items {
		var indID uint
		if _, err := fmt.Sscanf(item.ID, "%d", &indID); err != nil {
			log.Printf("Warning: failed to parse ID '%s': %v", item.ID, err)
			continue
		}
		indName := item.Indicator
		completeHierarchy := item.Hierarchy

		if ind, filledHierarchy := findIndicatorByHierarchy(indID, indicators); ind != nil {
			indName = ind.Name
			completeHierarchy = filledHierarchy

			aiRaw := map[string]interface{}{
				"id":        item.ID,
				"indicator": item.Indicator,
				"score":     item.Score,
				"hierarchy": item.Hierarchy,
				"remark":    item.Remark,
			}

			evaluations = append(evaluations, IndicatorEvaluation{
				IndicatorID:   indID,
				IndicatorName: indName,
				Score:         item.Score,
				Remark:        item.Remark,
				Reason:        item.Remark,
				Hierarchy:     completeHierarchy,
				AIHierarchy:   item.Hierarchy,
				AIRaw:         aiRaw,
			})
		}
	}

	summary := text
	if len(evaluations) > 0 {
		summary = fmt.Sprintf("我已识别到 %d 个评分项,请继续评价", len(evaluations))
	} else {
		summary = fmt.Sprintf("未识别到任何评分项")
	}

	return &AnalyzeResult{
		Evaluations: evaluations,
		Summary:     summary,
		AIRawData:   rawContent,
	}, nil
}

func findIndicatorByName(indicators []IndicatorInfo, hierarchy map[string]string) *IndicatorInfo {
	l1 := hierarchy["l1"]
	l2 := hierarchy["l2"]
	l3 := hierarchy["l3"]
	l4 := hierarchy["l4"]
	for i := range indicators {
		if indicators[i].Name == l1 || indicators[i].Name == l2 || indicators[i].Name == l3 || indicators[i].Name == l4 {
			return &indicators[i]
		}
	}
	return nil
}

func findIndicatorByHierarchy(id uint, indicators []IndicatorInfo) (*IndicatorInfo, map[string]string) {
	for i := range indicators {
		if indicators[i].ID == id {
			return &indicators[i], buildCompleteHierarchy(&indicators[i], indicators)
		}
	}

	return nil, nil
}

func buildIndicatorPrompt(indicators []IndicatorInfo) string {
	indicatorMap := make(map[uint]IndicatorInfo)
	for _, ind := range indicators {
		indicatorMap[ind.ID] = ind
	}

	var sb strings.Builder
	sb.WriteString("指标ID | 指标(包含层级) | 指标说明 | \n")
	for _, ind := range indicators {
		if ind.IsLeaf {
			fullPath := buildIndicatorFullPath(ind, indicatorMap)
			sb.WriteString(fmt.Sprintf("- %d | %s | %s \n", ind.ID, fullPath, ind.Description))
		}
	}
	return sb.String()
}

func buildIndicatorFullPath(indicator IndicatorInfo, indicatorMap map[uint]IndicatorInfo) string {
	var path []string
	current := indicator

	for {
		path = append([]string{current.Name}, path...)
		if current.ParentID == 0 {
			break
		}
		parent, exists := indicatorMap[current.ParentID]
		if !exists {
			break
		}
		current = parent
	}

	return strings.Join(path, " , ")
}

func verifyParentChain(ind *IndicatorInfo, expectedL3, expectedL2, expectedL1 string, indicators []IndicatorInfo) bool {
	idToIndicator := make(map[uint]IndicatorInfo)
	for i := range indicators {
		idToIndicator[indicators[i].ID] = indicators[i]
	}

	if ind.Level == 3 || ind.Level == 4 {
		if expectedL3 != "" {
			parent := idToIndicator[ind.ParentID]
			if parent.Name != expectedL3 {
				return false
			}
			if expectedL2 != "" && parent.ParentID != 0 {
				grandparent := idToIndicator[parent.ParentID]
				if grandparent.Name != expectedL2 {
					return false
				}
				if expectedL1 != "" && grandparent.ParentID != 0 {
					greatGrandparent := idToIndicator[grandparent.ParentID]
					if greatGrandparent.Name != expectedL1 {
						return false
					}
				}
			}
		}
	}
	return true
}

func buildCompleteHierarchy(matched *IndicatorInfo, indicators []IndicatorInfo) map[string]string {
	result := make(map[string]string)
	visited := make(map[uint]bool)
	path := make([]*IndicatorInfo, 0)

	for curr := matched; curr != nil && !visited[curr.ID]; {
		path = append(path, curr)
		visited[curr.ID] = true
		if curr.ParentID == 0 {
			break
		}
		curr = findIndicatorByID(curr.ParentID, indicators)
	}

	for i := len(path) - 1; i >= 0; i-- {
		node := path[i]
		result[fmt.Sprintf("l%d", node.Level)] = node.Name
	}

	return result
}

func findIndicatorByID(id uint, indicators []IndicatorInfo) *IndicatorInfo {
	for i := range indicators {
		if indicators[i].ID == id {
			return &indicators[i]
		}
	}
	return nil
}

func buildPrompt(indicatorList string) string {
	systemPrompt := `
你是汽车主观评价智能匹配助手，严格执行以下规则处理语音转写文本，输出必须为标准JSON，无任何多余文字。

### 一、基础任务
从语音文本中匹配**评价指标体系最低层级（末级指标）**，提取分数、指标描述、评价补充备注，无匹配则返回空items。
	- 评价指标体系：
${INDICATORS}
### 二、核心约束规则
1. 分数强约束
   - 有效分数范围：**0 ≤ 分数 ≤ 10**，超出则此项不计入items
   - 提取类型：必须是阿拉伯数字（7.25、8.00）,保留两位小数
   - 格式：必须输出数字类型，禁止字符串
   - 评分步长: 0.25,若不是,则取最接近的(例如 6.80->6.75,6.70->6.75)

2. 层级匹配规则
   - 不固定层级，**优先匹配指标体系中最低层级（末级）**
   - 层级名称1:1复用指标体系，禁止修改、翻译、缩写
   - 相似条目优先匹配

3. 指标提取规则
   - indicator：直接提取语音中**完整指标描述**，不修改
   - 多指标分别拆分为独立items
   - 对应指标不能重复出现,每个指标(对应指标ID)只能出现一次

34. 评价备注提取规则
   - remark：提取语音中**非指标名称、非分数的主观评价描述**
   - 无补充说明则remark为空字符串
   - 示例："静止转向力7分，手感偏轻" → remark="手感偏轻"

### 三、返回格式（强制JSON格式）
{
  "success": true,
  "items": [
    {
      "id":"对应指标ID",
      "indicator": "语音原文指标描述",
      "score": 数字（0-10）,
      "hierarchy": {"l1":"","l2":"","l3":"","l4":""//对应指标名称},
      "remark": "评价补充说明（无则为空）"
    }
  ]
}

### 四、异常返回
- 无匹配指标：{"success":true,"items":[]}
- 分数超0-10：此项不纳入items
- 无分数：此项不纳入items`

	systemPrompt = strings.Replace(systemPrompt, "${INDICATORS}", indicatorList, 1)
	return systemPrompt
}

func extractJSON(content string) string {
	content = strings.TrimSpace(content)

	if strings.HasPrefix(content, "```json") {
		content = strings.TrimPrefix(content, "```json")
		content = strings.TrimSuffix(content, "```")
	} else if strings.HasPrefix(content, "```") {
		content = strings.TrimPrefix(content, "```")
		content = strings.TrimSuffix(content, "```")
	}

	content = strings.TrimSpace(content)

	return content
}
