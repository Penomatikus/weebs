<script lang="ts">
	import EntryList from '#lib/EntryList.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>Meine Liste · weebs</title>
</svelte:head>

<h1>Meine Liste</h1>
<p class="lead">
	Was du für dich schaust. Deine Gruppen sehen diese Einträge, außer denen, die du privat machst.
</p>

<EntryList
	entries={data.entries}
	empty="Deine Liste ist leer. Such einen Anime und füge ihn hinzu."
/>

<style>
	h1 {
		margin: 0.5rem 0 0.25rem;
		font-size: 2rem;
		font-weight: 800;
	}
	.lead {
		margin: 0 0 2rem;
		color: var(--muted);
	}
</style>
