import { defaultStore, type Query, type QueryStore, type SetOptions, type Snapshot } from '@adamshannag/urlq'
import { computed, DestroyRef, inject, signal, type Signal } from '@angular/core'

export interface Urlq {
  snapshot: Signal<Snapshot>
  query: Signal<Query>
  search: Signal<string>
  error: Signal<Snapshot['error']>
  set: (next: Query | ((q: Query) => Query), options?: SetOptions) => void
  update: (changes: Partial<Query>, options?: SetOptions) => void
  store: QueryStore
}

/**
 * Returns the query in the address bar as signals. Call it in an injection
 * context, such as a field initializer; the subscription ends when that
 * context is destroyed.
 *
 *   readonly urlq = injectUrlq()
 *   readonly posts = httpResource(() => `/api/posts?${this.urlq.search()}`)
 */
export function injectUrlq(store: QueryStore = defaultStore()): Urlq {
  const snapshot = signal(store.snapshot())
  inject(DestroyRef).onDestroy(store.subscribe(() => snapshot.set(store.snapshot())))
  return {
    snapshot: snapshot.asReadonly(),
    query: computed(() => snapshot().query),
    search: computed(() => snapshot().search),
    error: computed(() => snapshot().error),
    set: (next, options) => store.set(next, options),
    update: (changes, options) => store.update(changes, options),
    store,
  }
}
