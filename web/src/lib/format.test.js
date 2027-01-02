// Tests für die puren Formatierungs-Helfer (node --test).
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { cancellationDeadline, formatFileSize } from './format.js'

test('cancellationDeadline: ohne Frist → null', () => {
	assert.equal(cancellationDeadline('2026-06-15', 0), null)
	assert.equal(cancellationDeadline('2026-06-15', null), null)
	assert.equal(cancellationDeadline('', 3), null)
})

test('cancellationDeadline: ungültiges Datum → null', () => {
	assert.equal(cancellationDeadline('15.06.2026', 3), null)
})

test('cancellationDeadline: einfacher Fall (15.06. − 3 Monate = 15.03.)', () => {
	const d = cancellationDeadline('2026-06-15', 3)
	assert.equal(d.toISOString().slice(0, 10), '2026-03-15')
})

test('cancellationDeadline: Monats-Überlauf normalisiert wie Go (31.03. − 1 Monat = 03.03.)', () => {
	const d = cancellationDeadline('2026-03-31', 1)
	assert.equal(d.toISOString().slice(0, 10), '2026-03-03')
})

test('cancellationDeadline: Schaltjahr (31.03.2024 − 1 Monat = 02.03.2024)', () => {
	const d = cancellationDeadline('2024-03-31', 1)
	assert.equal(d.toISOString().slice(0, 10), '2024-03-02')
})

test('cancellationDeadline: Jahres-Übertrag (15.02. − 3 Monate = 15.11. des Vorjahres)', () => {
	const d = cancellationDeadline('2026-02-15', 3)
	assert.equal(d.toISOString().slice(0, 10), '2025-11-15')
})

test('formatFileSize: Bytes, KB und MB (deutsch, Komma)', () => {
	assert.equal(formatFileSize(512), '512 B')
	assert.equal(formatFileSize(1024), '1 KB')
	assert.equal(formatFileSize(1536), '2 KB') // 1,5 → rundet auf 2
	assert.equal(formatFileSize(1024 * 1024), '1,0 MB')
	assert.equal(formatFileSize(Math.round(2.5 * 1024 * 1024)), '2,5 MB')
	assert.equal(formatFileSize(null), '')
	assert.equal(formatFileSize(undefined), '')
})