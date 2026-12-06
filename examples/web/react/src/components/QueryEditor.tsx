import { parse, UrlqError, type Schema } from '@adamshannag/urlq'
import { ApiError, lexQuery } from '@urlq-demo/shared'
import { CheckIcon, CopyIcon, CornerDownLeftIcon } from 'lucide-react'
import { useRef, useState, type ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { Kbd } from '@/components/ui/kbd'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import type { Playground } from '@/lib/playground'
import { cn } from '@/lib/utils'

interface Problem {
  message: string
  pos: number
  source: 'browser' | 'server'
  field: string
}

function problemOf(err: unknown): Problem | undefined {
  if (err instanceof UrlqError) return { message: err.message, pos: err.pos, field: err.field, source: 'browser' }
  if (err instanceof ApiError && err.kind !== 'internal' && err.kind !== 'adapter') {
    return { message: `${err.kind}: ${err.message}`, pos: err.pos, field: err.field ?? '', source: 'server' }
  }
  return undefined
}

function Highlighted({ text, mark }: { text: string; mark: number | undefined }) {
  const out: ReactNode[] = []
  let at = 0
  lexQuery(text).forEach((t, i) => {
    const end = at + t.text.length
    if (mark !== undefined && mark >= at && mark < end) {
      const k = mark - at
      out.push(
        <span key={i} className={`q-${t.kind}`}>
          {t.text.slice(0, k)}
          <span className="underline decoration-destructive decoration-wavy decoration-2 underline-offset-4">{t.text[k]}</span>
          {t.text.slice(k + 1)}
        </span>,
      )
    } else {
      out.push(
        <span key={i} className={`q-${t.kind}`}>
          {t.text}
        </span>,
      )
    }
    at = end
  })
  if (mark !== undefined && mark >= text.length) {
    out.push(
      <span key="end" className="underline decoration-destructive decoration-wavy decoration-2 underline-offset-4">
        {' '}
      </span>,
    )
  }
  return out
}

export function QueryEditor({ pg, schema }: { pg: Playground; schema: Schema }) {
  const { urlq } = pg
  const [draft, setDraft] = useState<string>()
  const [local, setLocal] = useState<UrlqError>()
  const [copied, setCopied] = useState(false)
  const input = useRef<HTMLInputElement>(null)
  const mirror = useRef<HTMLDivElement>(null)

  const value = draft ?? urlq.search
  const problem = problemOf(local ?? (draft === undefined ? pg.error : undefined))

  const sync = () => requestAnimationFrame(() => {
    if (mirror.current && input.current) mirror.current.scrollLeft = input.current.scrollLeft
  })
  const reset = () => {
    setDraft(undefined)
    setLocal(undefined)
  }
  const apply = () => {
    if (draft === undefined) return
    try {
      urlq.set(parse(draft, schema))
      reset()
    } catch (err) {
      if (err instanceof UrlqError) setLocal(err)
      else throw err
    }
  }
  const copy = async () => {
    await navigator.clipboard.writeText(location.href)
    setCopied(true)
    setTimeout(() => setCopied(false), 1500)
  }

  return (
    <div className="flex flex-col gap-2">
      <div
        className={cn(
          'flex h-11 items-center rounded-lg border border-input bg-background transition-[border-color,box-shadow] focus-within:border-ring focus-within:ring-3 focus-within:ring-ring/20',
          problem && 'border-destructive focus-within:border-destructive focus-within:ring-destructive/20',
        )}
      >
        <span className="hidden shrink-0 pr-1 pl-3.5 font-mono text-[13px] text-faint select-none sm:inline">
          GET /api/{pg.adapter}/posts?
        </span>
        <div className="relative h-full min-w-0 flex-1">
          <div
            ref={mirror}
            aria-hidden
            className="pointer-events-none absolute inset-0 flex items-center overflow-hidden px-3 font-mono text-[13px] whitespace-pre sm:pl-0.5"
          >
            <span className="pr-3">
              <Highlighted text={value} mark={problem?.pos} />
            </span>
          </div>
          <input
            ref={input}
            value={value}
            spellCheck={false}
            autoComplete="off"
            aria-label="Query string"
            aria-invalid={!!problem}
            placeholder="title[icontains]=go&sort=-views"
            className="absolute inset-0 w-full bg-transparent px-3 font-mono text-[13px] text-transparent caret-foreground outline-none placeholder:text-faint sm:pl-0.5"
            onChange={(e) => {
              setDraft(e.currentTarget.value)
              setLocal(undefined)
              sync()
            }}
            onScroll={sync}
            onSelect={sync}
            onKeyDown={(e) => {
              if (e.key === 'Enter') apply()
              if (e.key === 'Escape') reset()
            }}
            onBlur={() => draft === urlq.search && setDraft(undefined)}
          />
        </div>
        <div className="flex shrink-0 items-center gap-1 pr-1.5">
          {draft !== undefined && draft !== urlq.search ? (
            <Button size="sm" onClick={apply}>
              Run
              <CornerDownLeftIcon data-icon="inline-end" />
            </Button>
          ) : (
            <Tooltip>
              <TooltipTrigger asChild>
                <Button variant="ghost" size="icon-sm" onClick={copy} aria-label="Copy link to this query">
                  {copied ? <CheckIcon /> : <CopyIcon />}
                </Button>
              </TooltipTrigger>
              <TooltipContent>Copy link to this query</TooltipContent>
            </Tooltip>
          )}
        </div>
      </div>
      {problem ? (
        <p role="alert" className="text-[13px] text-destructive">
          Rejected by the {problem.source} at character {problem.pos + 1}
          {problem.field && <> on <span className="font-mono">{problem.field}</span></>}: {problem.message}
        </p>
      ) : draft !== undefined && draft !== urlq.search ? (
        <p className="text-[13px] text-muted-foreground">
          Press <Kbd>Enter</Kbd> to run, <Kbd>Esc</Kbd> to discard.
        </p>
      ) : null}
    </div>
  )
}
