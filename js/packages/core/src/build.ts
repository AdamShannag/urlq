import { takesValue, type Cond, type Filter, type Op, type Sort, type Value } from './types.ts'

type Maybe = Filter | undefined | null | false

/**
 * Joins nodes with AND. Falsy nodes are dropped, which makes optional
 * conditions read naturally, and a single remaining node is returned as is.
 *
 *   and(where('status', 'eq', 'published'), minViews && where('views', 'gte', minViews))
 */
export function and(...nodes: Maybe[]): Filter | undefined {
  return join(false, nodes)
}

/** Joins nodes with OR, dropping falsy ones like {@link and}. */
export function or(...nodes: Maybe[]): Filter | undefined {
  return join(true, nodes)
}

function join(or: boolean, nodes: Maybe[]): Filter | undefined {
  const kept = nodes.filter((n): n is Filter => !!n)
  if (kept.length < 2) return kept[0]
  return { or, nodes: kept }
}

/**
 * Builds one condition. List operators take an array, null and notnull take
 * nothing.
 *
 *   where('title', 'icontains', 'go')
 *   where('status', 'in', ['draft', 'published'])
 *   where('deleted', 'null')
 */
export function where(field: string, op: Op, value?: Value | readonly Value[]): Cond {
  if (!takesValue(op) || value === undefined) return { field, op, values: [] }
  return { field, op, values: Array.isArray(value) ? [...value] : [value as Value] }
}

export function sort(field: string, desc = false): Sort {
  return { field, desc }
}

type StringOp =
  | 'eq'
  | 'ne'
  | 'in'
  | 'nin'
  | 'like'
  | 'nlike'
  | 'ilike'
  | 'nilike'
  | 'contains'
  | 'icontains'
  | 'prefix'
  | 'suffix'
type OrderedOp = 'eq' | 'ne' | 'gt' | 'gte' | 'lt' | 'lte' | 'in' | 'nin'
type EqualityOp = 'eq' | 'ne'

type OpFor<V> =
  | (NonNullable<V> extends string ? StringOp : NonNullable<V> extends boolean ? EqualityOp : OrderedOp)
  | (null extends V ? 'null' | 'notnull' : never)

type ValueFor<V, O> = O extends 'null' | 'notnull'
  ? []
  : O extends 'in' | 'nin'
    ? [values: readonly NonNullable<V>[]]
    : [value: NonNullable<V>]

type Key<T> = keyof T & string

/** {@link where} and {@link sort}, typed against a row type. */
export interface Builder<T> {
  where<K extends Key<T>, O extends OpFor<T[K]>>(field: K, op: O, ...value: ValueFor<T[K], O>): Cond
  sort(field: Key<T>, desc?: boolean): Sort
  and: typeof and
  or: typeof or
}

/**
 * Returns the builder functions typed against T, so fields, operators and
 * values are checked at compile time. Matching operators need a string
 * field, and null and notnull need a nullable one.
 *
 *   type Post = { title: string; views: number; deleted: Date | null }
 *   const p = builder<Post>()
 *   p.and(p.where('title', 'icontains', 'go'), p.where('deleted', 'null'))
 */
export function builder<T>(): Builder<T> {
  return { where, sort, and, or } as Builder<T>
}
