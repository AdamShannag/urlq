import { parse } from '@adamshannag/urlq'
import { adapterPackages, adapters, repository } from '@urlq-demo/shared'
import { ExternalLinkIcon, MoonIcon, SunIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { Mark } from '@/components/Mark'
import { Button } from '@/components/ui/button'
import type { Playground } from '@/lib/playground'
import { useTheme } from '@/lib/theme'
import { cn } from '@/lib/utils'
import { useViews } from '@/lib/views'

const svelteUrl = import.meta.env.VITE_SVELTE_URL ?? '../svelte/'

function Group({ label, children }: { label: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-1">
      <h2 className="px-3 pb-1 text-xs text-faint">{label}</h2>
      {children}
    </section>
  )
}

function Item({ active, onClick, title, sub, mono }: { active: boolean; onClick: () => void; title: string; sub: string; mono?: boolean }) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-current={active || undefined}
      className={cn(
        'flex w-full flex-col items-start gap-0.5 rounded-md px-3 py-1.5 text-left transition-colors hover:bg-active/60 focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none',
        active && 'bg-active hover:bg-active',
      )}
    >
      <span className={cn('text-[13px] leading-5', mono && 'font-mono', active ? 'font-medium text-foreground' : 'text-foreground/85')}>
        {title}
      </span>
      <span className="w-full truncate text-xs leading-4 text-faint">{sub}</span>
    </button>
  )
}

export function Sidebar({ pg }: { pg: Playground }) {
  const theme = useTheme()
  const { urlq, schema } = pg
  const { views, active } = useViews(schema, urlq.search)

  return (
    <aside className="sticky top-0 hidden h-svh w-[228px] shrink-0 flex-col gap-6 overflow-y-auto px-2 py-4 lg:flex">
      <div className="flex items-center gap-2.5 px-3">
        <Mark className="size-6" />
        <div className="flex flex-col">
          <span className="text-sm leading-4 font-semibold">urlq</span>
          <span className="text-xs leading-4 text-faint">Playground</span>
        </div>
      </div>

      <Group label="Views">
        {views.map((v) => (
          <Item
            key={v.name}
            active={active === v}
            onClick={() => urlq.set(schema ? parse(v.search, schema) : {})}
            title={v.name}
            sub={v.about}
          />
        ))}
      </Group>

      <Group label="SQL builder">
        {adapters.map((a) => (
          <Item key={a} active={pg.adapter === a} onClick={() => pg.setAdapter(a)} title={a} sub={adapterPackages[a]} mono />
        ))}
      </Group>

      <div className="mt-auto flex flex-col gap-1 px-1">
        <a
          href={svelteUrl}
          className="flex items-center justify-between rounded-md px-2 py-1.5 text-[13px] text-muted-foreground transition-colors hover:bg-active/60 hover:text-foreground"
        >
          Same app in SvelteKit
          <ExternalLinkIcon className="size-3.5" />
        </a>
        <a
          href={repository}
          className="flex items-center justify-between rounded-md px-2 py-1.5 text-[13px] text-muted-foreground transition-colors hover:bg-active/60 hover:text-foreground"
        >
          Source on GitHub
          <ExternalLinkIcon className="size-3.5" />
        </a>
        <Button variant="ghost" size="sm" className="justify-between px-2 text-[13px] font-normal text-muted-foreground" onClick={theme.toggle}>
          {theme.dark ? 'Light theme' : 'Dark theme'}
          {theme.dark ? <SunIcon data-icon="inline-end" /> : <MoonIcon data-icon="inline-end" />}
        </Button>
      </div>
    </aside>
  )
}
