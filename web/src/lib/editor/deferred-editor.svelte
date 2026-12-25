<script lang="ts">
	import { onMount, type ComponentProps } from "svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import { pastedFiles } from "#lib/editor/clipboard.js";
	import {
		emptyDocument,
		plainDocument,
		plainText,
		type DocumentNode,
	} from "#lib/editor/document.js";
	import type RichEditor from "#lib/editor/editor.svelte";

	let {
		document = $bindable(emptyDocument),
		autofocus = false,
		...rest
	}: ComponentProps<typeof RichEditor> = $props();

	let Rich = $state.raw<typeof RichEditor>();
	let arrived: typeof RichEditor | undefined;
	let editor = $state.raw<ReturnType<typeof RichEditor>>();
	let field = $state.raw<HTMLTextAreaElement | null>(null);
	let failed = $state(false);
	let resume = $state(false);
	let composing = false;

	const text = $derived(plainText(document));

	async function load() {
		failed = false;

		try {
			arrived = (await import("#lib/editor/editor.svelte")).default;
		} catch {
			failed = true;

			return;
		}

		if (!composing) take();
	}

	function take() {
		if (!arrived) return;

		resume ||= field !== null && window.document.activeElement === field;
		Rich = arrived;
	}

	onMount(() => {
		void load();

		if (autofocus) field?.focus();
	});

	export function settle(taskId: string, content: DocumentNode): boolean {
		return editor?.settle(taskId, content) ?? false;
	}

	export function abandon(taskId: string) {
		editor?.abandon(taskId);
	}

	export function pending(taskId: string): boolean {
		return editor?.pending(taskId) ?? false;
	}

	export function focus() {
		if (editor) editor.focus();
		else if (field) field.focus();
		else resume = true;
	}
</script>

{#if Rich}
	<Rich bind:this={editor} bind:document autofocus={autofocus || resume} {...rest} />
{:else if text !== null}
	<Textarea
		bind:ref={field}
		bind:value={() => text, (written) => (document = plainDocument(written))}
		variant="seamless"
		id={rest.id}
		class="{rest.minHeight ?? 'min-h-16'} box-content px-0 py-2 {rest.class ?? ''}"
		aria-label={rest.label ?? "Description"}
		aria-describedby={rest["aria-describedby"]}
		aria-invalid={rest["aria-invalid"]}
		placeholder={rest.placeholder ?? "Write something…"}
		disabled={rest.disabled}
		oncompositionstart={() => (composing = true)}
		oncompositionend={() => {
			composing = false;
			take();
		}}
		onpaste={(event) => {
			const files = pastedFiles(event.clipboardData);

			if (files.length === 0 || !rest.onfiles) return;

			event.preventDefault();
			rest.onfiles(files);
		}}
		onkeydown={(event) => {
			if (event.key !== "Enter" || !(event.metaKey || event.ctrlKey)) return;
			if (rest.onmetaenter?.()) event.preventDefault();
		}}
	/>
{:else if failed}
	<div class="flex flex-wrap items-center gap-2 py-2 text-sm text-muted-foreground" role="alert">
		The editor could not be loaded.
		<Button type="button" variant="secondary" size="sm" onclick={() => void load()}>Try again</Button>
	</div>
{:else}
	<div class="flex flex-col gap-2 py-3 {rest.minHeight ?? 'min-h-16'}" aria-busy="true">
		<Skeleton class="h-4 w-full" />
		<Skeleton class="h-4 w-2/3" />
	</div>
{/if}
