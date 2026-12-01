<script lang="ts">
	import '@fontsource-variable/inter';
	import '../app.css';
	import favicon from '#lib/assets/favicon.svg';
	import kitsuOnDark from '#lib/assets/kitsu-dark.svg';
	import kitsuOnLight from '#lib/assets/kitsu-light.svg';
	import tmdbLogo from '#lib/assets/tmdb.svg';
	import Logo from '#lib/Logo.svelte';
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { navigating, page } from '$app/state';
	import { signOut } from '#lib/session.ts';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	/** The home page has its own large search field. */
	let onHome = $derived(page.url.pathname === resolve('/'));
	/** Which part of weebs the page belongs to, for the navigation. */
	let section = $derived(
		page.url.pathname.startsWith(resolve('/groups'))
			? 'groups'
			: page.url.pathname === resolve('/entries')
				? 'entries'
				: page.url.pathname.startsWith(resolve('/entries'))
					? ''
					: 'search'
	);

	async function leave() {
		await signOut();
		await invalidateAll();
		await goto(resolve('/signin'));
	}
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{#snippet navLinks()}
	<a href={resolve('/')} class:active={section === 'search'}>
		<svg viewBox="0 0 24 24" aria-hidden="true">
			<circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" />
		</svg>
		<span>Suche</span>
	</a>
	<a href={resolve('/groups')} class:active={section === 'groups'}>
		<svg viewBox="0 0 24 24" aria-hidden="true">
			<circle cx="9" cy="8" r="3.5" /><path d="M2.5 20a6.5 6.5 0 0 1 13 0" />
			<circle cx="17" cy="9" r="2.5" /><path d="M16 14.2a5 5 0 0 1 5.5 5.8" />
		</svg>
		<span>Gruppen</span>
	</a>
	<a href={resolve('/entries')} class:active={section === 'entries'}>
		<svg viewBox="0 0 24 24" aria-hidden="true">
			<path d="M9 6h11M9 12h11M9 18h11" /><circle cx="4.5" cy="6" r="1" />
			<circle cx="4.5" cy="12" r="1" /><circle cx="4.5" cy="18" r="1" />
		</svg>
		<span>Meine Liste</span>
	</a>
{/snippet}

{#if navigating.to}
	<div class="progress" role="status"><span class="sr-only">Lädt …</span></div>
{/if}

{#if data.user}
	<header>
		<div class="bar">
			<a class="brand" href={resolve('/')} aria-label="weebs, zur Suche">
				<Logo />
			</a>
			{#if !onHome}
				<form class="quick" method="GET" action={resolve('/')} role="search">
					<svg viewBox="0 0 24 24" aria-hidden="true">
						<circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" />
					</svg>
					<input type="search" name="q" placeholder="Suchen …" aria-label="Suche" />
				</form>
			{/if}
			<nav class="nav" aria-label="Hauptnavigation">{@render navLinks()}</nav>
			<div class="user">
				<span class="avatar" aria-hidden="true">
					{data.user.username.slice(0, 1).toUpperCase()}
				</span>
				<span class="name">{data.user.username}</span>
				<button class="btn btn-ghost" onclick={leave}>Abmelden</button>
			</div>
		</div>
	</header>
	<!-- Outside the header, whose blur would pin a fixed bar to it rather than the screen. -->
	<nav class="tabbar" aria-label="Hauptnavigation">{@render navLinks()}</nav>
{/if}

<main>
	{@render children()}
</main>

<footer>
	<p class="powered">
		<span>Ermöglicht durch</span>
		<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- external site -->
		<a href="https://www.themoviedb.org" target="_blank" rel="noreferrer">
			<img class="tmdb" src={tmdbLogo} alt="TMDB" />
		</a>
		<span>und</span>
		<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- external site -->
		<a href="https://kitsu.app" target="_blank" rel="noreferrer">
			<picture>
				<source srcset={kitsuOnDark} media="(prefers-color-scheme: dark)" />
				<img class="kitsu" src={kitsuOnLight} alt="Kitsu" />
			</picture>
		</a>
	</p>
	<p class="notice">
		This application uses TMDB and the TMDB APIs but is not endorsed, certified, or otherwise
		approved by TMDB.
	</p>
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
	.nav {
		display: flex;
		gap: 0.25rem;
	}
	.nav a {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
		min-height: 2.5rem;
		padding: 0 0.8rem;
		border-radius: 999px;
		color: var(--muted);
		font-size: 0.9rem;
		font-weight: 600;
		transition:
			background 0.15s,
			color 0.15s;
	}
	.nav a.active {
		background: var(--accent-soft);
		color: var(--accent);
	}
	@media (hover: hover) {
		.nav a:hover {
			color: var(--fg);
		}
	}
	.nav svg {
		width: 1.1rem;
		height: 1.1rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	/* The search page's link is the logo on wide screens. */
	.nav a:first-child {
		display: none;
	}
	.tabbar {
		display: none;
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
	.powered {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: 0.5rem 0.65rem;
		margin: 0 0 0.9rem;
		font-size: 0.85rem;
	}
	.powered a {
		display: inline-flex;
		align-items: center;
		min-height: 2rem;
		opacity: 0.85;
		transition: opacity 0.15s;
	}
	.powered a:hover {
		opacity: 1;
	}
	/* Smaller than weebs' own logo, as TMDB's terms ask. */
	.tmdb {
		height: 0.8rem;
	}
	.kitsu {
		height: 1.45rem;
	}
	.notice {
		margin: 0;
	}
	@media (max-width: 40rem) {
		/* On phones the navigation is a tab bar at the bottom. */
		.nav {
			display: none;
		}
		.tabbar {
			position: fixed;
			inset: auto 0 0;
			z-index: 60;
			display: grid;
			grid-template-columns: repeat(3, 1fr);
			padding: 0.35rem 0.5rem calc(0.35rem + env(safe-area-inset-bottom));
			background: var(--header-bg);
			backdrop-filter: saturate(180%) blur(16px);
			-webkit-backdrop-filter: saturate(180%) blur(16px);
			border-top: 1px solid var(--line);
		}
		.tabbar a {
			display: grid;
			justify-items: center;
			gap: 0.15rem;
			min-height: 3rem;
			padding: 0.3rem 0;
			border-radius: var(--radius-sm);
			color: var(--muted);
			font-size: 0.7rem;
			font-weight: 600;
		}
		.tabbar a.active {
			color: var(--accent);
		}
		.tabbar svg {
			width: 1.35rem;
			height: 1.35rem;
			fill: none;
			stroke: currentColor;
			stroke-width: 2;
			stroke-linecap: round;
			stroke-linejoin: round;
		}
		footer {
			padding-bottom: calc(5rem + env(safe-area-inset-bottom));
		}
		.name {
			display: none;
		}
		.bar:has(.quick) .avatar {
			display: none;
		}
		.bar:has(.quick) .brand :global(.words) {
			display: none;
		}
		.bar {
			gap: 0.6rem;
		}
	}
</style>
