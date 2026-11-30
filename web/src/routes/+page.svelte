<script lang="ts">
	import { api } from '#lib/api.ts';

	const health = api<{ status: string }>('/health');
</script>

<h1>weebs</h1>

{#await health}
	<p>Connecting…</p>
{:then}
	<p>Server is up.</p>
{:catch error}
	<p>Server unreachable: {error.message}</p>
{/await}
