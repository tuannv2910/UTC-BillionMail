package askai

import "strings"

// nonChatModelMarkers are parts of model ids that cannot answer a chat completion
// (speech, transcription, image, video, embedding and moderation models).
var nonChatModelMarkers = []string{
	"tts", "whisper", "transcribe", "dall-e", "gpt-image", "imagen", "sora",
	"embedding", "embed", "moderation", "realtime",
}

// IsChatModel reports whether a model id looks usable for chat completions.
func IsChatModel(modelId string) bool {
	id := strings.ToLower(modelId)
	for _, marker := range nonChatModelMarkers {
		if strings.Contains(id, marker) {
			return false
		}
	}
	return true
}

// ChatModels returns the enabled models that can be used for chat completions.
func ChatModels() []ModelInfo {
	all := Models("")
	chat := make([]ModelInfo, 0, len(all))
	for _, m := range all {
		if IsChatModel(m.ModelId) {
			chat = append(chat, m)
		}
	}
	return chat
}
