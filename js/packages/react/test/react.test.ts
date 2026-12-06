// @vitest-environment happy-dom
import { memoryLocation, QueryStore, where } from '@adamshannag/urlq'
import { act, renderHook } from '@testing-library/react'
import { expect, test } from 'vitest'
import { useUrlq } from '../src/index.ts'

test('renders the query and re-renders on changes', () => {
  const store = new QueryStore({ location: memoryLocation('title=go') })
  const { result } = renderHook(() => useUrlq(store))
  expect(result.current.query.filter).toEqual({ field: 'title', values: ['go'] })

  const before = result.current
  act(() => result.current.update({ filter: where('views', 'gte', 10) }))
  expect(result.current.search).toBe('views[gte]=10')
  expect(result.current).not.toBe(before)

  act(() => store.set({ limit: 5 }))
  expect(result.current.query).toEqual({ limit: 5 })
})

test('keeps the same value between unrelated renders', () => {
  const store = new QueryStore({ location: memoryLocation('a=1') })
  const { result, rerender } = renderHook(() => useUrlq(store))
  const first = result.current
  rerender()
  expect(result.current).toBe(first)
})

test('uses the address bar by default', () => {
  history.replaceState(null, '', '/posts?sort=-views')
  const { result } = renderHook(() => useUrlq())
  expect(result.current.query.sort).toEqual([{ field: 'views', desc: true }])
  act(() => result.current.update({ limit: 10 }))
  expect(location.pathname + location.search).toBe('/posts?sort=-views&limit=10')
})
