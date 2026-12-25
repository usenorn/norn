<script lang="ts">
	import SectionDisclosure from "#lib/components/norn/section-disclosure.svelte";
	import AccessPanel from "#lib/components/norn/access-panel.svelte";
	import Heading from "#lib/components/norn/heading.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import CircleAlert from "@lucide/svelte/icons/circle-alert";
	import CircleX from "@lucide/svelte/icons/circle-x";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import { authPath } from "#lib/auth/return-to.js";
	import SsoLink from "#lib/auth/sso-link.svelte";
	import Diagnostics from "#lib/components/norn/diagnostics.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import StepList, { type Step } from "#lib/components/norn/step-list.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Progress } from "#lib/components/ui/progress/index.js";
	import { referenceLine, stageFixes, stageTitle } from "#lib/auth/sso.js";
	import type { SsoExchange } from "#lib/auth/types.js";
	import { ssoPreviewStates } from "./preview";
	import type { PageProps } from "./$types";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV ? ssoPreviewStates[page.url.searchParams.get("state") ?? ""] : undefined
	);

	const auth = $derived({ ...data.auth, ...preview?.auth });
	const exchange = $derived<SsoExchange>(preview?.exchange ?? data.exchange);
	const provider = $derived(auth.sso?.name || data.provider || "your identity provider");

	let elapsedMs = $state(0);

	onMount(() => {
		const startedAt = performance.now();
		const tick = setInterval(() => (elapsedMs = performance.now() - startedAt), 100);

		if (exchange.status === "pending" && exchange.authorizationUrl) {
			window.location.assign(exchange.authorizationUrl);
		}

		return () => clearInterval(tick);
	});

	const returnTo = $derived(page.url.searchParams.get("return_to") ?? "/");

	const elapsed = $derived(`${(elapsedMs / 1000).toFixed(1)}s`);

	const returning = $derived(exchange.status === "pending" && exchange.phase === "returning");

	const stage = $derived(returning ? "Signing in" : "Redirecting");
	const line = $derived(
		returning
			? `${provider} sent you back. We're checking the response and starting your session.`
			: `Taking you to ${provider}. You'll come back here automatically.`
	);
	const escape = $derived(returning ? "Cancel" : "Cancel and use a password");

	const steps = $derived<Step[]>(
		returning
			? [
					{ label: "Response received", state: "done" },
					{ label: "Signature verified", state: "done" },
					{ label: "Starting session", state: "active" },
				]
			: [
					{ label: "Request signed", state: "done" },
					{ label: `Handing off to ${provider}`, state: "active" },
					{ label: "Waiting for response", state: "waiting" },
				]
	);

	const report = $derived.by(() => {
		if (exchange.status !== "failed") return null;
		const { failure } = exchange;
		if (failure.kind === "rejected") {
			return {
				icon: CircleX,
				tone: "text-destructive",
				title: `${provider} wouldn't let you in`,
				body: "The provider rejected the sign-in before it reached us. Nothing is wrong with your Norn account.",
				fixTitle: "What to check",
				fixes: [
					`Are you assigned to the Norn app in ${provider}?`,
					`Does one of your ${provider} groups match a group mapped to this workspace?`,
					`If you're signed into two ${provider} accounts, sign out of the other one first.`,
				],
				primary: "Try again",
				secondary: "Sign in with password",
				diagnostics: failure.diagnostics,
				reference: referenceLine(failure.reference),
			};
		}
		if (failure.kind === "stage") {
			return {
				icon: TriangleAlert,
				tone: "text-destructive",
				title: stageTitle(failure.stage),
				body: failure.message,
				fixTitle: "What to check",
				fixes: stageFixes(failure.stage),
				primary: "Try again",
				secondary: "Sign in with password",
				diagnostics: failure.diagnostics,
				reference: referenceLine(failure.reference),
			};
		}
		if (failure.kind === "no_account") {
			return {
				icon: CircleAlert,
				tone: "text-warning",
				title: "Signed in, but there's no account here",
				body: `${provider} says you're ${failure.subject}. This workspace doesn't create accounts automatically, so someone has to invite you first.`,
				fixTitle: "What happens next",
				fixes: [
					`An admin invites ${failure.subject} and you sign in again.`,
					"Or an admin turns on just-in-time provisioning in Settings → Authentication.",
					"Nothing was created. You can close this tab safely.",
				],
				primary: "Request access",
				secondary: "Use another account",
				diagnostics: failure.diagnostics,
				reference: referenceLine(failure.reference),
			};
		}
		return {
			icon: TriangleAlert,
			tone: "text-destructive",
			title: `Couldn't reach ${provider}`,
			body: `The request timed out after ${failure.timeout}. This is between this instance and ${provider} — your account is fine.`,
			fixTitle: "What to check",
			fixes: [
				`Is ${provider} up? Check status.okta.com.`,
				"If this instance sits behind a proxy, confirm the proxy can reach okta.com.",
				"Password sign-in still works if an admin left it on.",
			],
			primary: "Try again",
			secondary: "Sign in with password",
			diagnostics: failure.diagnostics,
			reference: referenceLine(failure.reference),
		};
	});
