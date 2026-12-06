# @adamshannag/urlq

Read and write [urlq](https://github.com/AdamShannag/urlq) query strings in
the browser or Node. It parses and encodes exactly like the Go package, so a
filter built in the UI reaches the server unchanged.

```
title[icontains]=go&(views[gte]=1000|status=featured)&sort=-created&limit=20
```

```sh
npm install @adamshannag/urlq
```

No dependencies. For a framework, add its package as well:
[React](https://github.com/AdamShannag/urlq/tree/main/js/packages/react), [Svelte](https://github.com/AdamShannag/urlq/tree/main/js/packages/svelte), [Vue](https://github.com/AdamShannag/urlq/tree/main/js/packages/vue), [Angular](https://github.com/AdamShannag/urlq/tree/main/js/packages/angular),
[TanStack Table](https://github.com/AdamShannag/urlq/tree/main/js/packages/tanstack).

## Building queries

```ts
import { and, encode, or, sort, where } from '@adamshannag/urlq'

const search = encode({
  filter: and(
    where('title', 'icontains', 'go'),
    or(where('views', 'gte', 1000), where('status', 'eq', 'featured')),
  ),
  sort: [sort('created', true)],
  limit: 20,
})
// title[icontains]=go&views[gte]=1000|status[eq]=featured&sort=-created&limit=20
```

`and` and `or` skip `undefined`, `false` and `null`, so optional conditions
can be inline: `and(q && where('title', 'icontains', q), onlyMine && where('author', 'eq', me))`.
A group with one condition collapses to that condition, and an empty one
disappears. `|` binds tighter than `&`, so the OR group needs no
parentheses, and without a schema `[eq]` is written out because the
field's default operator isn't known.

Give `builder` a row type and fields, operators and values are checked at
compile time:

```ts
import { builder } from '@adamshannag/urlq'

type Post = { title: string; views: number; status: 'draft' | 'published'; deleted: Date | null }
const p = builder<Post>()

p.where('views', 'gte', 1000)
p.where('status', 'in', ['draft', 'published'])
p.where('deleted', 'null')
p.where('views', 'icontains', 'x') // error: matching needs a string field
p.where('title', 'null')           // error: title can't be null
```

## Parsing

```ts
import { parse, UrlqError } from '@adamshannag/urlq'

const q = parse(location.search.slice(1))
q.filter // { or: false, nodes: [{ field: 'title', op: 'icontains', values: ['go'] }, ...] }
q.sort   // [{ field: 'created', desc: true }]
```

A query the server would reject as malformed throws a `UrlqError` with the
offset of the problem, which is handy for highlighting it in an input:

```ts
try {
  parse('(title=go')
} catch (err) {
  if (err instanceof UrlqError) err.pos // 0, the unclosed (
}
```

Without a schema every value is a string and any field name is accepted;
the server's schema decides what's allowed. Operator names are always
checked.

## The schema

The Go `Schema` marshals to JSON, so the server can hand it to the client:

```go
http.HandleFunc("GET /api/schema", func(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(posts)
})
```

```ts
import type { Schema } from '@adamshannag/urlq'

const schema: Schema = await fetch('/api/schema').then((r) => r.json())
const q = parse(search, schema) // views is a number, created a Date
encode(q, schema)               // writes the same canonical form as Schema.Encode
```

Each field lists its type, operators, default operator, whether it's
sortable or selectable, and, for enums, the allowed values: enough to build
a filter UI without hard-coding anything. Renamed reserved keys
(`WithKeys`) come along too.

## Keeping it in the URL

`QueryStore` keeps a query in sync with the address bar. The framework
packages wrap it; use it directly anywhere else.

```ts
import { QueryStore } from '@adamshannag/urlq'

const store = new QueryStore({ schema })
store.subscribe(() => render(store.query))

store.update({ sort: [sort('views', true)] })            // pushes a history entry
store.update({ filter }, { replace: true })              // replaces it, for typing
store.set((q) => ({ ...q, offset: (q.offset ?? 0) + 20 }))
```

When the server uses `urlq.WithCursor`, its schema carries a `cursor` key and
`store.update({ cursor: page.next })` moves to the next page. The cursor is
opaque: pass along the one the server returns.

`update` goes back to the first page when the filter, sort or page size
changes. `defaultStore()` returns one shared store for the page, which is
what the framework packages use when you don't pass one. For tests or
server rendering, pass `{ location: memoryLocation('a=1') }`, or implement
`Location` to keep the query somewhere else.

## Compatibility

The test suite runs every case from a golden file the Go package writes,
covering escaping, lists, groups, dates and errors, and checks that parse
and encode agree byte for byte.

## License

MIT
