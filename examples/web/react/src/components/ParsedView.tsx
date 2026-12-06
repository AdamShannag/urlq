import { isGroup, takesValue, type Filter, type Query, type Value } from '@adamshannag/urlq'
import { opLabels } from '@urlq-demo/shared'
import { CopyButton } from '@/components/CopyButton'

function Literal({ v }: { v: Value }) {
  if (v instanceof Date) return <span className="tok-number">{v.toISOString().replace(/\.000Z$/, 'Z')}</span>
  if (typeof v === 'string') return <span className="tok-string">"{v}"</span>
  return <span className="tok-number">{String(v)}</span>
}

function Node({ f }: { f: Filter }) {
  if (isGroup(f)) {
    return (
      <div className="flex flex-col gap-1.5">
        <span className="text-xs text-muted-foreground">{f.or ? 'any of' : 'all of'}</span>
        <div className="flex flex-col gap-1.5 border-l-2 border-border pl-3">
          {f.nodes.map((n, i) => (
            <Node key={i} f={n} />
          ))}
        </div>
      </div>
    )
  }
  const op = f.op ?? 'eq'
  return (
    <div className="flex flex-wrap items-baseline gap-x-2 gap-y-0.5 font-mono text-[13px]">
      <span className="font-medium">{f.field}</span>
      <span className="font-sans text-muted-foreground">{opLabels[op]}</span>
      {takesValue(op) && (
        <span>
          {f.values.map((v, i) => (
            <span key={i}>
              {i > 0 && <span className="text-faint">, </span>}
              <Literal v={v} />
            </span>
          ))}
        </span>
      )}
    </div>
  )
}

function Section({ title, about, children, copy }: { title: string; about: string; children: React.ReactNode; copy?: string }) {
  return (
    <section className="flex min-w-0 flex-col gap-2">
      <div className="flex h-6 items-center gap-2">
        <h3 className="text-sm font-semibold">{title}</h3>
        <span className="truncate text-[13px] text-faint">{about}</span>
        {copy !== undefined && (
          <span className="ml-auto">
            <CopyButton text={copy} label="Copy" />
          </span>
        )}
      </div>
      {children}
    </section>
  )
}

export function ParsedView({ query, canonical, server }: { query: Query; canonical: string; server: unknown }) {
  const sort = query.sort?.map((s) => `${s.field} ${s.desc ? 'descending' : 'ascending'}`).join(', ')
  return (
    <div className="grid gap-8 px-6 py-5 xl:grid-cols-2">
      <Section title="Filter" about="parsed in the browser, typed from the schema">
        <div className="rounded-lg bg-raised p-4">
          {query.filter ? <Node f={query.filter} /> : <p className="text-[13px] text-muted-foreground">No filter: every post.</p>}
          <dl className="mt-4 grid grid-cols-[5rem_1fr] gap-y-1 border-t border-border pt-3 text-[13px]">
            <dt className="text-muted-foreground">Sort</dt>
            <dd className="font-mono">{sort ?? <span className="text-faint">server default</span>}</dd>
            <dt className="text-muted-foreground">Fields</dt>
            <dd className="font-mono break-words">{query.fields?.join(', ') ?? <span className="text-faint">server default</span>}</dd>
            <dt className="text-muted-foreground">Page</dt>
            <dd className="font-mono tabular-nums">
              limit {query.limit ?? <span className="text-faint">default</span>}, {query.cursor ? 'after a cursor' : `offset ${query.offset ?? 0}`}
            </dd>
          </dl>
        </div>
      </Section>
      <div className="flex min-w-0 flex-col gap-8">
        <Section title="Canonical" about="Schema.Encode on the server, defaults filled in" copy={canonical}>
          <pre className="code whitespace-pre-wrap break-all">{canonical || '(empty)'}</pre>
        </Section>
        <Section title="Server tree" about="the urlq.Node the Go code built">
          <pre className="code max-h-80">{JSON.stringify(server, null, 2)}</pre>
        </Section>
      </div>
    </div>
  )
}
