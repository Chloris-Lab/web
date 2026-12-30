<script lang="ts">
	import logo from '#lib/assets/chloris.png';
	import MessagesView from '#lib/components/MessagesView.svelte';
	import PromptBar from '#lib/components/PromptBar.svelte';
	import GradientBlinds from '#lib/components/GradientBlinds.svelte';
	import { activeConversation, createNewConversation } from '#lib/stores/conversations.svelte';
	import { modelsStore, selectModel } from '#lib/stores/models.svelte';
	import {
		stopGeneration,
		isGenerating,
		sendMessage,
		pickModelId
	} from '#lib/chat/generation.svelte';

	const conversation = $derived(activeConversation());
	const generating = $derived(!!conversation && isGenerating(conversation.id));
	const models = $derived(
		modelsStore.list.map((model) => ({
			key: model.id,
			name: model.name,
			tag: model.parameters
		}))
	);

	const handleStop = (): void => {
		stopGeneration();
	};

	const handleSend = (text: string, detail: { model?: { key: string } }): void => {
		if (detail.model?.key) selectModel(detail.model.key);
		let target = activeConversation();
		if (!target) {
			createNewConversation(detail.model?.key ?? pickModelId() ?? 'petal-1-150m');
			target = activeConversation();
		}
		if (target) sendMessage(target, text);
	};

	function onKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape' && generating) {
			stopGeneration();
		}
	}
</script>

<svelte:window onkeydown={onKeydown} />

{#if conversation}
	<MessagesView />
	<div class="pb-6">
		<PromptBar
			placeholder="Ask anything…"
			{models}
			defaultModel={modelsStore.selectedId}
			background="var(--surface)"
			color="var(--ink)"
			menuBackground="var(--surface-2)"
			width={900}
			maxRows={5}
			busy={generating}
			onStop={handleStop}
			onSend={handleSend}
		/>
	</div>
{:else}
	<div class="relative min-h-0 flex-1">
		<div class="absolute inset-0 overflow-hidden" aria-hidden="true">
			<GradientBlinds
				gradientColors={['#E6C94A', '#E8E5DC', '#E6C94A']}
				angle={25}
				spotlightRadius={0.5}
				lightColor="#E8E5DC"
			/>
		</div>
		<div class="relative z-10 flex h-full flex-col justify-center px-4 pb-6">
			<div
				class="relative isolate mx-auto mb-6 flex w-full max-w-[900px] items-center justify-center gap-4 px-5 py-3"
			>
				<div
					class="pointer-events-none absolute top-1/2 left-1/2 -z-10 h-28 w-[min(30rem,90%)] -translate-x-1/2 -translate-y-1/2 rounded-full bg-black/65 blur-2xl"
					aria-hidden="true"
				></div>
				<img
					src={logo}
					alt=""
					class="relative h-13 w-13 rounded-2xl bg-black object-cover shadow-[0_0_24px_rgba(0,0,0,0.85)]"
					aria-hidden="true"
				/>
				<h1
					class="relative font-display text-3xl font-semibold tracking-tight text-ink [text-shadow:0_2px_18px_rgba(0,0,0,0.95),0_0_4px_rgba(0,0,0,0.9)]"
				>
					Petal
				</h1>
			</div>
			<PromptBar
				placeholder="Ask anything…"
				{models}
				defaultModel={modelsStore.selectedId}
				background="var(--surface)"
				color="var(--ink)"
				menuBackground="var(--surface-2)"
				width={900}
				maxRows={5}
				busy={generating}
				onStop={handleStop}
				onSend={handleSend}
			/>
		</div>
	</div>
{/if}
