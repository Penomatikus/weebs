<script lang="ts">
	import '@fontsource-variable/inter';
	import '../app.css';
	import favicon from '#lib/assets/favicon.svg';
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { navigating, page } from '$app/state';
	import { signOut } from '#lib/session.ts';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	/** The home page has its own large search field. */
	let onHome = $derived(page.url.pathname === resolve('/'));

	async function leave() {
		await signOut();
		await invalidateAll();
		await goto(resolve('/signin'));
	}
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{#if navigating.to}
	<div class="progress" role="status"><span class="sr-only">Lädt …</span></div>
{/if}

{#if data.user}
	<header>
		<div class="bar">
			<a class="brand" href={resolve('/')}>
				<img src={favicon} alt="" width="28" height="28" />
				<span>weebs</span>
			</a>
			{#if !onHome}
				<form class="quick" method="GET" action={resolve('/')} role="search">
					<svg viewBox="0 0 24 24" aria-hidden="true">
						<circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" />
					</svg>
					<input type="search" name="q" placeholder="Suchen …" aria-label="Suche" />
				</form>
			{/if}
			<div class="user">
				<span class="avatar" aria-hidden="true">
					{data.user.username.slice(0, 1).toUpperCase()}
				</span>
				<span class="name">{data.user.username}</span>
				<button class="btn btn-ghost" onclick={leave}>Abmelden</button>
			</div>
		</div>
	</header>
{/if}

<main>
	{@render children()}
</main>

<footer>
	This application uses TMDB and the TMDB APIs but is not endorsed, certified, or otherwise approved
	by TMDB.
</footer>

<style>
	.progress {
		position: fixed;
		inset: 0 0 auto;
		height: 3px;
		z-index: 100;
		background: var(--gradient);
		transform-origin: left;
		animation: load 1.2s var(--ease) infinite;
	}
	@keyframes load {
		0% {
			transform: scaleX(0);
			opacity: 1;
		}
		70% {
			transform: scaleX(0.85);
			opacity: 1;
		}
		100% {
			transform: scaleX(1);
			opacity: 0;
		}
	}
	header {
		position: sticky;
		top: 0;
		z-index: 50;
		background: var(--header-bg);
		backdrop-filter: saturate(180%) blur(16px);
		-webkit-backdrop-filter: saturate(180%) blur(16px);
		border-bottom: 1px solid var(--line);
	}
	.bar {
		display: flex;
		align-items: center;
		gap: 1rem;
		max-width: var(--page);
		margin: 0 auto;
		padding: 0.7rem 1.25rem;
	}
	.brand {
		display: flex;
		align-items: center;
		min-height: 2.75rem;
		gap: 0.55rem;
		color: var(--fg);
		font-weight: 800;
		font-size: 1.2rem;
		letter-spacing: -0.03em;
	}
	.brand img {
		flex: none;
		border-radius: 0.5rem;
	}
	.quick {
		position: relative;
		flex: 0 1 22rem;
	}
	.quick svg {
		position: absolute;
		left: 0.8rem;
		top: 50%;
		width: 1rem;
		height: 1rem;
		transform: translateY(-50%);
		fill: none;
		stroke: var(--muted);
		stroke-width: 2;
		stroke-linecap: round;
	}
	.quick input {
		width: 100%;
		padding: 0.5rem 0.9rem 0.5rem 2.3rem;
		border: 1px solid var(--line);
		border-radius: 999px;
		background: var(--surface-2);
		outline: none;
		transition:
			border-color 0.15s,
			background 0.15s;
	}
	.quick input:focus {
		border-color: var(--accent);
		background: var(--surface);
	}
	.user {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		margin-left: auto;
	}
	.avatar {
		display: grid;
		place-items: center;
		width: 2rem;
		height: 2rem;
		border-radius: 50%;
		background: var(--gradient);
		color: var(--on-accent);
		font-weight: 700;
		font-size: 0.85rem;
	}
	.name {
		color: var(--muted);
		font-size: 0.9rem;
	}
	.user .btn {
		padding: 0.4rem 0.9rem;
		font-size: 0.875rem;
	}
	main {
		flex: 1;
		width: 100%;
		max-width: var(--page);
		margin: 0 auto;
		padding: 1.5rem 1.25rem 3rem;
	}
	footer {
		width: min(var(--page) - 2.5rem, 100% - 2.5rem);
		margin: 0 auto;
		padding: 1.5rem 0 2.5rem;
		border-top: 1px solid var(--line);
		color: var(--muted);
		font-size: 0.75rem;
		text-align: center;
		text-wrap: balance;
	}
	@media (max-width: 40rem) {
		.name {
			display: none;
		}
		.bar:has(.quick) .avatar {
			display: none;
		}
		.bar:has(.quick) .brand span {
			display: none;
		}
		.bar {
			gap: 0.6rem;
		}
	}
</style>
