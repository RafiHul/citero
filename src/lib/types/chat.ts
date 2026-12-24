import type { PaginationMeta } from './common';

export type MessageSender = 'user' | 'assistant';

export interface Citation {
	chunk_id: string;
	document_id: string;
	document_title: string;
	version: string;
	page_number: number | null;
	section_title: string | null;
	label: string;
	quote: string;
}

export interface ChatMessage {
	id: string;
	sender: MessageSender;
	is_grounded: boolean;
	content: string;
	citations: Citation[];
	created_at: string;
}

export interface AskInput {
	session_id?: string | null;
	question: string;
}

export interface AskResponse {
	session_id: string;
	message: ChatMessage;
}

export interface SessionSummary {
	id: string;
	title: string;
	updated_at: string;
}

export interface ListSessionsResponse {
	sessions: SessionSummary[];
	meta: PaginationMeta;
}

export interface SessionHeader {
	id: string;
	title: string;
}

export interface SessionMessagesResponse {
	session: SessionHeader;
	messages: ChatMessage[];
}

export interface ChunkDetail {
	id: string;
	document_id: string;
	document_title: string;
	version: string;
	page_number: number | null;
	section_title: string | null;
	content: string;
}
