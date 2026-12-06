import { defaultStore, type Query, type QueryStore, type SetOptions, type Snapshot } from '@adamshannag/urlq'
import { computed, getCurrentScope, onScopeDispose, shallowRef, type ComputedRef } from 'vue'

export interface Urlq {
  snapshot: ComputedRef<Snapshot>
  query: ComputedRef<Query>
  search: ComputedRef<string>
  error: ComputedRef<Snapshot['error']>
  set: (next: Query | ((q: Query) => Query), options?: SetOptions) => void
  update: (changes: Partial<Query>, options?: SetOptions) => void
  store: QueryStore
}

/**
 * Returns the query in the address bar as computed refs. The subscription
 * ends with the component or effect scope that called it.
 *
 *   const { query, search, update } = useUrlq()
 *   const { data } = useQuery({ queryKey: ['posts', search], queryFn: ... })
 */
export function useUrlq(store: QueryStore = defaultStore()): Urlq {
  const current = shallowRef(store.snapshot())
  const off = store.subscribe(() => (current.value = store.snapshot()))
  if (getCurrentScope()) onScopeDispose(off)

  const snapshot = computed(() => current.value)
  return {
    snapshot,
    query: computed(() => snapshot.value.query),
    search: computed(() => snapshot.value.search),
    error: computed(() => snapshot.value.error),
    set: (next, options) => store.set(next, options),
    update: (changes, options) => store.update(changes, options),
    store,
  }
}
