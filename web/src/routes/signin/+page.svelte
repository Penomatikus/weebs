<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ApiError } from '#lib/api.ts';
	import { errorMessage } from '#lib/de.ts';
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
					? 'Benutzername, E-Mail oder Passwort ist falsch.'
					: errorMessage(err);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>Anmelden · weebs</title>
</svelte:head>

<section>
	<h1>Anmelden</h1>
	<form onsubmit={submit}>
		<label>
			Benutzername oder E-Mail
			<input bind:value={login} name="login" autocomplete="username" required />
		</label>
		<label>
			Passwort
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
		<button disabled={busy}>Anmelden</button>
	</form>
</section>

<style>
	section {
		max-width: 22rem;
		margin: 3rem auto;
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
