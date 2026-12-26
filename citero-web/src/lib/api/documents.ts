import type {
	DocumentItem,
	ListDocumentsParams,
	ListDocumentsResponse,
	UpdateDocumentInput,
	UploadDocumentInput
} from '#lib/types/index.js';
import { apiRequest } from './client.js';

export function listDocumentsApi(params: ListDocumentsParams = {}): Promise<ListDocumentsResponse> {
	return apiRequest<ListDocumentsResponse>('/documents', {
		query: {
			page: params.page ?? 1,
			limit: params.limit ?? 20,
			status: params.status,
			access_level: params.access_level,
			division_id: params.division_id
		}
	});
}

export async function uploadDocumentApi(input: UploadDocumentInput): Promise<DocumentItem> {
	const formData = new FormData();
	formData.set('file', input.file);
	formData.set('title', input.title);
	formData.set('version', input.version);
	formData.set('access_level', input.access_level);
	formData.set('status', input.status);
	if (input.division_id) {
		formData.set('division_id', input.division_id);
	}

	const res = await apiRequest<{ document: DocumentItem }>('/documents', {
		method: 'POST',
		body: formData
	});
	return res.document;
}

export async function updateDocumentApi(
	documentId: string,
	input: UpdateDocumentInput
): Promise<DocumentItem> {
	const res = await apiRequest<{ document: DocumentItem }>(
		`/documents/${encodeURIComponent(documentId)}`,
		{
			method: 'PATCH',
			body: input
		}
	);
	return res.document;
}

export async function deleteDocumentApi(documentId: string): Promise<boolean> {
	const res = await apiRequest<{ deleted: boolean }>(
		`/documents/${encodeURIComponent(documentId)}`,
		{
			method: 'DELETE'
		}
	);
	return res.deleted;
}
