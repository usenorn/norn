<script lang="ts">
	import type { ComponentProps } from "svelte";
	import type NewIssueDialog from "#lib/issues/new-issue-dialog.svelte";
	import { showFailure, showPending } from "#lib/toast/toasts.js";

	let { open = $bindable(false), ...rest }: ComponentProps<typeof NewIssueDialog> = $props();

	const latestIdleMs = 4000;
	const withoutIdleMs = 1500;

	let Dialog = $state.raw<typeof NewIssueDialog>();
	let asked: Promise<void> | undefined;

	function load(): Promise<void> {
		asked ??= import("#lib/issues/new-issue-dialog.svelte").then(
			(loaded) => {
				Dialog = loaded.default;
			},
			(refusal) => {
				asked = undefined;

				throw refusal;
			}
		);

		return asked;
	}

	async function present() {
		const settle = showPending("Opening the new issue form…");

		try {
			await load();
		} catch {
			open = false;
			showFailure("The new issue form could not be loaded.", {
				action: "Try again",
				onaction: () => (open = true),
			});
		} finally {
			settle();
		}
	}

	$effect(() => {
		if (open && !Dialog) void present();
	});

	$effect(() => {
		const ahead = () => void load().catch(() => {});

		if (typeof requestIdleCallback !== "function") {
			const timer = setTimeout(ahead, withoutIdleMs);

			return () => clearTimeout(timer);
		}

		const idle = requestIdleCallback(ahead, { timeout: latestIdleMs });

		return () => cancelIdleCallback(idle);
	});
</script>

{#if Dialog}
	<Dialog bind:open {...rest} />
{/if}
