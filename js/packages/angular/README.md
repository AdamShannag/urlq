# @adamshannag/urlq-angular

The [urlq](https://github.com/AdamShannag/urlq/tree/main/js/packages/core) query in the address bar, as Angular signals.

```sh
npm install @adamshannag/urlq @adamshannag/urlq-angular
```

```ts
import { where } from '@adamshannag/urlq'
import { injectUrlq } from '@adamshannag/urlq-angular'

@Component({ ... })
export class PostsComponent {
  readonly urlq = injectUrlq()
  readonly posts = resource({
    params: () => this.urlq.search(),
    loader: ({ params }) => fetch(`/api/posts?${params}`).then((r) => r.json()),
  })

  search(title: string) {
    this.urlq.update({ filter: where('title', 'icontains', title) }, { replace: true })
  }
}
```

`query`, `search` and `error` are signals; `set`, `update` and `store` work
as in the core package. Call `injectUrlq` in an injection context; the
subscription ends when that context is destroyed.
