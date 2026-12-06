import { defaultStore, type Query, type QueryStore, type SetOptions, type Snapshot } from '@adamshannag/urlq'
import { useCallback, useMemo, useSyncExternalStore } from 'react'

export interface Urlq extends Snapshot {
  set: (next: Query | ((q: Query) => Query), options?: SetOptions) => void
  update: (changes: Partial<Query>, options?: SetOptions) => void
  store: QueryStore
}

/**
 * Returns the query in the address bar and re-renders when it changes,
 * through navigation or another component.
 *
 *   const { query, update } = useUrlq()
 *   const { data } = useQuery({ queryKey: ['posts', search], queryFn: ... })
 *
 * Pass a store built with memoryLocation to render on the server.
 */
export function useUrlq(store: QueryStore = defaultStore()): Urlq {
  const subscribe = useCallback((listener: () => void) => store.subscribe(listener), [store])
  const read = () => store.snapshot()
  const snapshot = useSyncExternalStore(subscribe, read, read)
  return useMemo(
    () => ({
      ...snapshot,
      set: (next, options) => store.set(next, options),
      update: (changes, options) => store.update(changes, options),
      store,
    }),
    [snapshot, store],
  )
}
