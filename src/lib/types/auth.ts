export type UserRole = 'admin' | 'staff';

export interface DivisionRef {
	id: string;
	name: string;
}

export interface OrganizationSummary {
	id: string;
	name: string;
	slug: string;
}

export interface MeOrganization extends OrganizationSummary {
	llm_configured: boolean;
}

export interface AuthUser {
	id: string;
	name: string;
	email: string;
	role: UserRole;
	divisions: DivisionRef[];
}

export interface MeUser extends AuthUser {
	is_active: boolean;
}

export interface RegisterOrgInput {
	organization_name: string;
	organization_slug: string;
	admin_name: string;
	email: string;
	password: string;
}

export interface LoginInput {
	organization_slug: string;
	email: string;
	password: string;
}

export interface AuthResponse {
	token: string;
	organization: OrganizationSummary;
	user: AuthUser;
}

export interface MeResponse {
	user: MeUser;
	organization: MeOrganization;
}
