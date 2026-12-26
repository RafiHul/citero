import type { FieldErrors } from '#lib/types/index.js';

export const DEFAULT_LLM_TEMPERATURE = 0.1;
export const DEFAULT_LLM_MAX_TOKENS = 1024;

export interface LLMProviderPreset {
	id: string;
	label: string;
	baseUrl: string;
	exampleModel: string;
}

export const LLM_PROVIDER_PRESETS: readonly LLMProviderPreset[] = [
	{
		id: 'openrouter',
		label: 'OpenRouter',
		baseUrl: 'https://openrouter.ai/api/v1',
		exampleModel: 'openai/gpt-4o-mini'
	},
	{
		id: 'openai',
		label: 'OpenAI',
		baseUrl: 'https://api.openai.com/v1',
		exampleModel: 'gpt-4o-mini'
	},
	{
		id: 'together',
		label: 'Together AI',
		baseUrl: 'https://api.together.xyz/v1',
		exampleModel: 'meta-llama/Llama-3.3-70B-Instruct-Turbo'
	}
];

export interface LLMFormDraft {
	baseUrl: string;
	apiKey: string;
	modelName: string;
	temperatureInput: string;
	maxTokensInput: string;
	isAlreadyConfigured: boolean;
}

export interface ValidatedLLMDraft {
	errors: FieldErrors;
	cleanBaseUrl: string;
	cleanApiKey: string;
	cleanModelName: string;
	temperature: number;
	maxTokens: number;
}

export function validateLLMSettingsDraft(draft: LLMFormDraft): ValidatedLLMDraft {
	const errors: FieldErrors = {};
	const cleanBaseUrl = draft.baseUrl.trim().replace(/\/+$/, '');
	const cleanApiKey = draft.apiKey.trim();
	const cleanModelName = draft.modelName.trim();

	if (!cleanBaseUrl) {
		errors.base_url = 'Base URL is required (for example https://openrouter.ai/api/v1).';
	} else {
		try {
			const parsed = new URL(cleanBaseUrl);
			if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
				errors.base_url = 'Base URL must use http:// or https://.';
			} else if (parsed.username || parsed.password || parsed.search || parsed.hash) {
				errors.base_url = 'Base URL cannot include embedded credentials, query params, or hashes.';
			}
		} catch {
			errors.base_url = 'Enter a valid http:// or https:// Base URL.';
		}
	}

	if (!draft.isAlreadyConfigured && !cleanApiKey) {
		errors.api_key = 'API key is required for initial LLM setup.';
	}

	if (!cleanModelName) {
		errors.model_name = 'Model name is required.';
	} else if (cleanModelName.length > 150) {
		errors.model_name = 'Model name must be 150 characters or fewer.';
	}

	const parsedTemp = Number(draft.temperatureInput);
	if (
		draft.temperatureInput.trim() === '' ||
		!Number.isFinite(parsedTemp) ||
		parsedTemp < 0 ||
		parsedTemp > 2
	) {
		errors.temperature = 'Temperature must be a number between 0.0 and 2.0.';
	}

	const parsedTokens = Number(draft.maxTokensInput);
	if (
		draft.maxTokensInput.trim() === '' ||
		!Number.isInteger(parsedTokens) ||
		parsedTokens < 64 ||
		parsedTokens > 16384
	) {
		errors.max_tokens = 'Max tokens must be a whole number between 64 and 16,384.';
	}

	return {
		errors,
		cleanBaseUrl,
		cleanApiKey,
		cleanModelName,
		temperature: Number.isFinite(parsedTemp)
			? Number(parsedTemp.toFixed(2))
			: DEFAULT_LLM_TEMPERATURE,
		maxTokens: Number.isInteger(parsedTokens) ? parsedTokens : DEFAULT_LLM_MAX_TOKENS
	};
}
