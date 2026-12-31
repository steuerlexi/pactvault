<script>
	import { searchIcons } from '../icons.js'
	import Icon from './Icon.svelte'

	let { value = '', onselect } = $props()

	let query = $state('')
	let results = $state([])
	let loading = $state(false)
	let searched = $state(false)
	let debounceTimer = null

	async function doSearch() {
		const q = query.trim()
		if (!q) {
			results = []
			searched = false
			return
		}
		loading = true
		results = await searchIcons(q)
		loading = false
		searched = true
	}

	function onInput() {
		clearTimeout(debounceTimer)
		debounceTimer = setTimeout(doSearch, 300)
	}

	function pick(name) {
		onselect?.(name)
	}
</script>

<div class="icon-picker">
	<input
		type="text"
		bind:value={query}
		oninput={onInput}
		placeholder="Icon suchen (z.B. netflix, shield, bank) …"
		aria-label="Icon suchen"
	/>

	{#if loading}
		<p class="muted small">Suche …</p>
	{:else if searched && results.length === 0}
		<p class="muted small">Keine Treffer für „{query}“.</p>
	{:else if results.length > 0}
		<div class="icon-grid">
			{#each results as name (name)}
				<button
					type="button"
					class="icon-cell"
					class:active={value === name}
					onclick={() => pick(name)}
					title={name}
				>
					<Icon name={name} size={28} />
				</button>
			{/each}
		</div>
	{/if}

	{#if value}
		<p class="selected small">
			Ausgewählt: <code>{value}</code>
			<button type="button" class="clear-btn" onclick={() => pick('')}>entfernen</button>
		</p>
	{/if}
</div>

<style>
	.icon-picker {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}
	.icon-picker input {
		padding: 0.5rem 0.75rem;
		border-radius: 8px;
		border: 1px solid var(--border, #ccc);
		font-size: 0.95rem;
		width: 100%;
		box-sizing: border-box;
	}
	.icon-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(44px, 1fr));
		gap: 0.4rem;
		max-height: 220px;
		overflow-y: auto;
		padding: 0.25rem;
		border: 1px solid var(--border, #eee);
		border-radius: 8px;
	}
	.icon-cell {
		display: flex;
		align-items: center;
		justify-content: center;
		aspect-ratio: 1;
		border: 1px solid transparent;
		border-radius: 8px;
		background: transparent;
		cursor: pointer;
		padding: 0.25rem;
	}
	.icon-cell:hover {
		background: var(--hover, rgba(0, 0, 0, 0.06));
	}
	.icon-cell.active {
		border-color: var(--accent, #4f6df5);
		background: var(--accent-soft, rgba(79, 109, 245, 0.12));
	}
	.selected {
		margin: 0;
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}
	.clear-btn {
		border: none;
		background: transparent;
		color: var(--accent, #4f6df5);
		cursor: pointer;
		text-decoration: underline;
		padding: 0;
		font-size: inherit;
	}
	.small {
		font-size: 0.8rem;
		margin: 0;
	}
	.muted {
		opacity: 0.7;
	}
</style>