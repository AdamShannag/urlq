import { memoryLocation, QueryStore } from '@adamshannag/urlq'
import { createEnvironmentInjector, Injector, runInInjectionContext, type EnvironmentInjector } from '@angular/core'
import { expect, test } from 'vitest'
import { injectUrlq } from '../src/index.ts'

test('exposes the query as signals until the injector is destroyed', () => {
  const location = memoryLocation('sort=-views')
  const store = new QueryStore({ location })
  const injector = createEnvironmentInjector([], Injector.create({ providers: [] }) as EnvironmentInjector)
  const urlq = runInInjectionContext(injector, () => injectUrlq(store))

  expect(urlq.query().sort).toEqual([{ field: 'views', desc: true }])
  urlq.update({ limit: 10 })
  expect(urlq.search()).toBe('sort=-views&limit=10')

  injector.destroy()
  location.write('a=1', false)
  expect(urlq.search()).toBe('sort=-views&limit=10')
})
