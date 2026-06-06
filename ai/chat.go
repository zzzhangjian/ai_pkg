package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

const (
	IntentEvaluation    = "evaluation"     // 指标评价
	IntentQueryProgress = "query_progress" // 查询进度
	IntentQueryMethod   = "query_method"   // 查询评价说明
	IntentGeneral       = "general"        // 常规问题
)

type IntentResult struct {
	Intent     string                 `json:"intent"`
	Params     map[string]interface{} `json:"params"`
	Confidence float64                `json:"confidence"`
}

func DetectIntentByLLM(userMessage string) (*IntentResult, error) {
	if openaiClient == nil {
		log.Printf("OpenAI client not configured, falling back to keyword matching")
		return nil, fmt.Errorf("OpenAI client not configured")
	}

	prompt := `
你是一个车辆评价助手，请识别用户意图。
可选意图：
- evaluation: 指标评价（用户对车辆进行评价打分）
- query_progress: 评价查询（查询评价进度、已评价/未评价/总共多少项）
- query_method: 评价说明（查询某个指标的评价方式/方法）
- general: 其他问题

返回JSON格式：{"intent":"xxx","confidence":0.9,"params":{"indicator_name":"xxx"}}
只返回JSON，不要其他内容。`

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
					Content: userMessage,
				},
			},
		},
	)
	if err != nil {
		log.Printf("LLM intent detection failed: %v, falling back to keyword matching", err)
		return nil, fmt.Errorf("LLM intent detection failed")
	}

	if len(resp.Choices) == 0 {
		log.Printf("LLM returned empty choices, falling back to keyword matching")
		return nil, fmt.Errorf("LLM returned empty choices")
	}

	content := strings.TrimSpace(resp.Choices[0].Message.Content)
	var intentResult IntentResult
	jsonContent := extractJSON(content)
	if err := json.Unmarshal([]byte(jsonContent), &intentResult); err != nil {
		log.Printf("Failed to parse LLM intent: %v, falling back to keyword matching", err)
		return nil, fmt.Errorf("Failed to parse LLM intent")
	}

	if intentResult.Intent == "" {
		intentResult.Intent = IntentGeneral
	}

	return &intentResult, nil
}

type GeneralQAResult struct {
	Answer      string `json:"answer"`
	RawResponse string `json:"raw_response"`
}

func GeneralQA(question string, indicators []IndicatorInfo) (*GeneralQAResult, error) {
	if openaiClient == nil {
		return nil, fmt.Errorf("OpenAI client not configured")
	}

	prompt := buildGeneralQAPrompt(indicators)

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
					Content: question,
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

	return &GeneralQAResult{
		Answer:      strings.TrimSpace(resp.Choices[0].Message.Content),
		RawResponse: resp.Choices[0].Message.Content,
	}, nil
}

func buildGeneralQAPrompt(indicators []IndicatorInfo) string {
	indicatorInfos := buildIndicatorPrompt(indicators)
	return fmt.Sprintf(`你是一个专业的汽车主观评价助手。请根据指标体系回答用户关于车辆评价的问题。
指标体系:
	%s

回答要求:
1. 回答简洁专业，突出重点，不能超过100字
2. 如果涉及指标评价，可以给出评价建议(要简洁,不能超过100字)
3. 如果用户问题与车辆评价无关，请引导用户回到评价话题(要简洁,不能超过20字)
4. 可以适当扩展相关知识，但不要偏离车辆评价主题(要简洁,不能超过100字)
5. 回答中不能包含指标序号,可以包含指标名称
`, indicatorInfos)
}

type EvaluationMethodResult struct {
	Success bool `json:"success"`
	Data    struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Content     string `json:"content"`
	} `json:"data"`
	RawResponse string `json:"raw_response"`
}

// SuggestEvaluationMethodWithContext 使用任务的所有指标作为上下文，生成更全面的评价说明
func SuggestEvaluationMethodWithContext(content string, allIndicators []IndicatorInfo) (*EvaluationMethodResult, error) {
	if openaiClient == nil {
		return nil, fmt.Errorf("OpenAI client not configured")
	}

	prompt := buildEvaluationMethodPromptWithContext(allIndicators)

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
					Content: content,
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

	rawContent := strings.TrimSpace(resp.Choices[0].Message.Content)
	res := &EvaluationMethodResult{}
	if err := json.Unmarshal([]byte(extractJSON(rawContent)), res); err != nil {
		log.Println("JSON unmarshal error:", err)
		return nil, err
	}
	res.RawResponse = rawContent
	return res, nil
}

// buildEvaluationMethodPromptWithContext 构建包含所有指标上下文的评价方法提示
func buildEvaluationMethodPromptWithContext(allIndicators []IndicatorInfo) string {
	// 构建所有指标的信息
	allIndicatorsInfo := buildIndicatorPrompt(allIndicators)

	return fmt.Sprintf(`
你是一个专业的汽车主观评价专家。请为以下指标提供评价方式建议:
%s

请结合整个指标体系的上下文,提供:
1. 标准的评价方法/测试方式
2. 评分标准和建议的分值范围(通常分值范围：0 ≤ 分数 ≤ 10,步长0.25分)
3. 评价时需要注意的关键点
4. 回答中不能包含指标序号
5. 若以上指标中没有用户提到的指标,请适当扩展回答(不要超过50字)

回答要简洁明了(100字以内),口语化的风格直接给出建议,重点突出该指标在整个体系中的位置和评价要点.
返回格式（强制JSON格式）
{
  "success": true,
  "data": 
    {
      "name":"对应指标名称",
      "description": "语音原文指标描述",
      "content": "评价说明"
    }
}
`, allIndicatorsInfo)
}
