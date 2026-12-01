<script lang="ts">
	import { resolve } from '$app/paths';
	import { seasonsLabel } from '#lib/de.ts';
	import { year } from '#lib/titles.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>{data.query ? `${data.query} · weebs` : 'weebs'}</title>
</svelte:head>

<!-- SvelteKit turns a GET form into a client-side navigation to /?q=… -->
<form method="GET" action={resolve('/')}>
	<input
		value={data.query}
		type="search"
		name="q"
		placeholder="Anime suchen, z. B. Frieren"
		aria-label="Suche"
	/>
	<button>Suchen</button>
</form>

{#if data.error}
	<p role="alert">{data.error}</p>
{:else if data.query && data.results.length === 0}
	<p>Nichts gefunden für „{data.query}“.</p>
{/if}

<ul>
	{#each data.results as r (r.id)}
		<li>
			<a href={resolve('/titles/[id]', { id: r.id })}>
				{#if r.coverUrl}
					<img src={r.coverUrl} alt="" loading="lazy" />
				{:else}
					<div class="nocover"></div>
				{/if}
				<span class="name">{r.name}</span>
				{#if r.originalName !== r.name}
					<span class="original">{r.originalName}</span>
				{/if}
				<span class="meta">
					{r.movie ? 'Film' : seasonsLabel(r.seasons)}
					{#if year(r.startDate)}· {year(r.startDate)}{/if}
				</span>
			</a>
		</li>
	{/each}
</ul>

<style>
	form {
		display: flex;
		gap: 0.5rem;
		margin: 1rem 0 1.5rem;
	}
	input {
		flex: 1;
		font: inherit;
		padding: 0.6rem 0.75rem;
	}
	button {
		font: inherit;
		padding: 0.6rem 1rem;
	}
	ul {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(9.5rem, 1fr));
		gap: 1.25rem 1rem;
	}
	a {
		display: grid;
		gap: 0.25rem;
		text-decoration: none;
		color: inherit;
	}
	img,
	.nocover {
		width: 100%;
		aspect-ratio: 2 / 3;
		object-fit: cover;
		border-radius: 0.4rem;
		background: var(--line);
	}
	.name {
		font-weight: 600;
	}
	.meta,
	.original {
		color: var(--muted);
		font-size: 0.9rem;
	}
	.original {
		font-style: italic;
	}
</style>
