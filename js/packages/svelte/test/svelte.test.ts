import { memoryLocation, QueryStore } from '@adamshannag/urlq'
import { expect, test } from 'vitest'
import { Urlq } from '../src/index.ts'

test('reads and writes through the store', () => {
  const location = memoryLocation('title=go')
  const urlq = new Urlq(new QueryStore({ location }))
  expect(urlq.query.filter).toEqual({ field: 'title', values: ['go'] })

  urlq.update({ sort: [{ field: 'views', desc: true }] })
  expect(location.read()).toBe('title=go&sort=-views')
  expect(urlq.search).toBe('title=go&sort=-views')

  location.write('(a=1', false)
  expect(urlq.error?.message).toBe("unclosed '('")
})
