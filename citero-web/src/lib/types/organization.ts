import type { DivisionRef, UserRole } from './auth';
import type { PaginationMeta } from './common';

export interface DivisionItem {
	id: string;
	name: string;
	created_at: string;
}

export interface CreateDivisionInput {
	name: string;
}

export interface UserItem {
	id: string;
	name: string;
	email: string;
	role: UserRole;
	is_active: boolean;
	divisions: DivisionRef[];
	created_at: string;
}

export interface ListUsersResponse {
	users: UserItem[];
	meta: PaginationMeta;
}

export interface CreateUserInput {
	name: string;
	email: string;
	password: string;
	role: UserRole;
	division_ids: string[];
}

export interface UpdateUserInput {
	name?: string;
	role?: UserRole;
	is_active?: boolean;
	division_ids?: string[];
}
