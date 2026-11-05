package askai

import "testing"

func TestIsChatModel(t *testing.T) {
	cases := map[string]bool{
		"gpt-4o-mini":            true,
		"claude-sonnet-5-5":      true,
		"gemini-2.5-flash":       true,
		"deepseek-chat":          true,
		"tts-1":                  false,
		"gpt-4o-mini-tts":        false,
		"whisper-1":              false,
		"gpt-4o-transcribe":      false,
		"dall-e-3":               false,
		"gpt-image-1":            false,
		"text-embedding-3-small": false,
		"omni-moderation-latest": false,
		"gpt-4o-realtime":        false,
	}
	for id, want := range cases {
		if got := IsChatModel(id); got != want {
			t.Errorf("IsChatModel(%q) = %v, want %v", id, got, want)
		}
	}
}
