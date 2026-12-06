import type { Schema } from '@adamshannag/urlq'
import { newCond, newGroup, type EditGroup, type EditNode } from '@urlq-demo/shared'
import { PlusIcon, SplitIcon, XIcon } from 'lucide-react'
import { Fragment } from 'react'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { FilterRow } from './FilterRow'

interface Props {
  group: EditGroup
  schema: Schema
  root?: boolean
  onChange: (next: EditGroup, typing?: boolean) => void
  onRemove?: () => void
}

export function FilterGroup({ group, schema, root = false, onChange, onRemove }: Props) {
  const setItem = (index: number, item: EditNode | undefined, typing = false) => {
    const items = group.items.slice()
    if (item) items[index] = item
    else items.splice(index, 1)
    onChange({ ...group, items }, typing)
  }
  const add = (item: EditNode) => onChange({ ...group, items: [...group.items, item] })
  const field = schema.fields[1] ?? schema.fields[0]!
  const joiner = group.or ? 'or' : 'and'

  return (
    <div className={cn('flex flex-col gap-1.5', !root && 'border-l-2 border-border pl-3')} data-slot="filter-group">
      {!root && (
        <div className="flex h-7 items-center gap-1 text-xs text-muted-foreground">
          Match
          <button
            type="button"
            onClick={() => onChange({ ...group, or: !group.or })}
            className="rounded px-1 font-medium text-foreground underline decoration-dotted underline-offset-4 hover:bg-muted"
          >
            {group.or ? 'any' : 'all'}
          </button>
          of these
          {onRemove && (
            <Button variant="ghost" size="icon-xs" className="ml-auto text-faint" onClick={onRemove} aria-label="Remove group">
              <XIcon />
            </Button>
          )}
        </div>
      )}

      {group.items.map((item, i) => (
        <Fragment key={item.id}>
          {i > 0 && (
            <button
              type="button"
              onClick={() => onChange({ ...group, or: !group.or })}
              title={`Switch to ${group.or ? 'and' : 'or'}`}
              className="self-start rounded px-1.5 py-0.5 font-mono text-xs text-hue transition-colors hover:bg-muted"
            >
              {joiner}
            </button>
          )}
          {item.kind === 'cond' ? (
            <FilterRow
              cond={item}
              schema={schema}
              onChange={(next, typing) => setItem(i, next, typing)}
              onRemove={() => setItem(i, undefined)}
            />
          ) : (
            <FilterGroup
              group={item}
              schema={schema}
              onChange={(next, typing) => setItem(i, next, typing)}
              onRemove={() => setItem(i, undefined)}
            />
          )}
        </Fragment>
      ))}

      <div className={cn('flex gap-1', root && 'pt-1')}>
        <Button variant="ghost" size={root ? 'sm' : 'xs'} className="text-muted-foreground" onClick={() => add(newCond(field))}>
          <PlusIcon data-icon="inline-start" />
          Condition
        </Button>
        <Button variant="ghost" size={root ? 'sm' : 'xs'} className="text-muted-foreground" onClick={() => add(newGroup(!group.or, [newCond(field)]))}>
          <SplitIcon data-icon="inline-start" />
          {group.or ? 'And group' : 'Or group'}
        </Button>
      </div>
    </div>
  )
}
