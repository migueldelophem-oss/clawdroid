package providers

import "testing"

func TestGeminiThoughtSignatureMetadataRoundTrips(t *testing.T) {
	want := "opaque-gemini-thought-signature"
	extra := map[string]map[string]interface{}{
		"gemini": {
			"thought_signature": want,
		},
	}

	wire := toAnyLLMExtra(extra)
	if got := wire["gemini"]["thought_signature"]; got != want {
		t.Fatalf("toAnyLLMExtra() thought_signature = %v, want %q", got, want)
	}

	internal := fromAnyLLMExtra(wire)
	if got := internal["gemini"]["thought_signature"]; got != want {
		t.Fatalf("fromAnyLLMExtra() thought_signature = %v, want %q", got, want)
	}
}

func TestConvertMessagesToAnyLLMPreservesToolCallMetadata(t *testing.T) {
	want := "opaque-gemini-thought-signature"
	messages := []Message{{
		Role: "assistant",
		ToolCalls: []ToolCall{{
			ID: "call_123",
			Function: &FunctionCall{
				Name:      "open_settings",
				Arguments: "{}",
			},
			Extra: map[string]map[string]interface{}{
				"gemini": {"thought_signature": want},
			},
		}},
	}}

	converted := convertMessagesToAnyLLM(messages)
	if len(converted) != 1 || len(converted[0].ToolCalls) != 1 {
		t.Fatalf("expected one converted assistant tool call, got %#v", converted)
	}
	if got := converted[0].ToolCalls[0].Extra["gemini"]["thought_signature"]; got != want {
		t.Fatalf("converted thought_signature = %v, want %q", got, want)
	}
}
