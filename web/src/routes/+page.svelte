<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { currentUser, signOut, type User } from '#lib/session.ts';

	let user = $state<User | null>(null);
	let error = $state('');

	$effect(() => {
		currentUser()
			.then(async (u) => {
				if (u === null) {
					await goto(resolve('/signin'));
				} else {
					user = u;
				}
			})
			.catch((err: Error) => (error = `Server unreachable: ${err.message}`));
	});

	async function leave() {
		await signOut();
		await goto(resolve('/signin'));
	}
</script>

<svelte:head>
	<title>weebs</title>
</svelte:head>

<main>
	<h1>weebs</h1>
	{#if error}
		<p>{error}</p>
	{:else if user}
		<p>Signed in as <strong>{user.username}</strong>.</p>
		<button onclick={leave}>Sign out</button>
	{:else}
		<p>Loading…</p>
	{/if}
</main>

<style>
	main {
		max-width: 40rem;
		margin: 4rem auto;
		padding: 0 1rem;
		font-family: system-ui, sans-serif;
	}
</style>
