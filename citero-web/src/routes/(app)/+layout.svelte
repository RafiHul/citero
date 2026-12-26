<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import AppSidebar from '#lib/components/layout/AppSidebar.svelte';
	import MobileSidebarDrawer from '#lib/components/layout/MobileSidebarDrawer.svelte';
	import MobileTopBar from '#lib/components/layout/MobileTopBar.svelte';
	import { authState } from '#lib/state/auth.svelte.js';
	import { sessionsState } from '#lib/state/sessions.svelte.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	let mobileMenuOpen = $state(false);

	$effect(() => {
		void authState.init().then(() => {
			if (!authState.isAuthenticated) {
				void goto(resolve('/login'), { replaceState: true });
			}
		});
	});

	$effect(() => {
		const userId = authState.user?.id;
		if (authState.initialized && authState.isAuthenticated && userId) {
			void sessionsState.loadInitial(userId);
		}
	});
</script>

{#if !authState.initialized}
	<div class="grid min-h-dvh bg-cream-canvas lg:grid-cols-[18rem_minmax(0,1fr)]">
		<div class="hidden border-r border-cream-border bg-cream-surface p-5 lg:block">
			<div class="h-9 w-36 animate-pulse rounded-xl bg-cream-border"></div>
			<div class="mt-4 h-10 w-full animate-pulse rounded-xl bg-cream-border"></div>
			<div class="mt-6 space-y-2.5">
				<div class="h-9 w-full animate-pulse rounded-xl bg-cream-border/75"></div>
				<div class="h-9 w-5/6 animate-pulse rounded-xl bg-cream-border/65"></div>
				<div class="h-9 w-4/6 animate-pulse rounded-xl bg-cream-border/55"></div>
			</div>
		</div>
		<div class="p-8">
			<div class="h-7 w-48 animate-pulse rounded-lg bg-cream-border"></div>
			<div class="mt-4 h-36 max-w-2xl animate-pulse rounded-2xl bg-cream-surface"></div>
		</div>
	</div>
{:else if authState.isAuthenticated}
	<div
		class="flex min-h-dvh flex-col bg-cream-canvas lg:grid lg:h-dvh lg:grid-cols-[18rem_minmax(0,1fr)] lg:overflow-hidden"
	>
		<aside
			aria-label="Primary sidebar"
			class="hidden border-r border-cream-border bg-cream-surface lg:flex lg:h-dvh lg:flex-col lg:overflow-hidden"
		>
			<AppSidebar />
		</aside>

		<div class="flex min-h-0 flex-1 flex-col lg:h-dvh lg:overflow-hidden">
			<MobileTopBar onOpenMenu={() => (mobileMenuOpen = true)} />
			<main class="flex min-h-0 flex-1 flex-col overflow-y-auto bg-cream-canvas">
				{@render children()}
			</main>
		</div>

		<MobileSidebarDrawer open={mobileMenuOpen} onClose={() => (mobileMenuOpen = false)} />
	</div>
{/if}
