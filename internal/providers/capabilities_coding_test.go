package providers

import "testing"

func TestIsCodingModel(t *testing.T) {
	tests := []struct {
		model string
		want  bool
	}{
		{"north-mini-code", true},
		{"gpt-5-codex", true},
		{"qwen3-coder", true},
		{"codestral-latest", true},
		{"codellama-70b", true},
		{"vendor/qwen3-coder", true},
		{"qwen3-coder(high)", true},
		{"gpt-4o", false},
		{"llama-decode", false},
		{"deepseek-reasoner", false},
		{"encoder-xl", false},
		{"north-mini-code-1017:flex", true},
	}
	for _, tt := range tests {
		t.Run(tt.model, func(t *testing.T) {
			if got := IsCodingModel(tt.model); got != tt.want {
				t.Errorf("IsCodingModel(%q) = %v, want %v", tt.model, got, tt.want)
			}
		})
	}
}
