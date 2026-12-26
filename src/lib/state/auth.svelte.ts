import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import { ApiError, configureApiAuth, getMeApi, loginApi, registerOrgApi } from '#lib/api/index.js';
import { sessionsState } from '#lib/state/sessions.svelte.js';
import type {
	AuthResponse,
	LoginInput,
	MeOrganization,
	MeUser,
	RegisterOrgInput
} from '#lib/types/index.js';

const TOKEN_STORAGE_KEY = 'citero.auth.token';

function readStoredToken(): string | null {
	if (typeof window === 'undefined') {
		return null;
	}
	try {
		const sessionToken = window.sessionStorage.getItem(TOKEN_STORAGE_KEY);
		if (sessionToken) {
			return sessionToken;
		}
		window.localStorage.removeItem(TOKEN_STORAGE_KEY);
		return null;
	} catch {
		return null;
	}
}

function writeStoredToken(token: string | null): void {
	if (typeof window === 'undefined') {
		return;
	}
	try {
		window.localStorage.removeItem(TOKEN_STORAGE_KEY);
		if (token) {
			window.sessionStorage.setItem(TOKEN_STORAGE_KEY, token);
		} else {
			window.sessionStorage.removeItem(TOKEN_STORAGE_KEY);
		}
	} catch {
		return;
	}
}

class AuthState {
	token = $state<string | null>(null);
	user = $state<MeUser | null>(null);
	organization = $state<MeOrganization | null>(null);
	initialized = $state(false);
	loading = $state(false);

	readonly isAuthenticated = $derived(Boolean(this.token && this.user));
	readonly isAdmin = $derived(this.user?.role === 'admin');

	private initPromise: Promise<void> | null = null;

	constructor() {
		configureApiAuth({
			getToken: () => this.token,
			onUnauthorized: () => {
				this.clearSession();
			}
		});
	}

	async init(): Promise<void> {
		if (this.initialized) {
			return;
		}
		if (this.initPromise) {
			return this.initPromise;
		}

		this.initPromise = this.runInit();
		try {
			await this.initPromise;
		} finally {
			this.initPromise = null;
		}
	}

	private async runInit(): Promise<void> {
		const saved = readStoredToken();
		if (!saved) {
			this.clearSession();
			this.initialized = true;
			return;
		}

		this.token = saved;
		this.loading = true;
		try {
			await this.refreshMe();
		} catch (err) {
			if (err instanceof ApiError && (err.status === 401 || err.status === 403)) {
				this.clearSession();
			}
		} finally {
			this.loading = false;
			this.initialized = true;
		}
	}

	async login(input: LoginInput): Promise<void> {
		const authRes = await loginApi(input);
		await this.applyAuthResponse(authRes);
	}

	async registerOrg(input: RegisterOrgInput): Promise<void> {
		const authRes = await registerOrgApi(input);
		await this.applyAuthResponse(authRes);
	}

	async refreshMe(): Promise<void> {
		const me = await getMeApi();
		this.user = me.user;
		this.organization = me.organization;
	}

	clearSession(): void {
		this.token = null;
		this.user = null;
		this.organization = null;
		sessionsState.reset();
		writeStoredToken(null);
	}

	async logout(): Promise<void> {
		this.clearSession();
		await goto(resolve('/login'));
	}

	private async applyAuthResponse(res: AuthResponse): Promise<void> {
		this.token = res.token;
		writeStoredToken(res.token);
		try {
			await this.refreshMe();
		} catch {
			this.user = {
				...res.user,
				is_active: true
			};
			this.organization = {
				...res.organization,
				llm_configured: false
			};
		}
		this.initialized = true;
	}
}

export const authState = new AuthState();
