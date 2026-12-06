import { memoryLocation, QueryStore, where } from '@adamshannag/urlq'
import { expect, test } from 'vitest'
import { effectScope, watch, nextTick } from 'vue'
import { useUrlq } from '../src/index.ts'

test('exposes the query as refs and stops with its scope', async () => {
  const location = memoryLocation('title=go')
  const store = new QueryStore({ location })
  const scope = effectScope()
  const urlq = scope.run(() => useUrlq(store))!
  const seen: string[] = []
  scope.run(() => watch(urlq.search, (s) => seen.push(s)))

  expect(urlq.query.value.filter).toEqual({ field: 'title', values: ['go'] })
  urlq.update({ filter: where('views', 'lt', 3) })
  await nextTick()
  expect(urlq.search.value).toBe('views[lt]=3')
  expect(seen).toEqual(['views[lt]=3'])

  scope.stop()
  location.write('a=1', false)
  await nextTick()
  expect(seen).toEqual(['views[lt]=3'])
})
