<script lang="ts">
	import { resolve } from '$app/paths';
	import { episodesLabel, formatDate, seasonsLabel } from '#lib/de.ts';
	import { episodeLabel, year, type StreamingLink } from '#lib/titles.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	let title = $derived(data.title);
</script>

<svelte:head>
	<title>{title.name} · weebs</title>
</svelte:head>

{#snippet streaming(links: StreamingLink[])}
	{#if links.length > 0}
		<p class="streaming">
			Ansehen auf
			{#each links as l, i (l.url)}
				{#if i > 0},{/if}
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- external site -->
				<a href={l.url} target="_blank" rel="noreferrer">{l.site}</a>
			{/each}
		</p>
	{/if}
{/snippet}

<article>
	<div class="head">
		{#if title.coverUrl}
			<img class="cover" src={title.coverUrl} alt="" />
		{/if}
		<div>
			<h1>{title.name}</h1>
			{#if title.originalName !== title.name}
				<p class="original">{title.originalName}</p>
			{/if}
			<p class="meta">
				{#if title.movie}
					Film{#if title.startDate}
						· {formatDate(title.startDate)}{/if}
				{:else}
					{seasonsLabel(title.seasons.length)}
				{/if}
			</p>
			{@render streaming(title.streaming)}
		</div>
	</div>

	{#each title.seasons as season, i (season.id)}
		<section>
			<h2>
				<span class="num">Staffel {i + 1}</span>
				{season.name}
			</h2>
			<p class="meta">
				{#if season.episodes.length === 0}
					Angekündigt{#if season.startDate}
						für {formatDate(season.startDate)}{/if}, noch keine Folgen
				{:else}
					{episodesLabel(season.episodes.length)}{#if season.startDate}
						· ab {formatDate(season.startDate)}{/if}
				{/if}
			</p>
			{@render streaming(season.streaming)}
			{#if season.episodes.length > 0}
				<details>
					<summary>Folgen</summary>
					<ol>
						{#each season.episodes as ep (ep.number)}
							<li>
								<span class="epnum">{ep.number}</span>
								<span class="eptitle" class:untitled={!ep.title}>{episodeLabel(ep)}</span>
								<span class="airdate">{formatDate(ep.airDate)}</span>
							</li>
						{/each}
					</ol>
				</details>
			{/if}
		</section>
	{/each}

	{#if title.related.length > 0}
		<section>
			<h2>Verwandte Titel</h2>
			<ul class="related">
				{#each title.related as r (r.id)}
					<li>
						<a href={resolve('/titles/[id]', { id: r.id })}>{r.name}</a>
						<span class="meta">
							{r.movie ? 'Film' : 'Serie'}{#if year(r.startDate)}
								· {year(r.startDate)}{/if}
						</span>
					</li>
				{/each}
			</ul>
		</section>
	{/if}
</article>

<style>
	.head {
		display: flex;
		gap: 1.25rem;
		align-items: flex-start;
		margin-bottom: 1.5rem;
	}
	.cover {
		width: 9rem;
		aspect-ratio: 2 / 3;
		object-fit: cover;
		border-radius: 0.4rem;
	}
	h1 {
		margin: 0 0 0.25rem;
	}
	.original {
		margin: 0 0 0.25rem;
		color: var(--muted);
		font-style: italic;
	}
	h2 {
		font-size: 1.15rem;
		margin: 0 0 0.25rem;
	}
	.num {
		color: var(--muted);
		font-weight: 400;
		margin-right: 0.35rem;
	}
	section {
		border-top: 1px solid var(--line);
		padding: 1rem 0;
	}
	.meta {
		color: var(--muted);
		margin: 0;
	}
	.streaming {
		margin: 0.25rem 0 0;
	}
	summary {
		cursor: pointer;
		margin-top: 0.5rem;
	}
	ol {
		list-style: none;
		padding: 0;
		margin: 0.5rem 0 0;
	}
	ol li {
		display: grid;
		grid-template-columns: 2.5rem 1fr auto;
		gap: 0.5rem;
		padding: 0.3rem 0;
		border-bottom: 1px solid var(--line);
	}
	.epnum,
	.airdate {
		color: var(--muted);
		font-variant-numeric: tabular-nums;
	}
	.untitled {
		color: var(--muted);
	}
	.related {
		padding-left: 1.1rem;
		margin: 0.5rem 0 0;
	}
	.related li {
		margin: 0.25rem 0;
	}
	@media (max-width: 30rem) {
		.cover {
			width: 6rem;
		}
	}
</style>
