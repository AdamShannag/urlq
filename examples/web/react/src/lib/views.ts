import type { Schema } from '@adamshannag/urlq'
import { savedViews, type Preset } from '@urlq-demo/shared'
import { useMemo } from 'react'

export function useViews(schema: Schema | undefined, search: string): { views: Preset[]; active: Preset | undefined } {
  const views = useMemo(() => savedViews(schema), [schema])
  return { views, active: views.find((v) => v.search === search) }
}
