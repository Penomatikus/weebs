<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import InviteBox from '#lib/InviteBox.svelte';
	import { errorMessage } from '#lib/de.ts';
	import { createGroup } from '#lib/groups.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let name = $state('');
	let error = $state('');
	let busy = $state(false);

	async function create(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		error = '';
		try {
			const g = await createGroup(name);
			await goto(resolve('/groups/[id]', { id: String(g.id) }));
		} catch (err) {
			error = errorMessage(err);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>Gruppen · weebs</title>
</svelte:head>

<h1>Gruppen</h1>
<p class="lead">Mit einer Gruppe schaut ihr Anime gemeinsam: eure Liste, eure Pläne.</p>

{#if data.groups.length > 0}
	<ul class="groups">
		{#each data.groups as g (g.id)}
			<li>
				<a href={resolve('/groups/[id]', { id: String(g.id) })}>
					<span class="initial" aria-hidden="true">{g.name.slice(0, 1).toUpperCase()}</span>
					<span class="name">{g.name}</span>
					<span class="members">{g.members === 1 ? '1 Mitglied' : `${g.members} Mitglieder`}</span>
				</a>
			</li>
		{/each}
	</ul>
{:else}
	<p class="empty">Du bist noch in keiner Gruppe. Gründe eine, oder lass dich einladen.</p>
{/if}

<section class="card">
	<h2>Neue Gruppe</h2>
	<form onsubmit={create}>
		<input
			bind:value={name}
			maxlength="40"
			placeholder="Name, z. B. Anime-Abend"
			aria-label="Name der Gruppe"
			required
		/>
		<button class="btn" disabled={busy}>Gründen</button>
	</form>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</section>

<section class="card">
	<h2>Jemanden zu weebs einladen</h2>
	<p class="muted">
		Ein Link, mit dem sich eine Person ein Konto anlegen kann, ohne einer Gruppe beizutreten.
	</p>
	<InviteBox label="Registrierungslink erstellen" />
</section>

<style>
	h1 {
		margin: 0.5rem 0 0.25rem;
		font-size: 2rem;
		font-weight: 800;
	}
	.lead {
		margin: 0 0 1.5rem;
		color: var(--muted);
	}
	.groups {
		list-style: none;
		margin: 0 0 2rem;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(16rem, 1fr));
		gap: 0.9rem;
	}
	.groups a {
		display: grid;
		grid-template-columns: auto 1fr;
		grid-template-rows: auto auto;
		column-gap: 0.9rem;
		align-items: center;
		padding: 1rem;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: var(--surface);
		box-shadow: var(--shadow-sm);
		color: inherit;
		transition:
			transform 0.2s var(--ease),
			box-shadow 0.2s var(--ease);
	}
	@media (hover: hover) {
		.groups a:hover {
			transform: translateY(-2px);
			box-shadow: var(--shadow);
		}
	}
	.initial {
		grid-row: 1 / span 2;
		display: grid;
		place-items: center;
		width: 2.75rem;
		height: 2.75rem;
		border-radius: 0.8rem;
		background: var(--gradient);
		color: var(--on-accent);
		font-size: 1.2rem;
		font-weight: 800;
	}
	.name {
		font-weight: 700;
	}
	.members {
		color: var(--muted);
		font-size: 0.85rem;
	}
	.empty {
		margin: 0 0 2rem;
		padding: 1.25rem;
		border: 1px dashed var(--line);
		border-radius: var(--radius);
		color: var(--muted);
		text-align: center;
	}
	.card {
		margin-bottom: 1.25rem;
		padding: 1.25rem;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: var(--surface);
	}
	.card h2 {
		margin: 0 0 0.75rem;
		font-size: 1.1rem;
	}
	.muted {
		margin: -0.25rem 0 0.75rem;
		color: var(--muted);
		font-size: 0.9rem;
	}
	form {
		display: flex;
		gap: 0.5rem;
		max-width: 32rem;
	}
	input {
		flex: 1;
		min-width: 0;
		padding: 0.6rem 0.85rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-sm);
		background: var(--surface-2);
		font-size: 1rem;
	}
	.error {
		margin: 0.6rem 0 0;
		color: var(--danger);
	}
</style>
