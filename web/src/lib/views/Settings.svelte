<script>
	import { onMount } from 'svelte'
	import { api } from '../api.js'
	import { checkForUpdate, openExternal } from '../update.js'
	import { APP_VERSION } from '../version.js'
	import Icon from '../components/Icon.svelte'
	import IconPicker from '../components/IconPicker.svelte'

	let theme = $state('auto') // 'light' | 'dark' | 'auto'
	let categories = $state([])
	let newCategory = $state({ name: '', icon: '', color: '#4f6df5' })
	let showIconPicker = $state(false)
	let loading = $state(true)
	let error = $state('')
	let creating = $state(false)
	let importFile = $state(null)
	let importing = $state(false)
	let importResult = $state(null)
	let serverUrl = $state('')

	// Google Kalender (Phase M, REQ-114)
	let calStatus = $state(null) // {configured, last_sync?, last_result?}
	let calSyncing = $state(false)
	let calMessage = $state('')

	// Update-Check (Story F-03)
	let updateState = $state('idle') // idle | checking | up-to-date | available | error
	let updateResult = $state(null)
	let lastCheck = $state('')

	async function manualUpdateCheck() {
		updateState = 'checking'
		const r = await checkForUpdate({ force: true })
		lastCheck = new Date().toLocaleString('de-DE')
		if (!r) {
			updateState = 'error'
			return
		}
		updateResult = r
		updateState = r.hasUpdate ? 'available' : 'up-to-date'
	}

	onMount(() => {
		// Theme aus localStorage laden
		const saved = localStorage.getItem('pactvault-theme') || 'auto'
		theme = saved
		applyTheme(saved)

		// Server-URL (für Android-App) laden
		serverUrl = localStorage.getItem('pactvault-api-base') || ''

		// Kategorien laden
		loadCategories()

		// Kalender-Status laden (REQ-114)
		loadCalendarStatus()
	})

	async function loadCalendarStatus() {
		try {
			calStatus = await api.calendarStatus()
		} catch {
			calStatus = null
		}
	}

	async function runCalendarSync() {
		calSyncing = true
		calMessage = ''
		try {
			const r = await api.calendarSync()
			calMessage = `${r.created} erstellt, ${r.updated} aktualisiert, ${r.deleted} gelöscht`
			await loadCalendarStatus()
		} catch (e) {
			calMessage = 'Fehler: ' + e.message
		} finally {
			calSyncing = false
		}
	}

	function applyTheme(t) {
		const root = document.documentElement
		root.removeAttribute('data-theme')
		if (t === 'light' || t === 'dark') {
			root.setAttribute('data-theme', t)
		}
		// 'auto' = keine Attribute, CSS nutzt prefers-color-scheme
	}

	function setTheme(t) {
		theme = t
		localStorage.setItem('pactvault-theme', t)
		applyTheme(t)
	}

	async function loadCategories() {
		loading = true
		error = ''
		try {
			categories = (await api.listCategories()) || []
		} catch (err) {
			error = err.message
		} finally {
			loading = false
		}
	}

	async function createCategory(e) {
		e.preventDefault()
		if (!newCategory.name.trim()) return

		creating = true
		error = ''
		try {
			await api.createCategory({
				name: newCategory.name.trim(),
				icon: newCategory.icon.trim() || null,
				color: newCategory.color,
			})
			newCategory = { name: '', icon: '', color: '#4f6df5' }
			await loadCategories()
		} catch (err) {
			error = err.message
		} finally {
			creating = false
		}
	}

	function exportCSV() {
		window.location.href = '/api/contracts/export.csv'
	}

	function exportJSON() {
		window.location.href = '/api/contracts/export.json'
	}

	function saveServerUrl() {
		const url = serverUrl.trim()
		if (url) {
			localStorage.setItem('pactvault-api-base', url.replace(/\/$/, '') + '/api')
		} else {
			localStorage.removeItem('pactvault-api-base')
		}
		error = ''
	}

	async function handleImport(e) {
		const file = e.target.files[0]
		if (!file) return

		importing = true
		error = ''
		importResult = null

		try {
			const text = await file.text()
			const format = file.name.endsWith('.json') ? 'json' : 'csv'

			let payload
			if (format === 'json') {
				const data = JSON.parse(text)
				payload = {
					format: 'json',
					contracts: Array.isArray(data) ? data : [data],
				}
			} else {
				payload = {
					format: 'csv',
					content: text,
				}
			}

			const res = await fetch('/api/contracts/import', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				credentials: 'include',
				body: JSON.stringify(payload),
			})

			if (!res.ok) {
				const data = await res.json().catch(() => ({}))
				throw new Error(data.error || res.statusText)
			}

			importResult = await res.json()
			importFile = null
			e.target.value = '' // Reset file input
		} catch (err) {
			error = err.message
		} finally {
			importing = false
		}
	}
