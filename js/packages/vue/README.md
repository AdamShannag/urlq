# @adamshannag/urlq-vue

The [urlq](https://github.com/AdamShannag/urlq/tree/main/js/packages/core) query in the address bar, as Vue refs.

```sh
npm install @adamshannag/urlq @adamshannag/urlq-vue
```

```vue
<script setup lang="ts">
import { where } from '@adamshannag/urlq'
import { useUrlq } from '@adamshannag/urlq-vue'
import { watchEffect } from 'vue'

const urlq = useUrlq()
watchEffect(() => fetchPosts(urlq.search.value))

const search = (title: string) => urlq.update({ filter: where('title', 'icontains', title) }, { replace: true })
</script>
```

`query`, `search` and `error` are read-only computed refs; `set`, `update`
and `store` work as in the core package. The subscription ends with the
component's effect scope.

With Vue Router, implement `Location` on top of `router.replace` and
`router.push` so navigation goes through the router.
