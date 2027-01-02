// Dünner fetch-Wrapper für die PactVault-API (design §11).
// Sendet Cookies mit (credentials: 'include') und normalisiert Fehler.
//
// Base-URL: in der Web-Version relativ (/api). In der Android-App (WebView)
// kann über die Einstellungen eine Server-URL gesetzt werden
// (localStorage 'pactvault-api-base', z.B. 'http://192.168.1.10:8080/api').

function getBase() {
	if (typeof localStorage !== 'undefined') {
		const custom = localStorage.getItem('pactvault-api-base')
		if (custom) return custom.replace(/\/$/, '')
	}
	return '/api'
}

// apiBase liefert die Basis-URL für die API (für OIDC-Redirects in der SPA).
export function apiBase() {
	return getBase()
}

// Token-Zugriff für die Android-App: nach dem Login liefert der Server ein
// Session-Token, das wir als Authorization-Header mitschicken (WebView kann
// Cross-Origin-Cookies mit SameSite=Lax nicht senden). In der Web-Version
// bleibt der Token ungenutzt — das Cookie trägt die Session.
const TOKEN_KEY = 'pactvault-token'

export function getToken() {
	if (typeof localStorage === 'undefined') return ''
	return localStorage.getItem(TOKEN_KEY) || ''
}

export function setToken(token) {
	if (typeof localStorage === 'undefined') return
	if (token) localStorage.setItem(TOKEN_KEY, token)
	else localStorage.removeItem(TOKEN_KEY)
}

// Server-URL für die Android-App (WebView). In der Web-Version bleibt es im
// Relativ-Modus ("/api"). Gespeichert wird "<base>/api"; ein bereits angehängtes
// "/api" wird idempotent behandelt (kein "/api/api" beim erneuten Speichern).
const API_BASE_KEY = 'pactvault-api-base'

/** Aktuelle Server-Basis-URL ohne "/api"-Suffix (leer = Web-Modus). */
export function getServerUrl() {
	if (typeof localStorage === 'undefined') return ''
	return (localStorage.getItem(API_BASE_KEY) || '').replace(/\/api$/, '')
}

/** Server-URL setzen/leeren. Akzeptiert z. B. "http://192.168.1.10:8080". */
export function setServerUrl(raw) {
	if (typeof localStorage === 'undefined') return
	const url = (raw || '').trim().replace(/\/+$/, '')
	if (!url) {
		localStorage.removeItem(API_BASE_KEY)
		return
	}
	localStorage.setItem(API_BASE_KEY, url.replace(/\/api$/, '') + '/api')
}

/**
 * Führt einen API-Request aus und liefert geparstes JSON (oder null).
 * Wirft bei !res.ok eine Error mit .status und .message.
 */
async function request(method, path, body) {
	const opts = { method, credentials: 'include', headers: {} }
	if (body !== undefined) {
		opts.headers['Content-Type'] = 'application/json'
		opts.body = JSON.stringify(body)
	}
	const token = getToken()
	if (token) opts.headers['Authorization'] = 'Bearer ' + token
	const res = await fetch(getBase() + path, opts)

	let data = null
	const ct = res.headers.get('content-type') || ''
	if (ct.includes('application/json')) {
		data = await res.json().catch(() => null)
	}

	if (!res.ok) {
		const msg = (data && data.error) || res.statusText || 'Unbekannter Fehler'
		const err = new Error(msg)
		err.status = res.status
		throw err
	}
	return data
}

export const api = {
	// ---- Auth ----
	login: (password) => request('POST', '/auth/login', { password }),
	logout: () => request('POST', '/auth/logout'),
	oidcConfig: () => request('GET', '/auth/oidc/config'),

	// ---- Contracts ----
	listContracts: (filters = {}) => {
		const q = new URLSearchParams()
		if (filters.category) q.set('category', filters.category)
		if (filters.status) q.set('status', filters.status)
		if (filters.q) q.set('q', filters.q)
		const qs = q.toString()
		return request('GET', '/contracts' + (qs ? '?' + qs : ''))
	},
	getContract: (id) => request('GET', `/contracts/${id}`),
	createContract: (c) => request('POST', '/contracts', c),
	updateContract: (id, c) => request('PUT', `/contracts/${id}`, c),
	deleteContract: (id) => request('DELETE', `/contracts/${id}`),
	contractDuplicates: (id) => request('GET', `/contracts/${id}/duplicates`),
	// Globaler Duplikat-Report (L-02, REQ-108).
	duplicateGroups: () => request('GET', '/duplicates'),

	// ---- Kategorien ----
	listCategories: () => request('GET', '/categories'),
	createCategory: (c) => request('POST', '/categories', c),

	// ---- Statistik ----
	stats: (months) => request('GET', '/stats' + (months ? `?months=${months}` : '')),

	// ---- Google Kalender (Phase M) ----
	calendarStatus: () => request('GET', '/calendar/status'),
	calendarSync: () => request('POST', '/calendar/sync'),
}

export default api