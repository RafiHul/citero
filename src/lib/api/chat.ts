import type {
	AskInput,
	AskResponse,
	ChunkDetail,
	ListSessionsResponse,
	SessionMessagesResponse
} from '#lib/types/index.js';
import { apiRequest } from './client.js';

export function askCopilotApi(input: AskInput, signal?: AbortSignal): Promise<AskResponse> {
	return apiRequest<AskResponse>('/chat/ask', {
		method: 'POST',
		body: input,
		signal
	});
}

export function listChatSessionsApi(page = 1, limit = 20): Promise<ListSessionsResponse> {
	return apiRequest<ListSessionsResponse>('/chat/sessions', {
		query: { page, limit }
	});
}

export function getSessionMessagesApi(
	sessionId: string,
	signal?: AbortSignal
): Promise<SessionMessagesResponse> {
	return apiRequest<SessionMessagesResponse>(
		`/chat/sessions/${encodeURIComponent(sessionId)}/messages`,
		{ signal }
	);
}

export async function getChunkDetailApi(
	chunkId: string,
	signal?: AbortSignal
): Promise<ChunkDetail> {
	const res = await apiRequest<{ chunk: ChunkDetail }>(`/chunks/${encodeURIComponent(chunkId)}`, {
		signal
	});
	return res.chunk;
}
