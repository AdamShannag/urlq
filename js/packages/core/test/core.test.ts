import { describe, expect, test, vi } from 'vitest'
import {
  and,
  builder,
  encode,
  memoryLocation,
  or,
  parse,
  QueryStore,
  sort,
  UrlqError,
  where,
  type Schema,
} from '../src'

describe('encode', () => {
  test('nests groups the way the grammar reads them', () => {
    const filter = and(
      where('status', 'eq', 'published'),
      or(and(where('views', 'gte', 100), where('score', 'gt', 2.5)), where('pinned', 'eq', true)),
    )
    expect(encode({ filter })).toBe('status[eq]=published&(views[gte]=100&score[gt]=2.5)|pinned[eq]=true')
  })

  test('drops empty groups and unwraps single nodes', () => {
    const filter = and({ or: true, nodes: [] }, { or: true, nodes: [where('a', 'eq', 1)] })
    expect(encode({ filter })).toBe('a[eq]=1')
  })

  test('escapes structure inside values', () => {
    expect(encode({ filter: where('q', 'contains', 'a&b|c (d), e=f [g]') })).toBe(
      'q[contains]=a%26b%7Cc+%28d%29%2C+e%3Df+%5Bg%5D',
    )
    expect(encode({ filter: where('name', 'eq', 'Ærø 5+2') })).toBe('name[eq]=%C3%86r%C3%B8+5%2B2')
  })

  test('writes lists, null checks and dates', () => {
    const filter = and(
      where('role', 'in', ['admin', 'member']),
      where('deleted', 'null'),
      where('created', 'gte', new Date(Date.UTC(2026, 0, 31))),
    )
    expect(encode({ filter })).toBe('role[in]=admin,member&deleted[null]&created[gte]=2026-01-31T00:00:00Z')
  })

  test('leaves the op out when the server should choose', () => {
    expect(encode({ filter: { field: 'title', values: ['go'] } })).toBe('title=go')
  })

  test('writes sort, fields and paging with renamed keys', () => {
    const schema: Schema = { keys: { sort: '_sort', limit: '_limit', offset: '_offset', fields: '_fields' }, fields: [] }
    const q = { sort: [sort('created', true), sort('id')], fields: ['id', 'title'], limit: 20, offset: 40 }
    expect(encode(q)).toBe('sort=-created,id&fields=id,title&limit=20&offset=40')
    expect(encode(q, schema)).toBe('_sort=-created,id&_fields=id,title&_limit=20&_offset=40')
  })
})

describe('parse', () => {
  test('reads structure without a schema', () => {
    expect(parse('?title=go|rust&views[gte]=10')).toEqual({
      filter: {
        or: false,
        nodes: [
          { or: true, nodes: [{ field: 'title', values: ['go'] }, { field: 'title', values: ['rust'] }] },
          { field: 'views', op: 'gte', values: ['10'] },
        ],
      },
    })
  })

  test('keeps a list under the default op as one condition', () => {
    expect(parse('status=a,b').filter).toEqual({ field: 'status', values: ['a', 'b'] })
  })

  test('reports where the problem is', () => {
    const err = (() => {
      try {
        parse('name=a&(age[gte]=1')
      } catch (e) {
        return e
      }
    })()
    expect(err).toBeInstanceOf(UrlqError)
    expect(err).toMatchObject({ pos: 7, message: "unclosed '('" })
  })

  test('round-trips what encode writes', () => {
    const q = {
      filter: and(where('name', 'contains', 'a,b'), or(where('x', 'lt', '1'), where('y', 'notnull'))),
      sort: [{ field: 'name', desc: true }],
      fields: ['name'],
      limit: 5,
      offset: 10,
    }
    expect(parse(encode(q))).toEqual(q)
  })
})

describe('builder', () => {
  type Post = {
    title: string
    status: 'draft' | 'published'
    views: number
    published: boolean
    created: Date
    deleted: Date | null
  }
  const p = builder<Post>()

  test('builds the same nodes as the untyped functions', () => {
    expect(p.where('status', 'in', ['draft'])).toEqual(where('status', 'in', ['draft']))
    expect(p.where('deleted', 'null')).toEqual({ field: 'deleted', op: 'null', values: [] })
  })

  test('rejects mistakes at compile time', () => {
    // @ts-expect-error unknown field
    p.where('nope', 'eq', 1)
    // @ts-expect-error matching needs a string field
    p.where('views', 'contains', 1)
    // @ts-expect-error the value has the wrong type
    p.where('views', 'gte', '10')
    // @ts-expect-error not a status
    p.where('status', 'eq', 'deleted')
    // @ts-expect-error in takes a list
    p.where('title', 'in', 'a')
    // @ts-expect-error null needs a nullable field
    p.where('title', 'null')
    // @ts-expect-error booleans are not ordered
    p.where('published', 'gt', true)
    // @ts-expect-error null takes no value
    p.where('deleted', 'null', null)
  })
})

describe('QueryStore', () => {
  test('reads, writes and notifies', () => {
    const location = memoryLocation('title=go')
    const store = new QueryStore({ location })
    const listener = vi.fn()
    store.subscribe(listener)

    expect(store.query.filter).toEqual({ field: 'title', values: ['go'] })
    store.set((q) => ({ ...q, limit: 10 }))
    expect(location.read()).toBe('title=go&limit=10')
    expect(listener).toHaveBeenCalledOnce()
  })

  test('keeps the snapshot until the query string changes', () => {
    const store = new QueryStore({ location: memoryLocation('a=1') })
    const first = store.snapshot()
    expect(store.snapshot()).toBe(first)
    store.set({ limit: 3 })
    expect(store.snapshot()).not.toBe(first)
  })

  test('update drops the cursor when the sort changes', () => {
    const schema: Schema = { keys: { sort: 'sort', limit: 'limit', offset: 'offset', fields: 'fields', cursor: 'cursor' }, fields: [] }
    const store = new QueryStore({ location: memoryLocation('limit=10&cursor=abc'), schema })
    expect(store.query.cursor).toBe('abc')
    store.update({ cursor: 'def' })
    expect(store.search).toBe('limit=10&cursor=def')
    store.update({ sort: [sort('a')] })
    expect(store.search).toBe('sort=a&limit=10')
  })

  test('a field named cursor stays a filter without cursor support', () => {
    expect(parse('cursor=abc')).toEqual({ filter: { field: 'cursor', op: undefined, values: ['abc'] } })
  })

  test('update goes back to the first page when the filter changes', () => {
    const store = new QueryStore({ location: memoryLocation('limit=10&offset=30') })
    store.update({ offset: 40 })
    expect(store.search).toBe('limit=10&offset=40')
    store.update({ filter: where('a', 'eq', 1) })
    expect(store.search).toBe('a[eq]=1&limit=10')
  })

  test('types values once the schema arrives', () => {
    const store = new QueryStore({ location: memoryLocation('views[gte]=10') })
    expect(store.query.filter).toMatchObject({ values: ['10'] })
    store.setSchema({
      keys: { sort: 'sort', limit: 'limit', offset: 'offset', fields: 'fields' },
      fields: [{ name: 'views', type: 'int', ops: ['gte'], defaultOp: 'eq', sortable: false, selectable: true }],
    })
    expect(store.query.filter).toMatchObject({ values: [10] })
  })

  test('exposes a broken query string as an error', () => {
    const store = new QueryStore({ location: memoryLocation('a=(') })
    expect(store.snapshot().error).toBeUndefined()
    const broken = new QueryStore({ location: memoryLocation('(a=1') })
    expect(broken.snapshot()).toMatchObject({ query: {}, error: { pos: 0 } })
  })
})
