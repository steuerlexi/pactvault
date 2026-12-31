// Unit-Tests für markdown-tools.js (Toolbar-Transformationen des Markdown-Editors).
// Start: npm test (node --test)

import { test } from 'node:test'
import assert from 'node:assert/strict'
import { wrapSelection, prefixLines, insertLink } from './markdown-tools.js'

test('wrapSelection: umschließt die Auswahl mit ** (Fett)', () => {
	const r = wrapSelection('Hallo Welt', 0, 5, '**')
	assert.equal(r.value, '**Hallo** Welt')
	assert.equal(r.selStart, 2) // Cursor nach dem Öffnungsmarker
	assert.equal(r.selEnd, 7)
})

test('wrapSelection: unterschiedliche before/after (Link-Klammern)', () => {
	const r = wrapSelection('x', 0, 1, '[', ']')
	assert.equal(r.value, '[x]')
})

test('wrapSelection: leere Auswahl → Marker eingefügt, Cursor dazwischen', () => {
	const r = wrapSelection('', 0, 0, '**')
	assert.equal(r.value, '****')
	assert.equal(r.selStart, 2)
	assert.equal(r.selEnd, 2)
})

test('prefixLines: setzt „## " vor die Zeile (Überschrift)', () => {
	const r = prefixLines('Titel\nzweite Zeile', 0, 5, '## ')
	assert.equal(r.value, '## Titel\nzweite Zeile')
	assert.equal(r.selStart, 0)
	assert.equal(r.selEnd, 8) // „## Titel“ ist 8 Zeichen
})

test('prefixLines: mehrzeilige Auswahl bekommt Präfix pro Zeile', () => {
	const r = prefixLines('eins\nzwei\ndrei', 0, 14, '- ')
	assert.equal(r.value, '- eins\n- zwei\n- drei')
})

test('prefixLines: vorhandener Präfix wird nicht dupliziert', () => {
	const r = prefixLines('- eins', 0, 5, '- ')
	assert.equal(r.value, '- eins')
})

test('prefixLines: nur die betroffene Zeile (Mitte des Dokuments)', () => {
	const r = prefixLines('kopf\nmitte\nende', 6, 9, '> ')
	assert.equal(r.value, 'kopf\n> mitte\nende')
})

test('insertLink: erzeugt [Text](https://) und setzt Cursor auf die URL', () => {
	const r = insertLink('ansehen', 0, 7)
	assert.equal(r.value, '[ansehen](https://)')
	assert.equal(r.value.slice(r.selStart, r.selEnd), 'https://')
})

test('insertLink: ohne Auswahl → Platzhalter „Text“', () => {
	const r = insertLink('', 0, 0)
	assert.equal(r.value, '[Text](https://)')
})