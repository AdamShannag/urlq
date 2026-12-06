import { highlight, pretty, type Statement } from '@urlq-demo/shared'
import { CopyButton } from '@/components/CopyButton'

function typeOf(v: unknown) {
  if (v === null) return 'null'
  if (typeof v === 'string' && /^\d{4}-\d\d-\d\dT/.test(v)) return 'time'
  return typeof v === 'number' ? (Number.isInteger(v) ? 'int' : 'float') : typeof v === 'boolean' ? 'bool' : 'text'
}

function Block({ title, about, statement }: { title: string; about: string; statement: Statement }) {
  const sql = pretty(statement.sql)
  return (
    <section className="flex flex-col gap-2">
      <div className="flex items-center gap-2">
        <h3 className="text-sm font-semibold">{title}</h3>
        <span className="text-[13px] text-faint">{about}</span>
        <span className="ml-auto">
          <CopyButton text={sql} label="Copy SQL" />
        </span>
      </div>
      <pre className="code whitespace-pre-wrap">
        {highlight(sql).map((t, i) => (
          <span key={i} className={`tok-${t.kind}`}>
            {t.text}
          </span>
        ))}
      </pre>
      {statement.args.length > 0 && (
        <table className="w-full max-w-xl text-[13px]">
          <thead>
            <tr className="text-left text-xs text-muted-foreground">
              <th className="w-16 py-1.5 font-normal">Param</th>
              <th className="py-1.5 font-normal">Value</th>
              <th className="w-16 py-1.5 text-right font-normal">Type</th>
            </tr>
          </thead>
          <tbody className="font-mono">
            {statement.args.map((arg, i) => (
              <tr key={i} className="border-t border-rule">
                <td className="py-1.5 tok-param">${i + 1}</td>
                <td className="py-1.5 break-all">{typeof arg === 'string' ? arg : JSON.stringify(arg)}</td>
                <td className="py-1.5 text-right font-sans text-xs text-faint">{typeOf(arg)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  )
}

export function SqlView({ page, count, adapter }: { page: Statement; count: Statement; adapter: string }) {
  return (
    <div className="flex flex-col gap-8 px-6 py-5">
      <Block title="Page" about={`rows for this page, built by ${adapter}`} statement={page} />
      <Block title="Count" about="the total, run at the same time" statement={count} />
    </div>
  )
}
