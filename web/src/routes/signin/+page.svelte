<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ApiError } from '#lib/api.ts';
	import { signIn } from '#lib/session.ts';

	let login = $state('');
	let password = $state('');
	let error = $state('');
	let busy = $state(false);

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		error = '';
		try {
			await signIn(login, password);
			await goto(resolve('/'));
		} catch (err) {
			error =
				err instanceof ApiError && err.status === 401
					? 'Wrong username, email or password.'
					: 'Something went wrong. Please try again.';
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>Sign in · weebs</title>
</svelte:head>

<main>
	<h1>Sign in</h1>
	<form onsubmit={submit}>
		<label>
			Username or email
			<input bind:value={login} name="login" autocomplete="username" required />
		</label>
		<label>
			Password
			<input
				bind:value={password}
				name="password"
				type="password"
				autocomplete="current-password"
				required
			/>
		</label>
		{#if error}
			<p role="alert">{error}</p>
		{/if}
		<button disabled={busy}>Sign in</button>
	</form>
</main>

<style>
	main {
		max-width: 22rem;
		margin: 4rem auto;
		padding: 0 1rem;
		font-family: system-ui, sans-serif;
	}
	form {
		display: grid;
		gap: 1rem;
	}
	label {
		display: grid;
		gap: 0.25rem;
	}
	input,
	button {
		font: inherit;
		padding: 0.5rem;
	}
	[role='alert'] {
		color: #b00020;
		margin: 0;
	}
</style>
