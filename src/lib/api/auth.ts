import type { AuthResponse, LoginInput, MeResponse, RegisterOrgInput } from '#lib/types/index.js';
import { apiRequest } from './client.js';

export function registerOrgApi(input: RegisterOrgInput): Promise<AuthResponse> {
	return apiRequest<AuthResponse>('/auth/register-org', {
		method: 'POST',
		body: input,
		skipAuth: true
	});
}

export function loginApi(input: LoginInput): Promise<AuthResponse> {
	return apiRequest<AuthResponse>('/auth/login', {
		method: 'POST',
		body: input,
		skipAuth: true
	});
}

export function getMeApi(signal?: AbortSignal): Promise<MeResponse> {
	return apiRequest<MeResponse>('/me', { signal });
}
