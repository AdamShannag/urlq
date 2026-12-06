<script lang="ts">
	import { takesList, takesValue, type FieldSpec, type Op, type Schema } from '@adamshannag/urlq';
	import { inputType, opLabels, type EditCond } from '@urlq-demo/shared';
	import XIcon from '@lucide/svelte/icons/x';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import { cn } from '#lib/utils.js';

	let {
		cond,
		schema,
		onchange,
		onremove
	}: {
		cond: EditCond;
		schema: Schema;
		onchange: (next: EditCond, typing?: boolean) => void;
		onremove: () => void;
	} = $props();

	const spec = $derived(schema.fields.find((f) => f.name === cond.field));
	const list = $derived(takesList(cond.op));
	const chosen = $derived(new Set(cond.values.filter(Boolean)));

	const trigger = (extra: string) =>
		cn(
			'hover:bg-muted data-[state=open]:bg-muted dark:hover:bg-muted w-auto gap-1 rounded-md border-transparent bg-transparent py-0 pr-1 pl-1.5 text-[13px] shadow-none focus-visible:ring-2 data-[size=default]:h-7 dark:bg-transparent [&>svg]:size-3.5 [&>svg]:text-faint',
			extra
		);
	const chip = (on: boolean) =>
		cn(
			'focus-visible:ring-ring/50 h-6 rounded-md px-2 font-mono text-xs transition-colors focus-visible:ring-2 focus-visible:outline-none',
			on ? 'bg-foreground text-background' : 'bg-muted text-muted-foreground hover:text-foreground'
		);

	function setField(name: string) {
		const next = schema.fields.find((f) => f.name === name);
		if (!next) return;
		const op = next.ops.includes(cond.op) ? cond.op : next.ops.includes('icontains') ? 'icontains' : next.defaultOp;
		onchange({ ...cond, field: name, op, values: [next.type === 'bool' ? 'true' : ''] });
	}

	function setOp(op: Op) {
		const values = takesList(op) ? cond.values : cond.values.slice(0, 1);
		onchange({ ...cond, op, values: values.length ? values : [''] });
	}

	function toggle(v: string) {
		const next = list ? (chosen.has(v) ? [...chosen].filter((x) => x !== v) : [...chosen, v]) : [v];
		onchange({ ...cond, values: next.length ? next : [''] });
	}

	function fits(f: FieldSpec, value = '') {
		return value === '' || (f.type !== 'int' && f.type !== 'float') || Number.isFinite(Number(value));
	}
</script>

<div class="group/row bg-background flex flex-col gap-1.5 rounded-lg border p-1.5 pb-2" data-slot="filter-row">
	<div class="flex items-center gap-0.5">
		<Select.Root type="single" value={cond.field} onValueChange={setField}>
			<Select.Trigger aria-label="Field" class={trigger('font-mono font-medium')}>{cond.field}</Select.Trigger>
			<Select.Content class="max-h-80" align="start">
				<Select.Group>
					{#each schema.fields as f (f.name)}
						<Select.Item value={f.name} label={f.name} class="font-mono text-[13px]">
							{f.name}
							<span class="text-faint ml-auto pl-4 font-sans text-xs">{f.type}</span>
						</Select.Item>
					{/each}
				</Select.Group>
			</Select.Content>
		</Select.Root>
		<Select.Root type="single" value={cond.op} onValueChange={(v) => setOp(v as Op)}>
			<Select.Trigger aria-label="Operator" class={trigger('text-muted-foreground')}>{opLabels[cond.op]}</Select.Trigger>
			<Select.Content align="start">
				<Select.Group>
					{#each spec?.ops ?? [] as op (op)}
						<Select.Item value={op} label={opLabels[op]} class="text-[13px]">
							{opLabels[op]}
							<span class="text-faint ml-auto pl-4 font-mono text-xs">{op}</span>
						</Select.Item>
					{/each}
				</Select.Group>
			</Select.Content>
		</Select.Root>
		<Button
			variant="ghost"
			size="icon-xs"
			class="text-faint ml-auto opacity-60 group-hover/row:opacity-100 focus-visible:opacity-100"
			onclick={onremove}
			aria-label="Remove {cond.field} condition"
		>
			<XIcon />
		</Button>
	</div>
	{#if spec && takesValue(cond.op)}
		<div class="px-1.5">
			{#if spec.values}
				<div class="flex flex-wrap gap-1" role="group" aria-label="Values">
					{#each spec.values as v (v)}
						<button type="button" aria-pressed={chosen.has(v)} onclick={() => toggle(v)} class={chip(chosen.has(v))}>{v}</button>
					{/each}
				</div>
			{:else if spec.type === 'bool'}
				<div class="flex gap-1" role="group" aria-label="Value">
					{#each ['true', 'false'] as v (v)}
						<button
							type="button"
							aria-pressed={cond.values[0] === v}
							onclick={() => onchange({ ...cond, values: [v] })}
							class={chip(cond.values[0] === v)}>{v}</button
						>
					{/each}
				</div>
			{:else}
				<Input
					class="h-8 font-mono text-[13px]"
					type={list || !fits(spec, cond.values[0]) ? 'text' : inputType(spec)}
					step={spec.type === 'float' ? 'any' : undefined}
					placeholder={list ? 'a, b, c' : spec.type === 'string' ? 'text' : spec.type}
					value={list ? cond.values.join(', ') : cond.values[0]}
					oninput={(e) => {
						const v = e.currentTarget.value;
						onchange({ ...cond, values: list ? v.split(',') : [v] }, true);
					}}
					aria-label="{cond.field} value"
				/>
			{/if}
		</div>
	{/if}
</div>
