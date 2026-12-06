import { parse } from '@adamshannag/urlq'
import { adapters, type Adapter } from '@urlq-demo/shared'
import { ChevronDownIcon, MoonIcon, SunIcon } from 'lucide-react'
import { Mark } from '@/components/Mark'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { Playground } from '@/lib/playground'
import { useTheme } from '@/lib/theme'
import { useViews } from '@/lib/views'

export function MobileBar({ pg }: { pg: Playground }) {
  const theme = useTheme()
  const { urlq, schema } = pg
  const { views, active } = useViews(schema, urlq.search)

  return (
    <header className="flex h-12 items-center gap-2 px-4 lg:hidden">
      <Mark className="size-6" />
      <span className="text-sm font-semibold">urlq</span>
      <div className="ml-auto flex items-center gap-1">
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="sm">
              {active?.name ?? 'Custom query'}
              <ChevronDownIcon data-icon="inline-end" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-64">
            <DropdownMenuGroup>
              <DropdownMenuLabel>Views</DropdownMenuLabel>
              <DropdownMenuRadioGroup
                value={active?.name ?? ''}
                onValueChange={(name) => {
                  const v = views.find((x) => x.name === name)
                  if (v && schema) urlq.set(parse(v.search, schema))
                }}
              >
                {views.map((v) => (
                  <DropdownMenuRadioItem key={v.name} value={v.name}>
                    {v.name}
                  </DropdownMenuRadioItem>
                ))}
              </DropdownMenuRadioGroup>
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="sm" className="font-mono">
              {pg.adapter}
              <ChevronDownIcon data-icon="inline-end" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuGroup>
              <DropdownMenuLabel>SQL builder</DropdownMenuLabel>
              <DropdownMenuRadioGroup value={pg.adapter} onValueChange={(a) => pg.setAdapter(a as Adapter)}>
                {adapters.map((a) => (
                  <DropdownMenuRadioItem key={a} value={a} className="font-mono">
                    {a}
                  </DropdownMenuRadioItem>
                ))}
              </DropdownMenuRadioGroup>
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
        <Button variant="ghost" size="icon-sm" onClick={theme.toggle} aria-label="Toggle theme">
          {theme.dark ? <SunIcon /> : <MoonIcon />}
        </Button>
      </div>
    </header>
  )
}
