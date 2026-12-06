<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import CopyIcon from '@lucide/svelte/icons/copy';
	import { Button } from '#lib/components/ui/button/index.js';

	let { text, label }: { text: string; label: string } = $props();
	let done = $state(false);

	async function copy() {
		await navigator.clipboard.writeText(text);
		done = true;
		setTimeout(() => (done = false), 1500);
	}
</script>

<Button variant="ghost" size="xs" class="text-muted-foreground" onclick={copy}>
	{#if done}<CheckIcon data-icon="inline-start" />Copied{:else}<CopyIcon data-icon="inline-start" />{label}{/if}
</Button>
