<script lang="ts">
	/**
	 * The weebs logo: the W mark beside "weebs" with its Japanese reading,
	 * ウィーブ, beneath. The mark is as tall as both lines together. `size`
	 * scales the whole logo through its font size.
	 */
	let { size = '1rem', wordmark = true }: { size?: string; wordmark?: boolean } = $props();
</script>

<span class="logo" style:font-size={size}>
	<svg class="mark" viewBox="0 0 64 64" aria-hidden="true">
		<defs>
			<linearGradient id="weebs-mark" x1="0" y1="0" x2="1" y2="1">
				<stop offset="0" stop-color="#6d4aff" />
				<stop offset="1" stop-color="#ff4f9a" />
			</linearGradient>
		</defs>
		<rect width="64" height="64" rx="16" fill="url(#weebs-mark)" />
		<path
			d="M14 21 L22 44 L32 29 L42 44 L50 21"
			fill="none"
			stroke="#fff"
			stroke-width="6"
			stroke-linecap="round"
			stroke-linejoin="round"
		/>
	</svg>
	{#if wordmark}
		<span class="words">
			<span class="latin">weebs</span>
			<span class="kana" lang="ja">ウィーブ</span>
		</span>
	{:else}
		<span class="sr-only">weebs</span>
	{/if}
</span>

<style>
	.logo {
		display: inline-flex;
		align-items: center;
		gap: 0.45em;
		color: var(--fg);
		line-height: 1;
	}
	/* As tall as "weebs" and ウィーブ together. */
	.mark {
		flex: none;
		width: 2.15em;
		height: 2.15em;
	}
	.words {
		display: inline-grid;
		gap: 0.2em;
	}
	.latin {
		font-size: 1.3em;
		font-weight: 800;
		letter-spacing: -0.04em;
	}
	/* Spread across the width of "weebs", in the mark's gradient. */
	.kana {
		font-family: 'Hiragino Sans', 'Yu Gothic UI', 'Noto Sans JP', 'Noto Sans CJK JP', sans-serif;
		font-size: 0.6em;
		font-weight: 700;
		text-align: justify;
		text-align-last: justify;
		background: var(--gradient);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
	}
</style>
