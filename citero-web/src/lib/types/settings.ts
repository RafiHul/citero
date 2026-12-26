export interface LLMSettings {
	base_url: string;
	api_key_masked: string;
	model_name: string;
	temperature: number;
	max_tokens: number;
	updated_at: string;
}

export interface LLMSettingsResponse {
	is_configured: boolean;
	settings: LLMSettings | null;
}

export interface UpsertLLMSettingsInput {
	base_url: string;
	api_key?: string;
	model_name: string;
	temperature?: number;
	max_tokens?: number;
}