</script>

<svelte:head><title>{report ? report.title : stage} · Norn</title></svelte:head>

<div class="my-auto flex w-full flex-col items-center gap-4">
	{#if !report}
		<div class="flex w-full max-w-90 flex-col items-center gap-5.5">
			<div class="flex w-full flex-col gap-3" aria-live="polite">
				<div class="flex items-baseline justify-between gap-2">
					<Heading as="h1" size="label">{stage}</Heading>
					<Metadata format="number">{elapsed}</Metadata>
				</div>
				<Progress indeterminate aria-label={stage} />
				<p class="text-md leading-normal text-ink-600 text-pretty">{line}</p>
			</div>

			<StepList {steps} class="w-full" />

			<Button href={authPath(page.url, "/sign-in")} variant="ghost" size="sm">{escape}</Button>
		</div>
	{:else}
		{@const ReportIcon = report.icon}
		<div class="flex w-full max-w-115 flex-col gap-3.5">
			<AccessPanel>
				<div class="flex items-start gap-2.5">
					<ReportIcon class="mt-0.5 size-4.5 shrink-0 {report.tone}" aria-hidden="true" />
					<div class="flex flex-col gap-1.5">
						<Heading as="h1" size="access">{report.title}</Heading>
						<p class="text-md leading-normal text-ink-600 text-pretty">{report.body}</p>
					</div>
				</div>

				<div class="flex flex-wrap gap-2">
					{#if data.workspace}
						<SsoLink workspace={data.workspace} {returnTo} size="access">{report.primary}</SsoLink>
					{:else}
						<Button href="/sign-in" size="access">{report.primary}</Button>
					{/if}
					<Button href={authPath(page.url, "/sign-in")} variant="secondary" size="access">{report.secondary}</Button>
				</div>

				<div class="flex flex-col gap-2">
					<Eyebrow class="text-ink-600">{report.fixTitle}</Eyebrow>
					<ul class="flex flex-col gap-2">
						{#each report.fixes as fix (fix)}
							<li class="flex items-start gap-2">
								<span class="mt-1.75 size-1 flex-none bg-muted-foreground" aria-hidden="true"></span>
								<span class="flex-1 text-md leading-normal text-ink-600">{fix}</span>
							</li>
						{/each}
					</ul>
				</div>

				<SectionDisclosure title="Technical details">
					<Diagnostics label="Details" entries={report.diagnostics} keyWidth="w-18 sm:w-24" />
				</SectionDisclosure>
			</AccessPanel>
			<p class="text-center font-mono text-xs break-all text-muted-foreground">
				{report.reference}
			</p>
		</div>
	{/if}
</div>
