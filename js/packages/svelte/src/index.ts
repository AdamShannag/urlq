import { defaultStore, type Query, type QueryStore, type SetOptions, type Snapshot } from '@adamshannag/urlq'
import { createSubscriber } from 'svelte/reactivity'

/**
 * The query in the address bar as reactive state. Read its properties in a
 * template, $derived or $effect and they update on every change.
 *
 *   const urlq = new Urlq()
 *   const posts = $derived(fetchPosts(urlq.search))
 *
 * In SvelteKit, build the store with kitLocation from
 * @adamshannag/urlq-svelte/kit so navigation goes through the router.
 */
export class Urlq {
  readonly store: QueryStore
  readonly #subscribe: () => void

  constructor(store: QueryStore = defaultStore()) {
    this.store = store
    this.#subscribe = createSubscriber((update) => store.subscribe(update))
  }

  get snapshot(): Snapshot {
    this.#subscribe()
    return this.store.snapshot()
  }

  get query(): Query {
    return this.snapshot.query
  }

  get search(): string {
    return this.snapshot.search
  }

  get error(): Snapshot['error'] {
    return this.snapshot.error
  }

  set(next: Query | ((q: Query) => Query), options?: SetOptions): void {
    this.store.set(next, options)
  }

  update(changes: Partial<Query>, options?: SetOptions): void {
    this.store.update(changes, options)
  }
}
