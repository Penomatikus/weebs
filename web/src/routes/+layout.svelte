<script lang="ts">
	import favicon from '#lib/assets/favicon.svg';
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { navigating } from '$app/state';
	import { signOut } from '#lib/session.ts';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	async function leave() {
		await signOut();
		await invalidateAll();
		await goto(resolve('/signin'));
	}
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{#if data.user}
	<header>
		<a class="brand" href={resolve('/')}>weebs</a>
		<span class="user">{data.user.username}</span>
		<button onclick={leave}>Abmelden</button>
	</header>
{/if}

{#if navigating.to}
	<div class="loading" role="status">Lädt …</div>
{/if}

<main>
	{@render children()}
</main>

<footer>
	This application uses TMDB and the TMDB APIs but is not endorsed, certified, or otherwise approved
	by TMDB.
</footer>

<style>
	:global(:root) {
		--fg: #1d1d1f;
		--muted: #6e6e73;
		--line: #e3e3e8;
		--bg: #fff;
		--accent: #5b4fe9;
		color-scheme: light dark;
	}
	@media (prefers-color-scheme: dark) {
		:global(:root) {
			--fg: #f2f2f5;
			--muted: #a1a1aa;
			--line: #34343a;
			--bg: #151517;
			--accent: #9d94ff;
		}
	}
	:global(body) {
		margin: 0;
		background: var(--bg);
		color: var(--fg);
		font-family: system-ui, sans-serif;
		line-height: 1.45;
	}
	:global(a) {
		color: var(--accent);
	}
	header {
		display: flex;
		align-items: center;
		gap: 1rem;
		padding: 0.75rem 1rem;
		border-bottom: 1px solid var(--line);
	}
	.brand {
		font-weight: 700;
		font-size: 1.2rem;
		text-decoration: none;
		margin-right: auto;
	}
	.user {
		color: var(--muted);
	}
	.loading {
		position: fixed;
		top: 0.75rem;
		left: 50%;
		transform: translateX(-50%);
		padding: 0.25rem 0.75rem;
		border-radius: 1rem;
		background: var(--accent);
		color: var(--bg);
		font-size: 0.9rem;
	}
	main {
		max-width: 56rem;
		margin: 0 auto;
		padding: 1rem;
	}
	footer {
		max-width: 56rem;
		margin: 2rem auto;
		padding: 0 1rem;
		color: var(--muted);
		font-size: 0.8rem;
	}
</style>
