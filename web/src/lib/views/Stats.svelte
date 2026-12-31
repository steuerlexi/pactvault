<script>
	import { onMount } from 'svelte'
	import { api } from '../api.js'
	import { formatCost } from '../format.js'

	let stats = $state(null)
	let loading = $state(true)
	let error = $state('')
	let months = $state(6)

	onMount(() => {
		load()
	})

	async function load() {
		loading = true
		error = ''
		try {
			stats = await api.stats(months)
		} catch (err) {
			error = err.message
		} finally {
			loading = false
		}
	}

	function changeMonths(delta) {
		const newMonths = Math.max(1, Math.min(36, months + delta))
		if (newMonths !== months) {
			months = newMonths
			load()
		}
	}
</script>

<section class="stats">
	<h2>Statistik</h2>

	{#if loading}
		<p class="muted center">Lädt …</p>
	{:else if error}
		<p class="error center">{error}</p>
	{:else if stats}
		<div class="summary">
			<div class="total-card">
				<span class="label">Monatliche Kosten</span>
				<span class="total">{formatCost(stats.monthly_total)}</span>
			</div>
		</div>

		<div class="section">
			<h3>Nach Kategorie</h3>
			{#if stats.by_category.length === 0}
				<p class="muted">Keine aktiven Verträge.</p>
			{:else}
				<div class="category-breakdown">
					{#each stats.by_category as cat (cat.category)}
						<div class="cat-row">
							<span class="cat-color" style:background={cat.color}></span>
							<span class="cat-name">{cat.category}</span>
							<span class="cat-cost">{formatCost(cat.monthly)}</span>
							<div class="cat-bar">
								<div
									class="cat-bar-fill"
									style:width="{(cat.monthly / stats.monthly_total) * 100}%"
									style:background={cat.color}
								></div>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</div>

		<div class="section">
			<div class="forecast-header">
				<h3>Zahlungsprognose</h3>
				<div class="forecast-controls">
					<button onclick={() => changeMonths(-1)} disabled={months <= 1}>−</button>
					<span>{months} Monate</span>
					<button onclick={() => changeMonths(1)} disabled={months >= 36}>+</button>
				</div>
			</div>
			{#if stats.forecast.length === 0}
				<p class="muted">Keine Prognose verfügbar.</p>
			{:else}
				<div class="forecast-list">
					{#each stats.forecast as bucket (bucket.month)}
						<div class="forecast-row">
							<span class="forecast-month">{bucket.month}</span>
							<div class="forecast-bar-container">
								<div
									class="forecast-bar"
									style:width="{(bucket.total / Math.max(...stats.forecast.map((b) => b.total))) * 100}%"
								></div>
							</div>
							<span class="forecast-total">{formatCost(bucket.total)}</span>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	{/if}
</section>

<style>
	.stats {
		padding: 1rem;
	}
	h2 {
		margin: 0 0 1.5rem;
	}
	.summary {
		margin-bottom: 2rem;
	}
	.total-card {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		padding: 1.5rem;
		border-radius: 12px;
		background: var(--card);
		border: 1px solid var(--border);
		text-align: center;
	}
	.total-card .label {
		font-size: 0.9rem;
		color: var(--muted);
		text-transform: uppercase;
		letter-spacing: 0.05em;
	}
	.total-card .total {
		font-size: 2.5rem;
		font-weight: 700;
		color: var(--accent);
	}
	.section {
		margin-bottom: 2rem;
		padding: 1.5rem;
		border-radius: 12px;
		background: var(--card);
		border: 1px solid var(--border);
	}
	.section h3 {
		margin: 0 0 1rem;
		font-size: 1.1rem;
	}
	.category-breakdown {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}
	.cat-row {
		display: grid;
		grid-template-columns: auto 1fr auto;
		gap: 0.75rem;
		align-items: center;
	}
	.cat-color {
		width: 0.75rem;
		height: 0.75rem;
		border-radius: 50%;
	}
	.cat-name {
		font-weight: 600;
	}
	.cat-cost {
		font-variant-numeric: tabular-nums;
		font-weight: 600;
	}
	.cat-bar {
		grid-column: 1 / -1;
		height: 0.5rem;
		background: var(--bg);
		border-radius: 999px;
		overflow: hidden;
	}
	.cat-bar-fill {
		height: 100%;
		transition: width 0.3s ease;
	}
	.forecast-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 1rem;
	}
	.forecast-header h3 {
		margin: 0;
	}
	.forecast-controls {
		display: flex;
		gap: 0.5rem;
		align-items: center;
	}
	.forecast-controls button {
		width: 2rem;
		height: 2rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		cursor: pointer;
		font-size: 1.2rem;
		display: grid;
		place-items: center;
	}
	.forecast-controls button:disabled {
		opacity: 0.4;
		cursor: default;
	}
	.forecast-controls span {
		font-size: 0.9rem;
		color: var(--muted);
		min-width: 5rem;
		text-align: center;
	}
	.forecast-list {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}
	.forecast-row {
		display: grid;
		grid-template-columns: 6rem 1fr auto;
		gap: 0.75rem;
		align-items: center;
	}
	.forecast-month {
		font-size: 0.9rem;
		color: var(--muted);
		font-variant-numeric: tabular-nums;
	}
	.forecast-bar-container {
		height: 1.5rem;
		background: var(--bg);
		border-radius: 8px;
		overflow: hidden;
	}
	.forecast-bar {
		height: 100%;
		background: var(--accent);
		transition: width 0.3s ease;
	}
	.forecast-total {
		font-variant-numeric: tabular-nums;
		font-weight: 600;
		font-size: 0.95rem;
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