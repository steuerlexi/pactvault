<script>
	import { navigate } from '../router.js'
	import { formatCost, cycleLabel, formatDate, statusLabel, initial, cancellationDeadline } from '../format.js'
	import Icon from '../components/Icon.svelte'
	import { isIconName } from '../icons.js'

	let { contract, categoryColor } = $props()

	// Kündigungs-Deadline (REQ-106): nur wenn Frist + nächste Fälligkeit gesetzt.
	let cancelDeadline = $derived(
		cancellationDeadline(contract.next_payment, contract.notice_months)
	)

	function open() {
		navigate('/contract/' + contract.id)
	}
</script>

<button class="tile" onclick={open}>
	<span class="avatar">
		{#if contract.logo}
			{#if isIconName(contract.logo)}
				<Icon name={contract.logo} size={34} />
			{:else}
				<img src={contract.logo} alt="" onerror={(e) => (e.currentTarget.style.display = 'none')} />
			{/if}
		{:else}
			<span class="initial">{initial(contract.name)}</span>
		{/if}
	</span>

	<span class="body">
		<span class="top">
			<span class="name">{contract.name}</span>
			{#if contract.attachment_count > 0}
				<span class="attach-badge" title={`${contract.attachment_count} Anhang/Anhänge`}>
					📎 {contract.attachment_count}
				</span>
			{/if}
			<span class="status {contract.status}">{statusLabel(contract.status)}</span>
		</span>
		{#if contract.provider}
			<span class="provider">{contract.provider}</span>
		{/if}
		<span class="meta">
			<span class="cost">{formatCost(contract.cost)}<small>/{cycleLabel(contract.cycle)}</small></span>
			<span class="due">fällig: {formatDate(contract.next_payment)}</span>
		</span>
		{#if cancelDeadline}
			<span class="cancel-hint">kündbar bis: {formatDate(cancelDeadline)}</span>
		{/if}
	</span>

	<span class="cat-dot" style:background={categoryColor || 'var(--muted)'} title={contract.category}></span>
</button>

<style>
	.tile {
		position: relative;
		display: flex;
		gap: 0.75rem;
		align-items: center;
		padding: 0.9rem 1rem;
		border-radius: 12px;
		border: 1px solid var(--border);
		background: var(--card);
		cursor: pointer;
		text-align: left;
		color: var(--text);
		font-size: 1rem;
		transition: transform 0.05s ease, box-shadow 0.15s ease;
	}
	.tile:hover {
		box-shadow: 0 2px 10px rgba(0, 0, 0, 0.12);
	}
	.avatar {
		width: 2.75rem;
		height: 2.75rem;
		border-radius: 10px;
		background: var(--bg);
		display: grid;
		place-items: center;
		overflow: hidden;
		flex-shrink: 0;
	}
	.avatar img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.initial {
		font-weight: 700;
		font-size: 1.2rem;
		color: var(--muted);
	}
	.body {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 0.15rem;
	}
	.top {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}
	.name {
		font-weight: 600;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	/* 📎-Badge (Phase N): Anhang-Zahl, dezent neben dem Namen. */
	.attach-badge {
		font-size: 0.75rem;
		color: var(--muted);
		flex-shrink: 0;
		white-space: nowrap;
	}
	.provider {
		color: var(--muted);
		font-size: 0.85rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.meta {
		display: flex;
		justify-content: space-between;
		gap: 0.5rem;
		font-size: 0.85rem;
		margin-top: 0.15rem;
	}
	.cost {
		font-variant-numeric: tabular-nums;
		font-weight: 600;
	}
	.cost small {
		color: var(--muted);
		font-weight: 400;
	}
	.due {
		color: var(--muted);
	}
	.cancel-hint {
		font-size: 0.8rem;
		color: var(--muted);
		margin-top: 0.1rem;
	}
	.status {
		font-size: 0.7rem;
		padding: 0.1rem 0.45rem;
		border-radius: 999px;
		text-transform: uppercase;
		letter-spacing: 0.02em;
		flex-shrink: 0;
	}
	.status.active {
		background: rgba(76, 175, 80, 0.15);
		color: #4caf50;
	}
	.status.cancelled {
		background: rgba(244, 67, 54, 0.15);
		color: #f44336;
	}
	.status.pending {
		background: rgba(255, 152, 0, 0.15);
		color: #ff9800;
	}
	.cat-dot {
		width: 0.6rem;
		height: 0.6rem;
		border-radius: 50%;
		flex-shrink: 0;
		align-self: flex-start;
		margin-top: 0.3rem;
	}
</style>