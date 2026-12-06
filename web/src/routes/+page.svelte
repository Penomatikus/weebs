<script lang="ts">
	import { resolve } from '$app/paths';
	import Showcase from '#lib/Showcase.svelte';
	import { kindLabel } from '#lib/de.ts';
	import { year } from '#lib/titles.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>{data.query ? `${data.query} · weebs` : 'weebs'}</title>
</svelte:head>

{#if !data.query}
	<Showcase />
{/if}

<section class="hero" class:compact={data.query}>
	{#if !data.query}
		<h1>Was schaust du <span class="grad">als Nächstes?</span></h1>
		<p class="lead">Finde Anime mit allen Staffeln, Folgen und Filmen an einem Ort.</p>
	{/if}

	<!-- SvelteKit turns a GET form into a client-side navigation to /?q=… -->
	<form method="GET" action={resolve('/')} role="search">
		<svg viewBox="0 0 24 24" aria-hidden="true">
			<circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" />
		</svg>
		<input
			value={data.query}
			type="search"
			name="q"
			placeholder="Anime suchen …"
			aria-label="Suche"
		/>
		<button class="btn">Suchen</button>
	</form>

	{#if !data.query && data.recent.length > 0}
		<section class="recent" aria-labelledby="recent-heading">
			<h2 id="recent-heading">Zuletzt angesehen</h2>
			<ul>
				{#each data.recent as r (r.id)}
					<li>
						<a href={resolve('/titles/[id]', { id: r.id })}>
							{#if r.coverUrl}
								<img src={r.coverUrl} alt="" loading="lazy" />
							{:else}
								<div class="nocover">{r.name.slice(0, 1)}</div>
							{/if}
							<span class="rname">{r.name}</span>
							<span class="rkind">{kindLabel(r.movie, r.seasons)}</span>
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/if}
</section>

{#if data.error}
	<p class="notice error" role="alert">{data.error}</p>
{:else if data.query && data.results.length === 0}
	<div class="notice">
		<p>Nichts gefunden für „{data.query}“.</p>
		{#if data.suggestions.length > 0}
			<p class="suggest">
				Meintest du
				{#each data.suggestions as s, i (s)}
					{#if i > 0}{i === data.suggestions.length - 1 ? ' oder ' : ', '}{/if}<a
						href="{resolve('/')}?q={encodeURIComponent(s)}"
					>
						{s}
					</a>{/each}?
			</p>
		{/if}
	</div>
{:else if data.query}
	<p class="count">
		{data.results.length === 1 ? '1 Ergebnis' : `${data.results.length} Ergebnisse`} für „{data.query}“
	</p>
{/if}

<ul class="grid">
	{#each data.results as r, i (r.id)}
		<li style:--i={i}>
			<a href={resolve('/titles/[id]', { id: r.id })}>
				<div class="poster">
					{#if r.coverUrl}
						<img src={r.coverUrl} alt="" loading="lazy" />
					{:else}
						<div class="nocover">{r.name.slice(0, 1)}</div>
					{/if}
					<span class="badge">{kindLabel(r.movie, r.seasons)}</span>
				</div>
				<span class="name">{r.name}</span>
				<span class="meta">
					{#if year(r.startDate)}<span>{year(r.startDate)}</span>{/if}
					{#if r.originalName !== r.name}
						<span class="original">{r.originalName}</span>
					{/if}
				</span>
			</a>
		</li>
	{/each}
</ul>

<style>
	.hero {
		position: relative;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		justify-items: center;
		/* The glow around the search bar must not widen the page on phones. */
		overflow-x: clip;
		gap: 0.75rem;
		align-content: center;
		min-height: 55dvh;
		padding: 3rem 0;
		text-align: center;
	}
	.hero.compact {
		min-height: 0;
		padding: 0.5rem 0 1.5rem;
	}
	h1 {
		margin: 0;
		font-size: clamp(2.2rem, 6vw, 3.75rem);
		font-weight: 800;
		letter-spacing: -0.04em;
	}
	.grad {
		background: var(--gradient);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
	}
	.lead {
		margin: 0 0 1.25rem;
		color: var(--muted);
		font-size: 1.1rem;
	}
	form {
		position: relative;
		display: flex;
		align-items: center;
		width: 100%;
		max-width: 40rem;
		padding: 0.4rem;
		border: 1px solid var(--line);
		border-radius: 999px;
		background: var(--surface);
		box-shadow: var(--shadow);
		transition:
			border-color 0.15s,
			box-shadow 0.15s;
	}
	/* A soft violet and pink glow around the search bar, on the start page only. */
	.hero:not(.compact) form::before {
		content: '';
		position: absolute;
		inset: -3.5rem -12%;
		z-index: -1;
		background:
			radial-gradient(closest-side at 35% 50%, rgb(109 74 255 / 0.3), transparent),
			radial-gradient(closest-side at 65% 50%, rgb(255 79 154 / 0.22), transparent);
		filter: blur(30px);
		pointer-events: none;
	}
	form:focus-within {
		border-color: var(--accent);
		box-shadow:
			0 0 0 4px var(--accent-soft),
			var(--shadow);
	}
	form svg {
		flex: none;
		width: 1.25rem;
		height: 1.25rem;
		margin: 0 0.25rem 0 0.85rem;
		fill: none;
		stroke: var(--muted);
		stroke-width: 2;
		stroke-linecap: round;
	}
	input {
		flex: 1;
		width: 100%;
		min-width: 0;
		padding: 0.6rem 0.5rem;
		border: 0;
		background: transparent;
		font-size: 1.05rem;
		outline: none;
	}
	/* Recently opened Titles: up to six tiles under the search, one row of six
	   (two rows of three on phones). Wider than the search so the tiles stay
	   as large as they were when there were five. */
	.recent {
		width: 100%;
		max-width: 48rem;
		margin-top: 1.5rem;
		text-align: left;
	}
	.recent h2 {
		margin: 0 0 0.6rem 0.25rem;
		color: var(--muted);
		font-size: 0.75rem;
		font-weight: 700;
		letter-spacing: 0.06em;
		text-transform: uppercase;
	}
	.recent ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(6, minmax(0, 1fr));
		gap: 0.75rem;
	}
	.recent a {
		display: grid;
		align-content: start;
		gap: 0.25rem;
		height: 100%;
		padding: 0.4rem 0.4rem 0.5rem;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: color-mix(in srgb, var(--surface) 88%, transparent);
		backdrop-filter: blur(8px);
		-webkit-backdrop-filter: blur(8px);
		box-shadow: var(--shadow-sm);
		color: inherit;
		transition:
			transform 0.2s var(--ease),
			box-shadow 0.2s var(--ease);
	}
	@media (hover: hover) {
		.recent a:hover {
			transform: translateY(-3px);
			box-shadow: var(--shadow);
		}
		.recent a:hover .rname {
			color: var(--accent);
		}
	}
	.recent img,
	.recent .nocover {
		width: 100%;
		aspect-ratio: 2 / 3;
		margin-bottom: 0.2rem;
		object-fit: cover;
		border-radius: var(--radius-sm);
	}
	.recent .nocover {
		font-size: 1.5rem;
	}
	.rname {
		font-size: 0.8rem;
		font-weight: 600;
		line-height: 1.25;
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.rkind {
		color: var(--muted);
		font-size: 0.7rem;
	}
	.notice {
		margin: 2rem auto;
		max-width: 40rem;
		padding: 1rem 1.25rem;
		border-radius: var(--radius);
		background: var(--surface);
		border: 1px solid var(--line);
		color: var(--muted);
		text-align: center;
	}
	.notice p {
		margin: 0;
	}
	.suggest {
		margin-top: 0.6rem !important;
		color: var(--fg);
		font-size: 1.05rem;
	}
	.suggest a {
		font-weight: 650;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.notice.error {
		background: var(--danger-soft);
		border-color: transparent;
		color: var(--danger);
	}
	.count {
		margin: 0 0 1rem;
		color: var(--muted);
		font-size: 0.9rem;
	}
	.grid {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(14rem, 1fr));
		gap: 2.25rem 1.5rem;
	}
	.grid li {
		animation: rise 0.4s var(--ease) both;
		animation-delay: calc(min(var(--i), 12) * 30ms);
	}
	@keyframes rise {
		from {
			opacity: 0;
			transform: translateY(8px);
		}
	}
	.grid a {
		display: grid;
		gap: 0.3rem;
		color: inherit;
	}
	.poster {
		position: relative;
		margin-bottom: 0.6rem;
		border-radius: var(--radius);
		overflow: hidden;
		background: var(--surface-2);
		box-shadow: var(--shadow-sm);
		transition:
			transform 0.25s var(--ease),
			box-shadow 0.25s var(--ease);
	}
	.poster img,
	.nocover {
		width: 100%;
		aspect-ratio: 2 / 3;
		object-fit: cover;
		transition: transform 0.4s var(--ease);
	}
	.nocover {
		display: grid;
		place-items: center;
		background: var(--gradient);
		color: rgb(255 255 255 / 0.85);
		font-size: 4rem;
		font-weight: 800;
	}
	.badge {
		position: absolute;
		left: 0.7rem;
		bottom: 0.7rem;
		padding: 0.3rem 0.75rem;
		border-radius: 999px;
		background: rgb(10 10 16 / 0.65);
		backdrop-filter: blur(8px);
		-webkit-backdrop-filter: blur(8px);
		color: #fff;
		font-size: 0.85rem;
		font-weight: 600;
	}
	@media (hover: hover) {
		.grid a:hover .poster {
			transform: translateY(-4px);
			box-shadow: var(--shadow-lg);
		}
	}
	@media (hover: hover) {
		.grid a:hover img {
			transform: scale(1.04);
		}
	}
	.name {
		font-size: 1.125rem;
		font-weight: 650;
		line-height: 1.3;
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	@media (hover: hover) {
		.grid a:hover .name {
			color: var(--accent);
		}
	}
	.meta {
		display: flex;
		gap: 0.4rem;
		min-width: 0;
		color: var(--muted);
		font-size: 0.95rem;
	}
	.meta span + span::before {
		content: '·';
		margin-right: 0.4rem;
	}
	.original {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	@media (max-width: 40rem) {
		.recent ul {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
		.rname {
			font-size: 0.875rem;
		}
		.rkind {
			font-size: 0.75rem;
		}
		.hero {
			padding: 2.5rem 0 2rem;
		}
		.grid {
			/* Two per row on every phone, even 320 px ones. */
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 1.75rem 0.9rem;
		}
		.name {
			font-size: 1rem;
		}
		.meta {
			font-size: 0.85rem;
		}
		.badge {
			left: 0.5rem;
			bottom: 0.5rem;
			padding: 0.25rem 0.6rem;
			font-size: 0.8rem;
		}
	}
</style>
