<script lang="ts">
	import { AlertTriangle, RotateCcw } from '@lucide/svelte';
	import { conversationsStore } from '#lib/stores/conversations.svelte';
	import { loadModels, modelsStore } from '#lib/stores/models.svelte';

	const warning = $derived.by(() => {
		if (!conversationsStore.persistent) {
			return 'Local storage unavailable: history will not survive a reload.';
		}
		if (conversationsStore.corrupted) {
			return 'Local history was corrupted and has been reset.';
		}
		return '';
	});
</script>

<div class="flex flex-col gap-2">
	{#if modelsStore.status === 'error'}
		<button
			type="button"
			class="flex items-center gap-2 rounded-lg border border-dashed border-petal/40 bg-petal/10 px-2.5 py-2 text-left text-[12px] text-petal hover:brightness-95"
			onclick={() => loadModels()}
		>
			<AlertTriangle size={14} class="shrink-0" />
			<span class="flex-1">Server unreachable.</span>
			<RotateCcw size={14} class="shrink-0" />
		</button>
	{/if}
	{#if warning}
		<p class="rounded-lg bg-[#141414] px-2.5 py-2 text-[12px] leading-snug text-petal">
			{warning}
		</p>
	{/if}
</div>
