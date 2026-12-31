<script>
	// Markdown-Editor mit Live-Vorschau (Story J-01).
	// Links: Textarea mit Toolbar; rechts: gerenderte Vorschau (marked).
	// Auf schmalen Screens (Android) stapeln sich beide übereinander.
	import { marked } from 'marked'
	import { wrapSelection, prefixLines, insertLink } from '../markdown-tools.js'

	let { value = $bindable() } = $props()

	let textareaEl = $state(null)

	const preview = $derived(marked.parse(value || ''))

	// Wendet eine Transformation auf die aktuelle Auswahl an und setzt den
	// Cursor danach (Selection-Restore muss nach dem Svelte-Update erfolgen).
	function apply(fn) {
		if (!textareaEl) return
		const start = textareaEl.selectionStart
		const end = textareaEl.selectionEnd
		const r = fn(value || '', start, end)
		value = r.value
		requestAnimationFrame(() => {
			if (!textareaEl) return
			textareaEl.focus()
			textareaEl.selectionStart = r.selStart
			textareaEl.selectionEnd = r.selEnd
		})
	}

	const bold = () => apply((v, s, e) => wrapSelection(v, s, e, '**'))
	const italic = () => apply((v, s, e) => wrapSelection(v, s, e, '*'))
	const code = () => apply((v, s, e) => wrapSelection(v, s, e, '`'))
	const h2 = () => apply((v, s, e) => prefixLines(v, s, e, '## '))
	const list = () => apply((v, s, e) => prefixLines(v, s, e, '- '))
	const quote = () => apply((v, s, e) => prefixLines(v, s, e, '> '))
	const link = () => apply((v, s, e) => insertLink(v, s, e))
</script>

<div class="md-editor">
	<div class="md-toolbar">
		<button type="button" onclick={h2} title="Überschrift">H2</button>
		<button type="button" onclick={bold} title="Fett"><strong>B</strong></button>
		<button type="button" onclick={italic} title="Kursiv"><em>I</em></button>
		<button type="button" onclick={list} title="Aufzählung">• Liste</button>
		<button type="button" onclick={quote} title="Zitat">❝</button>
		<button type="button" onclick={code} title="Code">&lt;/&gt;</button>
		<button type="button" onclick={link} title="Link">🔗</button>
	</div>
	<div class="md-panes">
		<textarea
			bind:this={textareaEl}
			bind:value={value}
			placeholder="Notizen, Kündigungsfrist, … — Markdown wird live gerendert"
			spellcheck="false"
		></textarea>
		<div class="md-preview" aria-label="Vorschau">
			{#if preview}
				<div class="markdown">{@html preview}</div>
			{:else}
				<span class="muted">Vorschau…</span>
			{/if}
		</div>
	</div>
</div>

<style>
	.md-editor {
		border: 1px solid var(--border);
		border-radius: 8px;
		background: var(--card);
		overflow: hidden;
	}
	.md-toolbar {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem;
		padding: 0.4rem;
		border-bottom: 1px solid var(--border);
		background: var(--bg);
	}
	.md-toolbar button {
		border: 1px solid var(--border);
		background: var(--card);
		color: var(--text);
		border-radius: 6px;
		padding: 0.25rem 0.55rem;
		font-size: 0.85rem;
		cursor: pointer;
		min-width: 2rem;
	}
	.md-toolbar button:hover {
		border-color: var(--accent);
		color: var(--accent);
	}
	.md-panes {
		display: grid;
		grid-template-columns: 1fr;
	}
	/* Auf breiten Screens nebeneinander (Editor | Vorschau) */
	@media (min-width: 700px) {
		.md-panes {
			grid-template-columns: 1fr 1fr;
		}
		.md-preview {
			border-left: 1px solid var(--border);
		}
	}
	.md-panes textarea {
		border: none;
		border-radius: 0;
		min-height: 12rem;
		resize: vertical;
		font-family: inherit;
		padding: 0.65rem;
	}
	.md-preview {
		padding: 0.65rem;
		min-height: 12rem;
		overflow-x: auto;
		background: var(--bg);
		font-size: 0.95rem;
		line-height: 1.6;
	}
	.md-preview :global(h1),
	.md-preview :global(h2),
	.md-preview :global(h3) {
		margin: 0.6rem 0 0.4rem;
	}
	.md-preview :global(p) {
		margin: 0.4rem 0;
	}
	.md-preview :global(code) {
		background: var(--card);
		padding: 0.1rem 0.35rem;
		border-radius: 4px;
		font-size: 0.9em;
	}
	.md-preview :global(pre) {
		background: var(--card);
		padding: 0.6rem;
		border-radius: 8px;
		overflow-x: auto;
	}
	.md-preview :global(ul),
	.md-preview :global(ol) {
		padding-left: 1.25rem;
	}
	.muted {
		color: var(--muted);
	}
</style>