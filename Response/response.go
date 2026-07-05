package response

import "encoding/json"

type Response struct {
	ID     string `json:"id,omitempty"`
	Status string `json:"status"`
	Usage  Usage  `json:"usage"`

	Created     string `json:"created"`
	Updated     string `json:"updated"`
	ServiceTier string `json:"service_tier"`

	Steps  []Step `json:"steps"`
	Object string `json:"object"`
	Model  string `json:"model"`
}

type Usage struct {
	TotalTokens        int                     `json:"total_tokens"`
	TotalInputTokens   int                     `json:"total_input_tokens"`
	InputTokensByMode  []InputTokensByModality `json:"input_tokens_by_modality"`
	TotalCachedTokens  int                     `json:"total_cached_tokens"`
	TotalOutputTokens  int                     `json:"total_output_tokens"`
	TotalToolUseTokens int                     `json:"total_tool_use_tokens"`
	TotalThoughtTokens int                     `json:"total_thought_tokens"`
}

type InputTokensByModality struct {
	Modality string `json:"modality"`
	Tokens   int    `json:"tokens"`
}

type Step struct {
	ID        string `json:"id,omitempty"`
	Signature string `json:"signature,omitempty"`

	Type string `json:"type"`

	// Function call fields
	Name      string          `json:"name,omitempty"`
	Arguments json.RawMessage `json:"arguments,omitempty"`

	// Model output fields
	Content []Content `json:"content,omitempty"`
}

type Content struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

func (r Response) HasToolCalls() bool {
	return r.Status == "requires_action"
}
func (r Response) IsCompleted() bool {
	return r.Status == "completed"
}
