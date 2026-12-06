# @adamshannag/urlq-react

The [urlq](https://github.com/AdamShannag/urlq/tree/main/js/packages/core) query in the address bar, as a React hook.

```sh
npm install @adamshannag/urlq @adamshannag/urlq-react
```

```tsx
import { where } from '@adamshannag/urlq'
import { useUrlq } from '@adamshannag/urlq-react'

function Posts() {
  const urlq = useUrlq()
  const { data } = useQuery({
    queryKey: ['posts', urlq.search],
    queryFn: () => fetch(`/api/posts?${urlq.search}`).then((r) => r.json()),
  })

  return (
    <input
      onChange={(e) => urlq.update({ filter: where('title', 'icontains', e.target.value) }, { replace: true })}
    />
  )
}
```

`useUrlq` returns `query`, `search` (the canonical string, good as a cache
key), `error`, `set`, `update` and the underlying `store`. It's built on
`useSyncExternalStore`, so it re-renders on back and forward too.

Pass a store to use a schema or a different location:

```ts
const store = new QueryStore({ schema })
const urlq = useUrlq(store)
```

With a router that owns the URL, implement `Location` on top of it so
navigation goes through the router. For tables, see
[@adamshannag/urlq-tanstack](https://github.com/AdamShannag/urlq/tree/main/js/packages/tanstack).
