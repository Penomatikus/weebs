<script lang="ts">
	import { resolve } from '$app/paths';
	import AddToEntries from '#lib/AddToEntries.svelte';
	import Summary from '#lib/Summary.svelte';
	import { durationLabel, episodesLabel, formatDate, releaseLabel, seasonsLabel } from '#lib/de.ts';
	import {
		episodeLabel,
		rememberTitle,
		soundtrackLinks,
		year,
		type Season,
		type StreamingLink
	} from '#lib/titles.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	let title = $derived(data.title);

	// Remember the Title once the page shows it; a preloaded page never runs
	// this. Failing to remember it doesn't matter to the page.
	$effect(() => {
		rememberTitle(title).catch(() => {});
	});
	let episodeCount = $derived(title.seasons.reduce((n, s) => n + s.episodes.length, 0));
	/** Today as YYYY-MM-DD, to tell released Movies from upcoming ones. */
	const today = new Date().toISOString().slice(0, 10);

	/** "22 Folgen · 2 Parts · je 24min · ab 29.09.2023" for a Season that has Episodes. */
	function seasonMeta(season: Season): string {
		const parts = [episodesLabel(season.episodes.length)];
		if (season.parts) {
			parts.push(`${season.parts} Parts`);
		}
		if (season.episodeRuntime) {
			parts.push(`je ${durationLabel(season.episodeRuntime)}`);
		}
		if (season.startDate) {
			parts.push(`ab ${formatDate(season.startDate)}`);
		}
		return parts.join(' · ');
	}

	/**
	 * What to search music services for: the Season's name, or the Title's
	 * where TMDB only has a generic one such as "Staffel 1".
	 */
	function soundtrackName(season: Season): string {
		return /^Staffel \d+$/.test(season.name) ? title.name : season.name;
	}

	/** "Erschienen am 16.10.2020 · 1h 57min" for a Movie. */
	function movieMeta(): string {
		return [releaseLabel(title.startDate, today), durationLabel(title.runtime)]
			.filter(Boolean)
			.join(' · ');
	}
</script>

<svelte:head>
	<title>{title.name} · weebs</title>
</svelte:head>

