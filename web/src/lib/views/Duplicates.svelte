<script>
	// Globaler Duplikat-Report (L-02, REQ-109): zeigt, welche Attribute von
	// welchen aktiven Verträgen geteilt werden (z. B. doppelter
	// Versicherungsschutz). Gleiche Matching-Regeln wie der Pro-Vertrag-Hinweis
	// (REQ-095) — die Gruppierung liegt pure im Backend (core.FindDuplicateGroups).
	import { onMount } from 'svelte'
	import { api } from '../api.js'
	import { navigate } from '../router.js'
	import { formatCost, formatAttrValue } from '../format.js'

	let groups = $state(null)
	let loading = $state(true)
	let error = $state('')

	onMount(() => {
		load()
	})

	async function load() {
		loading = true
		error = ''
		try {
			const data = await api.duplicateGroups()
			groups = data.groups || []
		} catch (err) {
			error = err.message
		} finally {
			loading = false
		}
	}

	function typeLabel(t) {
		if (t === 'number') return 'Zahl'
		if (t === 'date') return 'Datum'
		return 'Text'
	}

	function open(id) {
		navigate('/contract/' + id)
	}
</script>

<section class="duplicates">
	<h2>Duplikate</h2>
	<p class="muted intro">
		Verträge, die sich ein Attribut teilen — z. B. doppelter Versicherungsschutz.
	</p>

	{#if loading}
		<p class="muted center">Lädt …</p>
	{:else if error}
		<p class="error center">{error}</p>
	{:else if groups.length === 0}
		<p class="empty">Keine Duplikate gefunden 🎉</p>
	{:else}
		{#each groups as group (group.attribute.key + group.attribute.type + group.attribute.value)}
			<div class="group">
				<div class="attr-header">
					<span class="attr-key">{group.attribute.key}:</span>
					<span class="attr-value">{formatAttrValue(group.attribute)}</span>
					<span class="attr-type">{typeLabel(group.attribute.type)}</span>
				</div>
				<ul class="contracts">
					{#each group.contracts as contract (contract.id)}
						<li>
							<button class="contract-link" onclick={() => open(contract.id)}>
								<span class="name">{contract.name}</span>
								{#if contract.provider}<span class="provider">{contract.provider}</span>{/if}
								<span class="cost">{formatCost(contract.cost)}</span>
							</button>
						</li>
					{/each}
				</ul>
			</div>
		{/each}
	{/if}
</section>

<style>
	.duplicates {
		padding: 1rem;
	}
	h2 {
		margin: 0 0 0.5rem;
	}
	.intro {
		margin: 0 0 1.5rem;
	}
	.group {
		margin-bottom: 1rem;
		padding: 1rem 1.25rem;
		border-radius: 12px;
		background: var(--card);
		border: 1px solid var(--border);
	}
	.attr-header {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin-bottom: 0.75rem;
		flex-wrap: wrap;
	}
	.attr-key {
		font-weight: 700;
	}
	.attr-value {
		font-weight: 600;
	}
	.attr-type {
		font-size: 0.75rem;
		color: var(--muted);
		border: 1px solid var(--border);
		border-radius: 999px;
		padding: 0.1rem 0.5rem;
	}
	.contracts {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
	}
	.contract-link {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		width: 100%;
		border: none;
		background: transparent;
		color: var(--text);
		padding: 0.5rem 0.6rem;
		border-radius: 8px;
		cursor: pointer;
		font-size: 0.95rem;
		text-align: left;
	}
	.contract-link:hover {
		background: var(--bg);
	}
	.contract-link .name {
		font-weight: 600;
	}
	.contract-link .provider {
		color: var(--muted);
		font-size: 0.85rem;
		flex: 1;
	}
	.contract-link .cost {
		margin-left: auto;
		font-variant-numeric: tabular-nums;
	}
	.empty {
		text-align: center;
		padding: 3rem 0;
		font-size: 1.05rem;
	}
	.muted {
		color: var(--muted);
	}
	.error {
		color: var(--danger);
	}
	.center {
		text-align: center;
		padding: 2rem 0;
	}
</style>