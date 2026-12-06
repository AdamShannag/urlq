import { takesList, takesValue, type FieldSpec, type Op, type Schema } from '@adamshannag/urlq'
import { inputType, opLabels, type EditCond } from '@urlq-demo/shared'
import { XIcon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger } from '@/components/ui/select'
import { cn } from '@/lib/utils'

interface Props {
  cond: EditCond
  schema: Schema
  onChange: (next: EditCond, typing?: boolean) => void
  onRemove: () => void
}

export function FilterRow({ cond, schema, onChange, onRemove }: Props) {
  const spec = schema.fields.find((f) => f.name === cond.field)
  const list = takesList(cond.op)

  const setField = (name: string) => {
    const next = schema.fields.find((f) => f.name === name)
    if (!next) return
    const op = next.ops.includes(cond.op) ? cond.op : next.ops.includes('icontains') ? 'icontains' : next.defaultOp
    onChange({ ...cond, field: name, op, values: [next.type === 'bool' ? 'true' : ''] })
  }

  const setOp = (op: Op) => {
    const values = takesList(op) ? cond.values : cond.values.slice(0, 1)
    onChange({ ...cond, op, values: values.length ? values : [''] })
  }

  return (
    <div className="group/row flex flex-col gap-1.5 rounded-lg border bg-background p-1.5 pb-2" data-slot="filter-row">
      <div className="flex items-center gap-0.5">
        <Select value={cond.field} onValueChange={setField}>
          <SelectTrigger aria-label="Field" className={trigger('font-mono font-medium')}>
            {cond.field}
          </SelectTrigger>
          <SelectContent position="popper" align="start" className="max-h-80">
            <SelectGroup>
              {schema.fields.map((f) => (
                <SelectItem key={f.name} value={f.name} className="font-mono text-[13px]">
                  {f.name}
                  <span className="ml-auto pl-4 font-sans text-xs text-faint">{f.type}</span>
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>
        <Select value={cond.op} onValueChange={(v) => setOp(v as Op)}>
          <SelectTrigger aria-label="Operator" className={trigger('text-muted-foreground')}>
            {opLabels[cond.op]}
          </SelectTrigger>
          <SelectContent position="popper" align="start">
            <SelectGroup>
              {spec?.ops.map((op) => (
                <SelectItem key={op} value={op} className="text-[13px]">
                  {opLabels[op]}
                  <span className="ml-auto pl-4 font-mono text-xs text-faint">{op}</span>
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>
        <Button
          variant="ghost"
          size="icon-xs"
          className="ml-auto text-faint opacity-60 group-hover/row:opacity-100 focus-visible:opacity-100"
          onClick={onRemove}
          aria-label={`Remove ${cond.field} condition`}
        >
          <XIcon />
        </Button>
      </div>
      {spec && takesValue(cond.op) && (
        <div className="px-1.5">
          <Value cond={cond} list={list} spec={spec} onChange={onChange} />
        </div>
      )}
    </div>
  )
}

function trigger(extra: string) {
  return cn(
    'w-auto gap-1 rounded-md border-transparent bg-transparent py-0 pr-1 pl-1.5 text-[13px] shadow-none hover:bg-muted focus-visible:ring-2 data-[size=default]:h-7 data-[state=open]:bg-muted dark:bg-transparent dark:hover:bg-muted [&>svg]:size-3.5 [&>svg]:text-faint',
    extra,
  )
}

function Value({ cond, list, spec, onChange }: Pick<Props, 'cond' | 'onChange'> & { list: boolean; spec: FieldSpec }) {
  if (spec.values) {
    const chosen = new Set(cond.values.filter(Boolean))
    const toggle = (v: string) => {
      const next = list ? (chosen.has(v) ? [...chosen].filter((x) => x !== v) : [...chosen, v]) : [v]
      onChange({ ...cond, values: next.length ? next : [''] })
    }
    return (
      <div className="flex flex-wrap gap-1" role="group" aria-label="Values">
        {spec.values.map((v) => (
          <button
            key={v}
            type="button"
            aria-pressed={chosen.has(v)}
            onClick={() => toggle(v)}
            className={cn(
              'h-6 rounded-md px-2 font-mono text-xs transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none',
              chosen.has(v) ? 'bg-foreground text-background' : 'bg-muted text-muted-foreground hover:text-foreground',
            )}
          >
            {v}
          </button>
        ))}
      </div>
    )
  }
  if (spec.type === 'bool') {
    return (
      <div className="flex gap-1" role="group" aria-label="Value">
        {['true', 'false'].map((v) => (
          <button
            key={v}
            type="button"
            aria-pressed={cond.values[0] === v}
            onClick={() => onChange({ ...cond, values: [v] })}
            className={cn(
              'h-6 rounded-md px-2 font-mono text-xs transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none',
              cond.values[0] === v ? 'bg-foreground text-background' : 'bg-muted text-muted-foreground hover:text-foreground',
            )}
          >
            {v}
          </button>
        ))}
      </div>
    )
  }
  return (
    <Input
      className="h-8 font-mono text-[13px]"
      type={list || !fits(spec, cond.values[0]) ? 'text' : inputType(spec)}
      step={spec.type === 'float' ? 'any' : undefined}
      placeholder={list ? 'a, b, c' : spec.type === 'string' ? 'text' : spec.type}
      value={list ? cond.values.join(', ') : cond.values[0]}
      onChange={(e) => {
        const v = e.currentTarget.value
        onChange({ ...cond, values: list ? v.split(',') : [v] }, true)
      }}
      aria-label={`${cond.field} value`}
    />
  )
}

function fits(spec: FieldSpec, value = '') {
  return value === '' || (spec.type !== 'int' && spec.type !== 'float') || Number.isFinite(Number(value))
}
