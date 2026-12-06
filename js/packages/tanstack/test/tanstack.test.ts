import { memoryLocation, or, QueryStore, where } from '@adamshannag/urlq'
import { describe, expect, test } from 'vitest'
import { bindTable, fromQuery, toQuery } from '../src/index.ts'

const columns = ['id', 'title', 'status', 'views']

describe('toQuery', () => {
  test('maps every part of the state', () => {
    const q = toQuery(
      {
        sorting: [{ id: 'views', desc: true }],
        columnFilters: [
          { id: 'status', value: ['draft', 'published'] },
          { id: 'title', value: 'go' },
          { id: 'views', value: { op: 'gte', value: 100 } },
          { id: 'deleted', value: { op: 'null' } },
          { id: 'empty', value: '' },
          { id: 'none', value: [] },
          { id: 'unset', value: { op: 'gt', value: '' } },
        ],
        pagination: { pageIndex: 2, pageSize: 25 },
        columnVisibility: { status: false },
      },
      { columns, pageSize: 20 },
    )
    expect(q).toEqual({
      filter: {
        or: false,
        nodes: [
          { field: 'status', op: 'in', values: ['draft', 'published'] },
          { field: 'title', values: ['go'] },
          { field: 'views', op: 'gte', values: [100] },
          { field: 'deleted', op: 'null', values: [] },
        ],
      },
      sort: [{ field: 'views', desc: true }],
      limit: 25,
      offset: 50,
      fields: ['id', 'title', 'views'],
    })
  })

  test('leaves out the default page size', () => {
    expect(toQuery({ pagination: { pageIndex: 0, pageSize: 20 } }, { pageSize: 20 })).toEqual({ offset: 0 })
  })
})

describe('fromQuery', () => {
  test('is the inverse of toQuery', () => {
    const state = {
      sorting: [{ id: 'title', desc: false }],
      columnFilters: [
        { id: 'status', value: ['draft'] },
        { id: 'views', value: { op: 'lt', value: 5 } },
      ],
      pagination: { pageIndex: 3, pageSize: 10 },
      columnVisibility: { id: true, title: true, status: false, views: true },
    }
    expect(fromQuery(toQuery(state, { columns }), { columns })).toEqual(state)
  })

  test('keeps what columns cannot show in rest', () => {
    const search = or(where('title', 'contains', 'go'), where('status', 'eq', 'draft'))
    const state = fromQuery({ filter: { or: false, nodes: [search!, where('views', 'gt', 1), where('views', 'lt', 9)] } })
    expect(state.columnFilters).toEqual([{ id: 'views', value: { op: 'gt', value: 1 } }])
    expect(state.rest).toEqual({ or: false, nodes: [search, where('views', 'lt', 9)] })
  })
})

describe('bindTable', () => {
  test('writes table changes to the store and goes back to page one', () => {
    const location = memoryLocation('title[contains]=go|status=draft&views[gt]=1&limit=10&offset=30')
    const store = new QueryStore({ location })
    const table = bindTable(store, { columns, pageSize: 20 })

    expect(table.state.pagination).toEqual({ pageIndex: 3, pageSize: 10 })
    expect(table.state.columnFilters).toEqual([{ id: 'views', value: { op: 'gt', value: '1' } }])

    table.onPaginationChange((p) => ({ ...p, pageIndex: p.pageIndex + 1 }))
    expect(location.read()).toBe('title[contains]=go|status=draft&views[gt]=1&limit=10&offset=40')

    table.onSortingChange([{ id: 'views', desc: true }])
    expect(location.read()).toBe('title[contains]=go|status=draft&views[gt]=1&sort=-views&limit=10')

    table.onColumnVisibilityChange({ views: false })
    expect(location.read()).toBe('title[contains]=go|status=draft&views[gt]=1&sort=-views&fields=id,title,status&limit=10')
  })

  test('returns the same state objects until the query changes', () => {
    const store = new QueryStore({ location: memoryLocation('sort=id') })
    const table = bindTable(store)
    expect(table.state.sorting).toBe(table.state.sorting)
  })

  test('keeps requested fields when it does not know the columns', () => {
    const location = memoryLocation('fields=id,title')
    bindTable(new QueryStore({ location })).onSortingChange([{ id: 'id', desc: false }])
    expect(location.read()).toBe('sort=id&fields=id,title&limit=20')
  })

  test('leaves the filter alone when only the order changes', () => {
    const location = memoryLocation('title[icontains]=go&status=draft&title[icontains]=rust')
    const table = bindTable(new QueryStore({ location }))
    table.onSortingChange([{ id: 'views', desc: true }])
    expect(location.read()).toBe('title[icontains]=go&status=draft&title[icontains]=rust&sort=-views&limit=20')
    table.onPaginationChange((p) => ({ ...p, pageIndex: 1 }))
    expect(location.read()).toBe('title[icontains]=go&status=draft&title[icontains]=rust&sort=-views&limit=20&offset=20')
  })
})
