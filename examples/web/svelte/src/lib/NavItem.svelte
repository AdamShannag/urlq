<script lang="ts">
	import { cn } from '#lib/utils.js';

	let {
		active,
		onclick,
		title,
		sub,
		mono = false
	}: { active: boolean; onclick: () => void; title: string; sub: string; mono?: boolean } = $props();
</script>

<button
	type="button"
	{onclick}
	aria-current={active || undefined}
	class={cn(
		'hover:bg-active/60 focus-visible:ring-ring/50 flex w-full flex-col items-start gap-0.5 rounded-md px-3 py-1.5 text-left transition-colors focus-visible:ring-2 focus-visible:outline-none',
		active && 'bg-active hover:bg-active'
	)}
>
	<span class={cn('text-[13px] leading-5', mono && 'font-mono', active ? 'text-foreground font-medium' : 'text-foreground/85')}>
		{title}
	</span>
	<span class="text-faint w-full truncate text-xs leading-4">{sub}</span>
</button>
