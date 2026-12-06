/// <reference types="@sveltejs/kit" />
import type { Location } from '@adamshannag/urlq'
import { goto } from '$app/navigation'
import { page } from '$app/state'

/**
 * Keeps the query string in SvelteKit's router, so load functions see it and
 * page.url stays current. page is reactive, so reading the store inside a
 * template or $derived tracks it without a subscription.
 *
 *   const urlq = new Urlq(new QueryStore({ location: kitLocation() }))
 */
export function kitLocation(): Location {
  return {
    read: () => page.url.search.slice(1),
    write(search, replace) {
      const url = new URL(page.url.href)
      url.search = search
      void goto(url, { replace, reset: false })
    },
    subscribe: () => () => {},
  }
}
