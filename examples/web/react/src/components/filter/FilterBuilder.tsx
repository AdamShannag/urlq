import { encode, type Schema } from '@adamshannag/urlq'
import { countConds, fromEditor, toEditor, type EditGroup } from '@urlq-demo/shared'
import { useState } from 'react'
import { Button } from '@/components/ui/button'
import type { Playground } from '@/lib/playground'
import { FilterGroup } from './FilterGroup'

export function FilterBuilder({ pg, schema }: { pg: Playground; schema: Schema }) {
  const filter = pg.urlq.query.filter
  const search = encode({ filter }, schema)
  const [tree, setTree] = useState(() => toEditor(filter, schema))
  const [written, setWritten] = useState(search)

  if (search !== written) {
    setWritten(search)
    setTree(toEditor(filter, schema))
  }

  const commit = (next: EditGroup, typing = false) => {
    setTree(next)
    const f = fromEditor(next, schema)
    setWritten(encode({ filter: f }, schema))
    pg.urlq.update({ filter: f }, { replace: typing })
  }

  const count = countConds(tree)
  return (
    <section aria-labelledby="filter-heading" className="flex flex-col gap-3">
      <div className="flex h-8 items-center gap-2">
        <h2 id="filter-heading" className="text-sm font-semibold">
          Filter
        </h2>
        <span className="text-[13px] text-faint tabular-nums">{count ? `${count} condition${count === 1 ? '' : 's'}` : 'none'}</span>
        {count > 0 && (
          <Button variant="ghost" size="xs" className="ml-auto text-muted-foreground" onClick={() => commit({ ...tree, items: [] })}>
            Clear
          </Button>
        )}
      </div>
      {count === 0 && (
        <p className="text-[13px] text-muted-foreground">
          Every post is shown. Conditions you add here are written to the query string as you type.
        </p>
      )}
      <FilterGroup group={tree} schema={schema} root onChange={commit} />
    </section>
  )
}
