// Dünner fetch-Wrapper für die PactPilot-API (design §11).
// Sendet Cookies mit (credentials: 'include') und normalisiert Fehler.

const BASE = '/api'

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
	const res = await fetch(BASE + path, opts)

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

	// ---- Kategorien ----
	listCategories: () => request('GET', '/categories'),
	createCategory: (c) => request('POST', '/categories', c),

	// ---- Statistik ----
	stats: (months) => request('GET', '/stats' + (months ? `?months=${months}` : '')),
}

export default api