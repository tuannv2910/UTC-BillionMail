import { instance } from '@/api'
import type { AiGenerateParams, AiReviewParams } from '@/features/AiContent/types'

/**
 * @description Enabled AI models configured under Settings > AI Model
 */
export const getAiModels = () => {
	// chat_only hides speech, image and embedding models, which cannot review or write emails
	return instance.post('/askai/supplier/models', { chat_only: true })
}

export const aiReviewContent = (params: AiReviewParams) => {
	return instance.post('/email_template/ai_review', params)
}

export const aiGenerateContent = (params: AiGenerateParams) => {
	return instance.post('/email_template/ai_generate', params)
}
