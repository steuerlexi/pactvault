// Iconify-Client (Story H-01): Such-API für Icons + Markenlogos.
//
// Die Iconify-API (api.iconify.design) ist kostenlos, CORS-offen und ohne
// Key nutzbar. Suchergebnisse sind Icon-Namen im Format `prefix:name`
// (z.B. `mdi:netflix`). Das Rendern übernimmt die Web-Component
// `iconify-icon` (siehe components/Icon.svelte), die Icons on-demand lädt.

const SEARCH_URL = 'https://api.iconify.design/search'

// Such-Cache: Query → { icons, ts }. Vermeidet wiederholte API-Calls
// (die App ist eine kleine SPA, kein Rate-Limit-Problem, aber dennoch sauber).
const cache = new Map()
const CACHE_TTL_MS = 10 * 60 * 1000 // 10 Minuten

/**
 * Prüft, ob ein String ein Iconify-Icon-Name ist (`prefix:name`).
 * Emojis (z.B. "🎮") sind KEINE Icon-Namen und werden als Text gerendert.
 */
export function isIconName(value) {
	return typeof value === 'string' && /^[a-z0-9-]+:[a-z0-9-]+$/.test(value.trim())
}

/**
 * Sucht Icons über die Iconify-API. Liefert bei jedem Fehler ein leeres
 * Array (wirft nie) — die UI darf nie brechen.
 * @param {string} query Suchbegriff (z.B. "netflix", "shield")
 * @param {number} limit Maximale Anzahl Ergebnisse (Default 24)
 * @returns {Promise<string[]>} Icon-Namen wie "mdi:netflix"
 */
export async function searchIcons(query, limit = 24) {
	const q = String(query || '').trim()
	if (!q) return []

	const cached = cache.get(q)
	if (cached && Date.now() - cached.ts < CACHE_TTL_MS) {
		return cached.icons
	}

	try {
		const res = await fetch(`${SEARCH_URL}?query=${encodeURIComponent(q)}&limit=${limit}`)
		if (!res.ok) return []
		const data = await res.json()
		const icons = Array.isArray(data.icons) ? data.icons : []
		cache.set(q, { icons, ts: Date.now() })
		return icons
	} catch {
		// Offline / DNS / CORS → leere Liste, UI zeigt "nichts gefunden"
		return []
	}
}