import { readFileSync } from 'node:fs'
import { describe, expect, test } from 'vitest'
import { encode, parse, UrlqError, type Schema } from '../src/index.ts'

const golden: {
  schema: Schema
  cases: { raw: string; canonical?: string; syntax?: boolean }[]
} = JSON.parse(readFileSync(new URL('../testdata/golden.json', import.meta.url), 'utf8'))

describe('matches the Go parser and encoder', () => {
  for (const c of golden.cases) {
    if (c.syntax) {
      test(`rejects ${c.raw}`, () => {
        expect(() => parse(c.raw, golden.schema)).toThrow(UrlqError)
      })
    } else if (!c.canonical?.startsWith('!')) {
      test(`reads ${c.raw || '(empty)'}`, () => {
        expect(encode(parse(c.raw, golden.schema), golden.schema)).toBe(c.canonical ?? '')
      })
    }
  }
})

test('the canonical forms are stable', () => {
  for (const c of golden.cases) {
    if (c.canonical && !c.canonical.startsWith('!')) {
      expect(encode(parse(c.canonical, golden.schema), golden.schema)).toBe(c.canonical)
    }
  }
})
