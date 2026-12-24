export type ErrorCode =
	| 'BAD_REQUEST'
	| 'UNAUTHORIZED'
	| 'FORBIDDEN'
	| 'NOT_FOUND'
	| 'CONFLICT'
	| 'PAYLOAD_TOO_LARGE'
	| 'VALIDATION_ERROR'
	| 'LLM_NOT_CONFIGURED'
	| 'TOO_MANY_REQUESTS'
	| 'AI_SERVICE_UNAVAILABLE'
	| 'INTERNAL_ERROR';

export type FieldErrors = Record<string, string>;

export interface ErrorBody {
	code: ErrorCode;
	message: string;
	details: Record<string, unknown>;
}

export interface ErrorEnvelope {
	error: ErrorBody;
}

export interface PaginationMeta {
	page: number;
	limit: number;
	total: number;
}
