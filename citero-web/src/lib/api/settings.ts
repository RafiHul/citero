import type { LLMSettingsResponse, UpsertLLMSettingsInput } from '#lib/types/index.js';
import { apiRequest } from './client.js';

export function getLLMSettingsApi(): Promise<LLMSettingsResponse> {
	return apiRequest<LLMSettingsResponse>('/settings/llm');
}

export function updateLLMSettingsApi(input: UpsertLLMSettingsInput): Promise<LLMSettingsResponse> {
	return apiRequest<LLMSettingsResponse>('/settings/llm', {
		method: 'PUT',
		body: input
	});
}
