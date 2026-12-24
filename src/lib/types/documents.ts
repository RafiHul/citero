import type { DivisionRef } from './auth';
import type { PaginationMeta } from './common';

export type AccessLevel = 'all_staff' | 'division_only' | 'manager_only';
export type DocumentStatus = 'draft' | 'published';
export type IndexingStatus = 'processing' | 'ready' | 'failed';
export type AllowedFileType = 'pdf' | 'docx' | 'txt' | 'md';

export interface DocumentItem {
	id: string;
	title: string;
	version: string;
	access_level: AccessLevel;
	division: DivisionRef | null;
	status: DocumentStatus;
	indexing_status: IndexingStatus;
	indexing_error: string | null;
	file_name: string;
	file_type: AllowedFileType;
	updated_at: string;
}

export interface ListDocumentsParams {
	page?: number;
	limit?: number;
	status?: DocumentStatus | '';
	access_level?: AccessLevel | '';
	division_id?: string;
}

export interface ListDocumentsResponse {
	documents: DocumentItem[];
	meta: PaginationMeta;
}

export interface UploadDocumentInput {
	file: File;
	title: string;
	version: string;
	access_level: AccessLevel;
	division_id?: string;
	status: DocumentStatus;
}

export interface UpdateDocumentInput {
	title?: string;
	version?: string;
	access_level?: AccessLevel;
	division_id?: string;
	status?: DocumentStatus;
}