{#snippet soundtrack(name: string)}
	<div class="streaming">
		<span class="label">Soundtrack</span>
		{#each soundtrackLinks(name) as l (l.site)}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- external site -->
			<a class="site music" href={l.url} target="_blank" rel="noreferrer">
				<svg class="brand" viewBox="0 0 24 24" aria-hidden="true">
					<path d={l.icon.path} fill="#{l.icon.hex}" />
				</svg>
				{l.site}
			</a>
		{/each}
	</div>
{/snippet}

{#snippet streaming(links: StreamingLink[])}
	{#if links.length === 0}
		<p class="nostream">Kein Streaming-Angebot bekannt</p>
	{:else}
		<div class="streaming">
			<span class="label">Ansehen auf</span>
			{#each links as l (`${l.site} ${l.url}`)}
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- external site -->
				<a class="site" href={l.url} target="_blank" rel="noreferrer">
					{#if l.logoUrl}<img class="logo" src={l.logoUrl} alt="" loading="lazy" />{/if}
					{l.site}
					<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 17 17 7M8 7h9v9" /></svg>
				</a>
			{/each}
			{#if title.streamingByJustWatch}
				<span class="credit">
					Daten von
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- external site -->
					<a href="https://www.justwatch.com/de" target="_blank" rel="noreferrer">JustWatch</a>
				</span>
			{/if}
		</div>
	{/if}
{/snippet}

<article>
	<header class="hero">
		{#if title.coverUrl}
			<div class="backdrop" style:background-image="url({title.coverUrl})"></div>
		{/if}
		<div class="hero-body">
			{#if title.coverUrl}
				<img class="cover" src={title.coverUrl} alt="" />
			{:else}
				<div class="cover nocover">{title.name.slice(0, 1)}</div>
			{/if}
			<div class="info">
				<h1>{title.name}</h1>
				{#if title.originalName !== title.name}
					<p class="original">{title.originalName}</p>
				{/if}
				<div class="chips">
					{#if title.movie}
						<span class="chip chip-accent">Film</span>
						{#if title.startDate}<span class="chip">{formatDate(title.startDate)}</span>{/if}
						{#if title.runtime}<span class="chip">{durationLabel(title.runtime)}</span>{/if}
					{:else}
						<span class="chip chip-accent">{seasonsLabel(title.seasons.length)}</span>
						{#if episodeCount > 0}<span class="chip">{episodesLabel(episodeCount)}</span>{/if}
						{#if year(title.startDate)}<span class="chip">seit {year(title.startDate)}</span>{/if}
					{/if}
				</div>
				<div class="add">
					<AddToEntries {title} groups={data.groups} entries={data.entries} />
				</div>
			</div>
		</div>
	</header>

	{#if title.movie}
		<section>
			<h2>Film</h2>
			<div class="season">
				<div class="season-head">
					{#if title.coverUrl}
						<img class="thumb" src={title.coverUrl} alt="" loading="lazy" />
					{:else}
						<div class="thumb nocover">{title.name.slice(0, 1)}</div>
					{/if}
					<div class="season-info">
						<span class="eyebrow">Film</span>
						<h3>{title.name}</h3>
						<p class="meta">{movieMeta()}</p>
					</div>
					<div class="season-more">
						{#if title.summary}<Summary text={title.summary} />{/if}
						{@render streaming(title.streaming)}
						{@render soundtrack(title.name)}
					</div>
				</div>
			</div>
		</section>
	{/if}

	{#if title.seasons.length > 0}
		<section>
			<h2>Staffeln</h2>
			<ol class="seasons">
				{#each title.seasons as season, i (season.id)}
					<li class="season">
						<div class="season-head">
							{#if season.coverUrl}
								<img class="thumb" src={season.coverUrl} alt="" loading="lazy" />
							{:else}
								<div class="thumb nocover">{i + 1}</div>
							{/if}
							<div class="season-info">
								<span class="eyebrow">Staffel {i + 1}</span>
								<h3>{season.name}</h3>
								<p class="meta">
									{#if season.episodes.length === 0}
										<span class="chip chip-accent">Angekündigt</span>
										{#if season.startDate}für {formatDate(season.startDate)}{/if}
									{:else}
										{seasonMeta(season)}
									{/if}
								</p>
							</div>
							<div class="season-more">
								{#if season.summary}<Summary text={season.summary} />{/if}
								{@render streaming(season.streaming)}
								{@render soundtrack(soundtrackName(season))}
							</div>
						</div>
						{#if season.episodes.length > 0}
							<details>
								<summary>
									<span class="when-closed">Folgen anzeigen</span>
									<span class="when-open">Folgen ausblenden</span>
									<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m6 9 6 6 6-6" /></svg>
								</summary>
								<div class="ephead" class:split={season.parts} aria-hidden="true">
									<span>Nr.</span>
									<span>Titel</span>
									{#if season.parts}<span>Season Part</span>{/if}
									<span>Länge</span>
									<span>Datum</span>
								</div>
								<ol class="episodes" class:split={season.parts}>
									{#each season.episodes as ep (ep.number)}
										<li>
											<span class="epnum">{ep.number}</span>
											<span class="eptitle" class:untitled={!ep.title}>{episodeLabel(ep)}</span>
											<span class="epmeta">
												{#if season.parts}<span class="part">Part {ep.part}</span>{/if}
												<span class="runtime">{durationLabel(ep.runtime)}</span>
												<span class="airdate">{formatDate(ep.airDate)}</span>
											</span>
										</li>
									{/each}
								</ol>
							</details>
						{/if}
					</li>
				{/each}
			</ol>
		</section>
	{/if}

	{#if title.related.length > 0}
		<section>
			<h2>Verwandte Titel</h2>
			<ul class="related">
				{#each title.related as r (r.id)}
					<li>
						<a href={resolve('/titles/[id]', { id: r.id })}>
							{#if r.coverUrl}
								<img src={r.coverUrl} alt="" loading="lazy" />
							{:else}
								<div class="nocover">{r.name.slice(0, 1)}</div>
							{/if}
							<span class="name">{r.name}</span>
							<span class="meta">
								{[r.movie ? 'Film' : 'Serie', year(r.startDate)].filter(Boolean).join(' · ')}
							</span>
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/if}
</article>

<style>
	/* A poster header without a card: the blurred cover art behind it fades
	   into the page on every side, the cover stands at full size, and beside
	   it the name, chips and Hinzufügen button. */
	.hero {
		position: relative;
		overflow: hidden;
		/* Pulled out to the page's edges; the space beneath belongs to the
		   header so the cover's and button's shadows aren't cut off. */
		margin: -1.5rem -1.25rem 0;
		isolation: isolate;
	}
	.backdrop {
		position: absolute;
		inset: -60px -40px 0;
		z-index: -2;
		background-size: cover;
		background-position: center;
		filter: blur(40px) saturate(1.4);
		opacity: 0.6;
	}
	/* Fades the backdrop into the page. Its own layer, so the blur and the
	   backdrop's opacity leave the page colour at the edges solid. */
	.hero::after {
		content: '';
		position: absolute;
		inset: 0;
		z-index: -1;
		pointer-events: none;
		background:
			linear-gradient(90deg, var(--bg), transparent 15%, transparent 85%, var(--bg)),
			linear-gradient(
				180deg,
				transparent 0%,
				color-mix(in srgb, var(--bg) 55%, transparent) 40%,
				var(--bg) 92%
			);
	}
	.hero-body {
		display: flex;
		gap: 2.5rem;
		align-items: flex-end;
		padding: 2.5rem 1.25rem 3rem;
	}
	.cover {
		flex: none;
		width: 16rem;
		aspect-ratio: 2 / 3;
		object-fit: cover;
		border-radius: var(--radius);
		box-shadow:
			var(--shadow-lg),
			0 0 0 1px rgb(255 255 255 / 0.08);
	}
	.nocover {
		display: grid;
		place-items: center;
		background: var(--gradient);
		color: rgb(255 255 255 / 0.85);
		font-size: 3rem;
		font-weight: 800;
	}
	.info {
		display: grid;
		justify-items: start;
		gap: 0.75rem;
		min-width: 0;
	}
	h1 {
		margin: 0;
		font-size: clamp(1.8rem, 4.5vw, 2.9rem);
		font-weight: 800;
		line-height: 1.1;
		letter-spacing: -0.02em;
		text-wrap: balance;
	}
	.original {
		margin: -0.3rem 0 0;
		color: var(--muted);
		font-size: 1.05rem;
		text-wrap: balance;
	}
	.add {
		margin-top: 0.5rem;
	}
	.add > :global(.btn) {
		min-width: 14rem;
		min-height: 3rem;
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 0.4rem;
	}
	.streaming {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.4rem;
	}
	.label {
		margin-right: 0.2rem;
		color: var(--muted);
		font-size: 0.85rem;
	}
	.site {
		display: inline-flex;
		align-items: center;
		gap: 0.25rem;
		padding: 0.3rem 0.5rem 0.3rem 0.75rem;
		border-radius: 999px;
		border: 1px solid var(--line);
		background: var(--surface);
		color: var(--fg);
		font-size: 0.85rem;
		font-weight: 600;
		text-transform: capitalize;
		transition:
			border-color 0.15s,
			color 0.15s;
	}
	.credit {
		margin-left: 0.25rem;
		color: var(--muted);
		font-size: 0.75rem;
	}
	.credit a {
		color: inherit;
		text-decoration: underline;
	}
	.site .logo {
		width: 1.35rem;
		height: 1.35rem;
		margin-left: -0.4rem;
		border-radius: 0.35rem;
	}
	.music {
		padding-right: 0.75rem;
		font-weight: 500;
	}
	.site svg.brand {
		width: 1.1rem;
		height: 1.1rem;
		margin-left: -0.2rem;
		stroke: none;
	}
	.nostream {
		margin: 0;
		color: var(--muted);
		font-size: 0.85rem;
		font-style: italic;
	}
	@media (hover: hover) {
		.site:hover {
			border-color: var(--accent);
			color: var(--accent);
		}
	}
	.site svg {
		width: 0.9rem;
		height: 0.9rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	section {
		margin-bottom: 2.5rem;
	}
	h2 {
		margin: 0 0 1rem;
		font-size: 1.35rem;
		font-weight: 700;
	}
	.seasons {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		gap: 0.9rem;
	}
	.season {
		padding: 1rem;
		border-radius: var(--radius);
		background: var(--surface);
		border: 1px solid var(--line);
		box-shadow: var(--shadow-sm);
	}
	/* Cover beside the name and dates; the summary and streaming sites below
	   those, and on phones across the whole card. */
	.season-head {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr);
		gap: 0.6rem 1rem;
		align-items: start;
	}
	.season-head > .thumb {
		grid-row: 1 / span 2;
	}
	.season-info {
		grid-column: 2;
		grid-row: 1;
	}
	.season-more {
		grid-column: 2;
		grid-row: 2;
		display: grid;
		gap: 0.6rem;
		min-width: 0;
	}
	/* About as tall as the card's text: the name, dates, summary and links
	   beside it. On phones as large as the cover at the top of the page. */
	.thumb {
		flex: none;
		width: 10rem;
		aspect-ratio: 2 / 3;
		object-fit: cover;
		border-radius: var(--radius-sm);
	}
	.thumb.nocover {
		font-size: 3rem;
	}
	.season-info {
		display: grid;
		gap: 0.35rem;
		min-width: 0;
	}
	.eyebrow {
		color: var(--accent);
		font-size: 0.75rem;
		font-weight: 700;
		letter-spacing: 0.06em;
		text-transform: uppercase;
	}
	h3 {
		margin: 0;
		font-size: 1.1rem;
		font-weight: 650;
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.4rem;
		margin: 0;
		color: var(--muted);
		font-size: 0.9rem;
	}
	details {
		margin-top: 0.85rem;
		border-top: 1px solid var(--line);
	}
	summary {
		display: flex;
		align-items: center;
		gap: 0.35rem;
		width: fit-content;
		margin-top: 0.75rem;
		padding: 0.35rem 0.75rem;
		border-radius: 999px;
		background: var(--surface-2);
		color: var(--fg);
		font-size: 0.875rem;
		font-weight: 600;
		cursor: pointer;
		list-style: none;
		user-select: none;
		transition: background 0.15s;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	@media (hover: hover) {
		summary:hover {
			background: var(--accent-soft);
			color: var(--accent);
		}
	}
	summary svg {
		width: 1rem;
		height: 1rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 2.2;
		stroke-linecap: round;
		stroke-linejoin: round;
		transition: transform 0.2s var(--ease);
	}
	details[open] .when-closed,
	details:not([open]) .when-open {
		display: none;
	}
	details[open] summary svg {
		transform: rotate(180deg);
	}
	.episodes {
		list-style: none;
		padding: 0;
		margin: 0.25rem 0 0;
		max-height: 28rem;
		overflow-y: auto;
		scrollbar-width: thin;
	}
	/* Nr. · Titel · (Season Part) · Länge · Datum */
	.episodes li,
	.ephead {
		display: grid;
		grid-template-columns: 2.5rem 1fr 4.5rem 6rem;
		align-items: center;
		gap: 0.75rem;
		padding: 0.5rem 0.5rem;
		border-radius: var(--radius-sm);
	}
	.episodes.split li,
	.ephead.split {
		grid-template-columns: 2.5rem 1fr 6.5rem 4.5rem 6rem;
	}
	.ephead {
		margin-top: 0.75rem;
		padding-block: 0.25rem;
		color: var(--muted);
		font-size: 0.75rem;
		font-weight: 600;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}
	.ephead span:first-child {
		text-align: right;
	}
	.ephead span:last-child {
		text-align: right;
	}
	.epmeta {
		display: contents;
	}
	.part {
		justify-self: start;
		padding: 0.1rem 0.5rem;
		border-radius: 999px;
		background: var(--accent-soft);
		color: var(--accent);
		font-size: 0.75rem;
		font-weight: 600;
		white-space: nowrap;
	}
	.episodes li:nth-child(odd) {
		background: var(--surface-2);
	}
	.epnum {
		color: var(--muted);
		font-weight: 600;
		font-variant-numeric: tabular-nums;
		text-align: right;
	}
	.eptitle {
		min-width: 0;
	}
	.untitled {
		color: var(--muted);
	}
	.airdate,
	.runtime {
		color: var(--muted);
		font-size: 0.85rem;
		font-variant-numeric: tabular-nums;
	}
	.airdate {
		text-align: right;
	}
	.related {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(8.5rem, 1fr));
		gap: 1.25rem 1rem;
	}
	.related a {
		display: grid;
		gap: 0.15rem;
		color: inherit;
	}
	.related img,
	.related .nocover {
		width: 100%;
		aspect-ratio: 2 / 3;
		object-fit: cover;
		margin-bottom: 0.4rem;
		border-radius: var(--radius);
		box-shadow: var(--shadow-sm);
		transition:
			transform 0.25s var(--ease),
			box-shadow 0.25s var(--ease);
	}
	@media (hover: hover) {
		.related a:hover img,
		.related a:hover .nocover {
			transform: translateY(-3px);
			box-shadow: var(--shadow);
		}
	}
	.related .name {
		font-weight: 600;
		font-size: 0.9rem;
		line-height: 1.3;
	}
	@media (hover: hover) {
		.related a:hover .name {
			color: var(--accent);
		}
	}
	.related .meta {
		font-size: 0.8rem;
	}
	@media (pointer: coarse) {
		.site,
		summary {
			min-height: 2.5rem;
		}
	}
	@media (max-width: 40rem) {
		.season-head > .thumb {
			grid-row: 1;
			width: 8rem;
		}
		.thumb.nocover {
			font-size: 2.5rem;
		}
		.season-more {
			grid-column: 1 / -1;
		}
		/* Phones scroll the page, not a box inside it. */
		.episodes {
			max-height: none;
		}
		/* The poster header stacked and centred: cover on top (narrower only
		   where the screen is), the name and chips beneath, and Hinzufügen
		   across the width, within reach of a thumb. */
		.hero::after {
			background: linear-gradient(
				180deg,
				transparent 0%,
				color-mix(in srgb, var(--bg) 55%, transparent) 40%,
				var(--bg) 80%
			);
		}
		.hero-body {
			flex-direction: column;
			align-items: center;
			gap: 1.25rem;
			padding: 2rem 1.25rem 2.5rem;
			text-align: center;
		}
		.cover {
			width: min(16rem, 100%);
		}
		.info {
			justify-items: center;
			gap: 0.5rem;
		}
		h1 {
			font-size: 1.65rem;
			line-height: 1.15;
		}
		.original {
			margin-top: -0.15rem;
			font-size: 0.95rem;
		}
		.chips {
			justify-content: center;
		}
		.add {
			justify-self: stretch;
			margin-top: 0.75rem;
		}
		.add > :global(.btn) {
			width: 100%;
		}
		/* Title on the first line; part, runtime and date beneath it. */
		.ephead {
			display: none;
		}
		.episodes {
			margin-top: 0.75rem;
		}
		.episodes li,
		.episodes.split li {
			grid-template-columns: 2rem 1fr;
			row-gap: 0.2rem;
		}
		.epmeta {
			grid-column: 2;
			display: flex;
			flex-wrap: wrap;
			align-items: center;
			gap: 0.6rem;
		}
		.airdate {
			text-align: left;
		}
	}
</style>
