# @adamshannag/urlq-svelte

The [urlq](https://github.com/AdamShannag/urlq/tree/main/js/packages/core) query in the address bar, as Svelte 5 reactive state.

```sh
npm install @adamshannag/urlq @adamshannag/urlq-svelte
```

```svelte
<script lang="ts">
  import { where } from '@adamshannag/urlq'
  import { Urlq } from '@adamshannag/urlq-svelte'

  const urlq = new Urlq()
  const posts = $derived(fetch(`/api/posts?${urlq.search}`).then((r) => r.json()))
</script>

<input oninput={(e) => urlq.update({ filter: where('title', 'icontains', e.currentTarget.value) }, { replace: true })} />
```

`query`, `search`, `error` and `snapshot` are getters that track changes
wherever they're read: templates, `$derived`, `$effect`. `set`, `update`
and `store` work as in the core package.

## SvelteKit

Use `kitLocation` so changes go through SvelteKit's router: load functions
rerun and `page.url` stays current.

```ts
import { QueryStore } from '@adamshannag/urlq'
import { Urlq } from '@adamshannag/urlq-svelte'
import { kitLocation } from '@adamshannag/urlq-svelte/kit'

const urlq = new Urlq(new QueryStore({ location: kitLocation(), schema }))
```

In a load function you already have the URL, so parse it directly:

```ts
export const load = ({ url, fetch }) => fetch(`/api/posts?${url.search.slice(1)}`)
```
