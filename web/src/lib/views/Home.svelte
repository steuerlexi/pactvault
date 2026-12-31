<script>
	import { onMount } from 'svelte'
	import { api } from '../api.js'
	import ContractTile from './ContractTile.svelte'

	let contracts = $state([])
	let categories = $state([])
	let loading = $state(true)
	let error = $state('')

	// Filter-Zustand
	let category = $state('')
	let status = $state('')
	let q = $state('') // Eingabefeld (sofort)
	let debouncedQ = $state('') // entprellt → wird zum Laden genutzt

	let searchTimer = null
	function onSearchInput() {
		clearTimeout(searchTimer)
		searchTimer = setTimeout(() => {
			debouncedQ = q
		}, 250)
	}

	const categoryColor = $derived(
		Object.fromEntries(categories.map((c) => [c.name, c.color]))
	)

	async function load() {
		loading = true
		error = ''
		try {
			contracts = (await api.listContracts({ category, status, q: debouncedQ })) || []
		} catch (err) {
			error = err.message
			contracts = []
		} finally {
			loading = false
		}
	}

	onMount(async () => {
		try {
			categories = (await api.listCategories()) || []
		} catch {
			/* Kategorien sind optional für Filter */
		}
	})

	// Lädt (neu), wenn sich ein Filter ändert (und beim ersten Render).
	$effect(() => {
		void category
		void status
		void debouncedQ
		load()
	})
</script>

<section class="home">
	<header class="head">
		<h2>Verträge</h2>
		<span class="count muted">{contracts.length}</span>
	</header>

	<div class="filters">
		<input
			class="search"
			type="search"
			placeholder="Suche nach Name oder Anbieter …"
			bind:value={q}
			oninput={onSearchInput}
		/>
		<select bind:value={category}>
			<option value="">Alle Kategorien</option>
			{#each categories as c (c.name)}
				<option value={c.name}>{c.name}</option>
			{/each}
		</select>
		<select bind:value={status}>
			<option value="">Alle Status</option>
			<option value="active">aktiv</option>
			<option value="cancelled">gekündigt</option>
			<option value="pending">ausstehend</option>
		</select>
	</div>

	{#if loading}
		<p class="muted center">Lädt …</p>
	{:else if error}
		<p class="error center">{error}</p>
	{:else if contracts.length === 0}
		<p class="muted center">
			{q || category || status ? 'Keine Treffer.' : 'Noch keine Verträge — Anlegen folgt in C-04.'}
		</p>
	{:else}
		<div class="grid">
			{#each contracts as c (c.id)}
				<ContractTile contract={c} categoryColor={categoryColor[c.category]} />
			{/each}
		</div>
	{/if}
</section>

<style>
	.home {
		padding: 1rem;
	}
	.head {
		display: flex;
		align-items: baseline;
		gap: 0.5rem;
	}
	.head h2 {
		margin: 0;
	}
	.count {
		font-size: 0.9rem;
	}
	.filters {
		display: flex;
		gap: 0.5rem;
		margin: 0.75rem 0 1rem;
		flex-wrap: wrap;
	}
	.search {
		flex: 1;
		min-width: 12rem;
	}
	.search,
	select {
		padding: 0.5rem 0.65rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--card);
		color: var(--text);
		font-size: 0.95rem;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(17rem, 1fr));
		gap: 0.75rem;
	}
	.center {
		text-align: center;
		padding: 2rem 0;
	}
	.muted {
		color: var(--muted);
	}
	.error {
		color: var(--danger);
	}
</style>