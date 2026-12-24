import { PUBLIC_API_BASE_URL } from '$app/env/public';
import type { ErrorCode, ErrorEnvelope, FieldErrors } from '#lib/types/index.js';

export interface ApiAuthHooks {
	getToken: () => string | null;
	onUnauthorized: () => void;
}

let authHooks: ApiAuthHooks = {
	getToken: () => null,
	onUnauthorized: () => {}
};

export function configureApiAuth(hooks: ApiAuthHooks): void {
	authHooks = hooks;
}

export class ApiError extends Error {
	readonly status: number;
	readonly code: ErrorCode;
	readonly details: Record<string, unknown>;

	constructor(status: number, code: ErrorCode, message: string, details: Record<string, unknown>) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
		this.code = code;
		this.details = details;
	}

	get fieldErrors(): FieldErrors {
		const out: FieldErrors = {};
		for (const [key, val] of Object.entries(this.details)) {
			if (typeof val === 'string') {
				out[key] = val;
			}
		}
		return out;
	}

	get retryAfterSeconds(): number | null {
		const raw = this.details.retry_after_seconds;
		if (typeof raw === 'number' && Number.isFinite(raw) && raw > 0) {
			return Math.ceil(raw);
		}
		return null;
	}
}

export interface RequestOptions {
	method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
	body?: unknown;
	query?: Record<string, string | number | undefined | null>;
	skipAuth?: boolean;
	signal?: AbortSignal;
}

function getApiBaseUrl(): string {
	const base = (PUBLIC_API_BASE_URL || 'http://localhost:8080').trim().replace(/\/+$/, '');
	return `${base}/api/v1`;
}

function buildUrl(path: string, query?: RequestOptions['query']): string {
	const normalizedPath = path.startsWith('/') ? path : `/${path}`;
	const url = new URL(`${getApiBaseUrl()}${normalizedPath}`);
	if (query) {
		for (const [key, val] of Object.entries(query)) {
			if (val !== undefined && val !== null && val !== '') {
				url.searchParams.set(key, String(val));
			}
		}
	}
	return url.toString();
}

function isErrorEnvelope(value: unknown): value is ErrorEnvelope {
	if (typeof value !== 'object' || value === null || !('error' in value)) {
		return false;
	}
	const errObj = value.error;
	return (
		typeof errObj === 'object' &&
		errObj !== null &&
		'code' in errObj &&
		typeof errObj.code === 'string' &&
		'message' in errObj &&
		typeof errObj.message === 'string'
	);
}

export async function apiRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
	const { method = 'GET', body, query, skipAuth = false, signal } = options;
	const headers = new Headers({ Accept: 'application/json' });

	if (!skipAuth) {
		const token = authHooks.getToken();
		if (token) {
			headers.set('Authorization', `Bearer ${token}`);
		}
	}

	let serializedBody: BodyInit | undefined;
	if (body instanceof FormData) {
		serializedBody = body;
	} else if (body !== undefined) {
		headers.set('Content-Type', 'application/json');
		serializedBody = JSON.stringify(body);
	}

	let response: Response;
	try {
		response = await fetch(buildUrl(path, query), {
			method,
			headers,
			body: serializedBody,
			signal
		});
	} catch {
		throw new ApiError(0, 'INTERNAL_ERROR', 'Unable to connect to the Citero API server.', {});
	}

	const rawText = await response.text();
	let parsed: unknown = null;
	if (rawText) {
		try {
			parsed = JSON.parse(rawText) as unknown;
		} catch {
			parsed = null;
		}
	}

	if (!response.ok) {
		if (response.status === 401 && !skipAuth) {
			authHooks.onUnauthorized();
		}

		if (isErrorEnvelope(parsed)) {
			const details =
				typeof parsed.error.details === 'object' && parsed.error.details !== null
					? parsed.error.details
					: {};
			throw new ApiError(response.status, parsed.error.code, parsed.error.message, details);
		}

		throw new ApiError(
			response.status,
			'INTERNAL_ERROR',
			`Request failed to process (HTTP ${response.status}).`,
			{}
		);
	}

	return parsed as T;
}
