<script lang="ts">
	import { PanelRightClose, PanelRightOpen } from '@lucide/svelte';
	import { useSidebar } from '#lib/components/ui/sidebar/index.js';

	const sidebar = useSidebar();
	const expanded = $derived(sidebar.isMobile ? sidebar.openMobile : sidebar.open);
</script>

<button
	type="button"
	class="fixed top-2 left-3 z-20 flex h-8 w-8 items-center justify-center rounded-md text-[#b3b3b3] transition-colors hover:bg-[#141414] hover:text-white focus-visible:ring-2 focus-visible:ring-petal focus-visible:outline-hidden"
	aria-label={expanded ? 'Close sidebar' : 'Open sidebar'}
	onclick={() => sidebar.toggle()}
>
	{#if expanded}
		<PanelRightClose size={18} aria-hidden="true" />
	{:else}
		<PanelRightOpen size={18} aria-hidden="true" />
	{/if}
</button>
