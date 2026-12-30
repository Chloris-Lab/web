<script lang="ts">
	import { SquarePen, X } from '@lucide/svelte';
	import logo from '#lib/assets/chloris.png';
	import * as Sidebar from '#lib/components/ui/sidebar/index.js';
	import ConversationList from '#lib/components/ConversationList.svelte';
	import StatusBar from '#lib/components/StatusBar.svelte';
	import SidebarAccount from '#lib/components/sidebar-account.svelte';
	import { closeConversation } from '#lib/stores/conversations.svelte';

	const sidebar = Sidebar.useSidebar();

	function startNewChat(): void {
		closeConversation();
		sidebar.setOpenMobile(false);
	}

	function closeMobile(): void {
		sidebar.setOpenMobile(false);
	}
</script>

<Sidebar.Root collapsible="offcanvas">
	<Sidebar.Header class="gap-2 px-3 pt-2 pb-3">
		<div class="flex h-8 items-center gap-2 pl-10">
			<img
				src={logo}
				alt=""
				class="h-7 w-7 rounded-lg bg-black object-cover shadow-sm"
				aria-hidden="true"
			/>
			<span class="font-display text-[17px] font-semibold tracking-tight text-white">Petal Web</span
			>
			<button
				type="button"
				class="ml-auto rounded-md p-1.5 text-[#b3b3b3] hover:bg-[#141414] md:hidden"
				aria-label="Close menu"
				onclick={() => sidebar.setOpenMobile(false)}
			>
				<X size={18} />
			</button>
		</div>
		<button
			type="button"
			class="new-chat-button flex h-9 w-full items-center justify-start gap-1.5 rounded-lg bg-neutral-800 px-3 text-[13px] font-medium text-white transition-colors hover:bg-petal hover:text-black active:scale-[0.98]"
			onclick={startNewChat}
		>
			<SquarePen size={15} />
			New chat
		</button>
	</Sidebar.Header>
	<Sidebar.Content
		class="[scrollbar-width:thin] overflow-y-auto px-2 [&::-webkit-scrollbar]:w-1.5 [&::-webkit-scrollbar-thumb]:rounded-full [&::-webkit-scrollbar-thumb]:border-0 [&::-webkit-scrollbar-thumb]:bg-[#262626] [&::-webkit-scrollbar-track]:bg-transparent"
	>
		<Sidebar.Group>
			<Sidebar.GroupLabel
				class="pt-1 text-[11px] font-medium tracking-wider text-[#9c9c9c] uppercase"
				>Conversations</Sidebar.GroupLabel
			>
			<Sidebar.GroupContent>
				<ConversationList onnavigate={closeMobile} />
			</Sidebar.GroupContent>
		</Sidebar.Group>
	</Sidebar.Content>
	<Sidebar.Footer class="gap-2 px-2 py-2">
		<StatusBar />
		<SidebarAccount />
	</Sidebar.Footer>
	<Sidebar.Rail />
</Sidebar.Root>

<style>
	.new-chat-button:hover {
		background: var(--petal);
		color: #000000;
	}
</style>
