import type {
	CreateDivisionInput,
	CreateUserInput,
	DivisionItem,
	ListUsersResponse,
	UpdateUserInput,
	UserItem
} from '#lib/types/index.js';
import { apiRequest } from './client.js';

export async function listDivisionsApi(): Promise<DivisionItem[]> {
	const res = await apiRequest<{ divisions: DivisionItem[] }>('/divisions');
	return res.divisions;
}

export async function createDivisionApi(input: CreateDivisionInput): Promise<DivisionItem> {
	const res = await apiRequest<{ division: DivisionItem }>('/divisions', {
		method: 'POST',
		body: input
	});
	return res.division;
}

export function listUsersApi(page = 1, limit = 20): Promise<ListUsersResponse> {
	return apiRequest<ListUsersResponse>('/users', {
		query: { page, limit }
	});
}

export async function createUserApi(input: CreateUserInput): Promise<UserItem> {
	const res = await apiRequest<{ user: UserItem }>('/users', {
		method: 'POST',
		body: input
	});
	return res.user;
}

export async function updateUserApi(userId: string, input: UpdateUserInput): Promise<UserItem> {
	const res = await apiRequest<{ user: UserItem }>(`/users/${encodeURIComponent(userId)}`, {
		method: 'PATCH',
		body: input
	});
	return res.user;
}