</script>

<section class="settings">
	<h2>Einstellungen</h2>

	<div class="section">
		<h3>Erscheinungsbild</h3>
		<div class="theme-picker">
			<button
				class="theme-btn {theme === 'light' ? 'active' : ''}"
				onclick={() => setTheme('light')}
			>
				☀ Hell
			</button>
			<button
				class="theme-btn {theme === 'dark' ? 'active' : ''}"
				onclick={() => setTheme('dark')}
			>
				🌙 Dunkel
			</button>
			<button
				class="theme-btn {theme === 'auto' ? 'active' : ''}"
				onclick={() => setTheme('auto')}
			>
				⚙ Automatisch
			</button>
		</div>
		<p class="hint">
			"Automatisch" folgt der System-Einstellung (prefers-color-scheme).
		</p>
	</div>

	<div class="section">
		<h3>Kategorien</h3>

		{#if loading}
			<p class="muted">Lädt …</p>
		{:else if error}
			<p class="error">{error}</p>
		{:else}
			<div class="category-list">
				{#each categories as cat (cat.name)}
					<div class="category-item">
						<span class="cat-color" style:background={cat.color}></span>
						<span class="cat-name">{cat.name}</span>
						{#if cat.icon}
							<span class="cat-icon"><Icon name={cat.icon} size={20} /></span>
						{/if}
					</div>
				{/each}
			</div>

			<form onsubmit={createCategory} class="new-category-form">
				<h4>Neue Kategorie</h4>
				<div class="row">
					<input
						type="text"
						bind:value={newCategory.name}
						placeholder="Name *"
						required
					/>
					<input
						type="color"
						bind:value={newCategory.color}
						title="Farbe"
					/>
				</div>
				<div class="icon-field">
					<input
						type="text"
						bind:value={newCategory.icon}
						placeholder="Icon (optional, z.B. 🎮 oder mdi:gamepad)"
					/>
					{#if newCategory.icon}
						<span class="icon-preview"><Icon name={newCategory.icon} size={22} /></span>
					{/if}
					<button
						type="button"
						class="picker-toggle"
						onclick={() => (showIconPicker = !showIconPicker)}
					>
						{showIconPicker ? 'Picker aus' : 'Icon suchen …'}
					</button>
				</div>
				{#if showIconPicker}
					<IconPicker
						value={newCategory.icon}
						onselect={(name) => {
							newCategory.icon = name
							if (name) showIconPicker = false
						}}
					/>
				{/if}
				{#if error}
					<p class="error">{error}</p>
				{/if}
				<button type="submit" disabled={creating || !newCategory.name.trim()}>
					{creating ? 'Anlegen …' : 'Kategorie anlegen'}
				</button>
			</form>
		{/if}
	</div>

	<div class="section">
		<h3>Google Kalender</h3>

		{#if calStatus && !calStatus.configured}
			<p class="hint">
				Nicht konfiguriert — Zahlungsfälligkeiten und
				Kündigungs-Deadlines werden aktuell nicht in einen Kalender
				übertragen.
			</p>
		{:else if calStatus && calStatus.last_sync}
			<p class="hint">
				Letzter Sync:
				{new Date(calStatus.last_sync).toLocaleString('de-DE')}
				{#if calStatus.last_result}— {calStatus.last_result}{/if}
			</p>
		{:else if calStatus}
			<p class="hint">Konfiguriert — noch kein Sync gelaufen.</p>
		{/if}

		{#if calMessage}
			<p class="hint">{calMessage}</p>
		{/if}

		<button
			onclick={runCalendarSync}
			disabled={calSyncing || (calStatus !== null && !calStatus.configured)}
		>
			{calSyncing ? 'Sync läuft …' : 'Jetzt synchronisieren'}
		</button>

		<details class="calendar-guide">
			<summary>Einrichtung (Schritt für Schritt)</summary>
			<ol>
				<li>
					In der <a
						href="https://console.cloud.google.com"
						target="_blank"
						rel="noreferrer">Google Cloud Console</a
					> ein Projekt anlegen und die <strong>Google Calendar
						API</strong> aktivieren.
				</li>
				<li>
					Unt „IAM &amp; Verwaltung → Dienstkonten" ein
					<strong>Dienstkonto</strong> anlegen und einen
					<strong>JSON-Schlüssel</strong> herunterladen.
				</li>
				<li>
					Den Zielkalender in Google Kalender mit der
					Dienstkonto-E-Mail teilen (Berechtigung
					„Alle Ereignisse bearbeiten").
				</li>
				<li>
					Die JSON-Datei in das PactVault-Volume legen und in der
					<code>.env</code> setzen:
					<code>GOOGLE_SERVICE_ACCOUNT_FILE=/data/google-key.json</code>
					und optional <code>GOOGLE_CALENDAR_ID</code>
					(Standard: <code>primary</code>).
				</li>
				<li>PactVault neu starten — Termine werden automatisch
					übernommen (stündlich + bei jeder Vertrags-Änderung).</li>
			</ol>
		</details>
	</div>

	<div class="section">
		<h3>Server</h3>
		<p class="hint">
			Nur für die Android-App: URL des PactVault-Servers (z.B.
			<code>http://192.168.1.10:8080</code>). In der Web-Version leer lassen.
		</p>
		<div class="server-row">
			<input
				type="text"
				bind:value={serverUrl}
				placeholder="http://192.168.1.10:8080"
			/>
			<button onclick={saveServerUrl}>Speichern</button>
		</div>
		<p class="muted small">
			Aktuell: {localStorage.getItem('pactvault-api-base') || 'lokal (Web-Modus)'}
		</p>
	</div>

	<div class="section">
		<h3>App &amp; Update</h3>
		<div class="update-row">
			<p class="version-line">
				Version: <strong>v{APP_VERSION}</strong>
			</p>
			<button
				class="update-check-btn"
				onclick={manualUpdateCheck}
				disabled={updateState === 'checking'}
			>
				{updateState === 'checking' ? 'Prüfe …' : 'Nach Updates suchen'}
			</button>
		</div>
		{#if updateState === 'up-to-date'}
			<p class="hint">✓ Du bist auf dem neuesten Stand.</p>
		{:else if updateState === 'available'}
			<p class="hint">
				🎉 v{updateResult.latest} ist verfügbar.
				{#if updateResult.apkUrl}
					<button class="update-open-link" onclick={() => openExternal(updateResult.apkUrl)}>
						📥 APK herunterladen
					</button>
				{/if}
				<button class="update-open-link" onclick={() => openExternal(updateResult.url)}>
					Release-Notes
				</button>
			</p>
		{:else if updateState === 'error'}
			<p class="hint">
				Update-Check fehlgeschlagen — offline oder GitHub-Rate-Limit (60/h).
			</p>
		{/if}
		{#if lastCheck}
			<p class="muted small">Zuletzt geprüft: {lastCheck}</p>
		{/if}
	</div>

	<div class="section">
		<h3>Daten</h3>

		<div class="export-buttons">
			<button onclick={exportCSV} class="export-btn">
				📥 Export CSV
			</button>
			<button onclick={exportJSON} class="export-btn">
				📥 Export JSON
			</button>
		</div>

		<div class="import-section">
			<h4>Import</h4>
			<input
				type="file"
				bind:files={importFile}
				onchange={handleImport}
				accept=".csv,.json"
				disabled={importing}
			/>
			{#if importing}
				<p class="muted">Importiere …</p>
			{/if}
			{#if importResult}
				<p class="success">
					✓ Import erfolgreich: {importResult.imported} angelegt,
					{importResult.skipped} übersprungen (von {importResult.total})
				</p>
			{/if}
			{#if error}
				<p class="error">{error}</p>
			{/if}
		</div>
	</div>
</section>

<style>
	.settings {
		padding: 1rem;
	}
	h2 {
		margin: 0 0 1.5rem;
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
	.theme-picker {
		display: flex;
		gap: 0.5rem;
		flex-wrap: wrap;
	}
	.theme-btn {
		padding: 0.6rem 1.2rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		cursor: pointer;
		font-size: 0.95rem;
	}
	.theme-btn.active {
		background: var(--accent);
		color: #fff;
		border-color: var(--accent);
	}
	.hint {
		margin: 0.75rem 0 0;
		font-size: 0.85rem;
		color: var(--muted);
	}
	.category-list {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		margin-bottom: 1.5rem;
	}
	.category-item {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: 0.6rem 0.75rem;
		border-radius: 8px;
		background: var(--bg);
		border: 1px solid var(--border);
	}
	.cat-color {
		width: 1rem;
		height: 1rem;
		border-radius: 50%;
		flex-shrink: 0;
	}
	.cat-name {
		font-weight: 600;
		flex: 1;
	}
	.cat-icon {
		font-size: 1.2rem;
	}
	.badge {
		font-size: 0.7rem;
		padding: 0.15rem 0.5rem;
		border-radius: 999px;
		background: var(--accent);
		color: #fff;
		text-transform: uppercase;
	}
	.new-category-form {
		padding-top: 1rem;
		border-top: 1px solid var(--border);
	}
	.new-category-form h4 {
		margin: 0 0 0.75rem;
		font-size: 0.95rem;
	}
	.row {
		display: grid;
		grid-template-columns: 1fr auto auto;
		gap: 0.5rem;
		margin-bottom: 0.75rem;
	}
	.row input[type='text'] {
		padding: 0.5rem 0.65rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		font-size: 0.95rem;
	}
	.row input[type='color'] {
		width: 3rem;
		height: 2.5rem;
		padding: 0.25rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--bg);
		cursor: pointer;
	}
	.icon-field {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin-bottom: 0.75rem;
	}
	.icon-field input[type='text'] {
		flex: 1;
		padding: 0.5rem 0.65rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		font-size: 0.95rem;
	}
	.icon-preview {
		display: flex;
		align-items: center;
		flex-shrink: 0;
	}
	.new-category-form button.picker-toggle {
		flex-shrink: 0;
		padding: 0.5rem 0.75rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--accent);
		cursor: pointer;
		font-size: 0.9rem;
	}
	.new-category-form button {
		padding: 0.6rem 1.2rem;
		border-radius: 8px;
		border: 1px solid var(--accent);
		background: var(--accent);
		color: #fff;
		cursor: pointer;
		font-size: 0.95rem;
	}
	.new-category-form button:disabled {
		opacity: 0.6;
		cursor: default;
	}
	.error {
		color: var(--danger);
		font-size: 0.9rem;
		margin: 0.5rem 0;
	}
	.muted {
		color: var(--muted);
	}
	.export-buttons {
		display: flex;
		gap: 0.5rem;
		margin-bottom: 1.5rem;
		flex-wrap: wrap;
	}
	.export-btn {
		padding: 0.6rem 1.2rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		cursor: pointer;
		font-size: 0.95rem;
	}
	.export-btn:hover {
		background: var(--card);
	}
	.import-section {
		padding-top: 1rem;
		border-top: 1px solid var(--border);
	}
	.import-section h4 {
		margin: 0 0 0.75rem;
		font-size: 0.95rem;
	}
	.import-section input[type='file'] {
		padding: 0.5rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		font-size: 0.9rem;
		width: 100%;
	}
	.success {
		color: #4caf50;
		font-size: 0.9rem;
		margin: 0.5rem 0;
	}
	.server-row {
		display: flex;
		gap: 0.5rem;
		margin: 0.75rem 0 0.5rem;
	}
	.server-row input {
		flex: 1;
		padding: 0.5rem 0.65rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		font-size: 0.95rem;
	}
	.server-row button {
		padding: 0.5rem 1rem;
		border-radius: 8px;
		border: 1px solid var(--accent);
		background: var(--accent);
		color: #fff;
		cursor: pointer;
		font-size: 0.95rem;
	}
	.update-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		flex-wrap: wrap;
		margin: 0.5rem 0;
	}
	.version-line {
		margin: 0;
	}
	.update-check-btn {
		padding: 0.5rem 1rem;
		border-radius: 8px;
		border: 1px solid var(--accent);
		background: var(--accent);
		color: #fff;
		cursor: pointer;
		font-size: 0.9rem;
	}
	.update-check-btn:disabled {
		opacity: 0.6;
		cursor: default;
	}
	.update-open-link {
		border: none;
		background: transparent;
		color: var(--accent);
		cursor: pointer;
		font-size: 0.95rem;
		text-decoration: underline;
		padding: 0;
	}
	.small {
		font-size: 0.8rem;
		margin: 0;
	}
	.calendar-guide {
		margin-top: 0.75rem;
		font-size: 0.9rem;
	}
	.calendar-guide summary {
		cursor: pointer;
		color: var(--accent);
	}
	.calendar-guide ol {
		margin: 0.5rem 0 0;
		padding-left: 1.25rem;
		display: grid;
		gap: 0.35rem;
	}
</style>