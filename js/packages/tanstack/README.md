# @adamshannag/urlq-tanstack

Keep a [TanStack Table](https://tanstack.com/table)'s sorting, filters,
pagination and column visibility in a [urlq](https://github.com/AdamShannag/urlq/tree/main/js/packages/core) query string, and send
that same string to the server.

```sh
npm install @adamshannag/urlq @adamshannag/urlq-tanstack
```

```tsx
import { defaultStore } from '@adamshannag/urlq'
import { bindTable } from '@adamshannag/urlq-tanstack'
import { useUrlq } from '@adamshannag/urlq-react'

const bound = bindTable(defaultStore(), { columns: ['id', 'title', 'views'], pageSize: 20 })

function Posts() {
  const urlq = useUrlq()
  const { data } = usePosts(urlq.search)
  const table = useTable({ features, columns, data: data?.rows ?? [], rowCount: data?.total, ...bound })
  ...
}
```

`bindTable` returns the controlled `state`, the `on…Change` handlers and the
`manual…` flags; spread it into the table options. It works with any
TanStack adapter, since it only reads and writes the store.

| Table state       | Query string                                          |
| ----------------- | ----------------------------------------------------- |
| sorting           | `sort=-views,title`                                   |
| column filters    | `title=go`, `status=draft,published`, `views[gte]=10` |
| pagination        | `limit` and `offset`                                  |
| column visibility | `fields=id,title`, only when `columns` is given       |

A filter value can be a value, a list (`in`), or `{ op, value }` for any
other operator. Conditions the table can't show, such as OR groups, are
kept as they are. Changing the filters or sorting goes back to the first
page, and `limit` is left out while it equals `pageSize`.

`toQuery` and `fromQuery` do the conversion on their own, for server code
or a table that isn't bound to the URL.
