<script lang="ts">
	import Heading from "#lib/components/norn/heading.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SectionPanel from "#lib/components/norn/section-panel.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { onMount, tick } from "svelte";
	import { goto } from "$app/navigation";
	import { page } from "$app/state";

	import { attempt, outcomeLine, type ApiResult } from "#lib/api/attempt.js";
	import { api } from "#lib/api/index.js";
	import { showSuccess } from "#lib/toast/toasts.js";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Checkbox } from "#lib/components/ui/checkbox/index.js";
	import { Label } from "#lib/components/ui/label/index.js";
	import { Textarea } from "#lib/components/ui/textarea/index.js";
	import {
		appNoticeMessage,
		refusalLine,
		sourceControlPath,
		type SourceControlAppNotice,
		type SourceControlAppState,
		type SourceControlInstallation,
	} from "./source-control";

	let {
		workspaceId,
		workspaceSlug,
		application,
		notice,
		connectedTo = null,
		repositoryCount = 0,
		connectHref = "",
	}: {
		workspaceId: string;
		workspaceSlug: string;
		application: SourceControlAppState;
		connectedTo?: string | null;
		repositoryCount?: number;
		connectHref?: string;
		notice?: SourceControlAppNotice;
	} = $props();

	let manifestAction = $state("");
	let manifestBody = $state("");
	let manifestForm = $state.raw<HTMLFormElement | undefined>(undefined);

	let onOwnNetwork = $state(false);
	let authority = $state("");
	let leaving = $state(false);
	let chosen = $state("");
	let failure = $state<string | null>(null);

	// svelte-ignore state_referenced_locally
	const arrival = notice;
	const shownNotice = $derived(notice ?? arrival);

	onMount(() => {
		const { searchParams } = page.url;

		if (searchParams.has("registered") || searchParams.has("failed")) {
			void goto(sourceControlPath(workspaceSlug), { shallow: true, replace: true, reset: false });
		}
	});

	async function leave<T>(
		run: () => Promise<ApiResult<T>>,
		depart: (answer: T) => void | Promise<void>
	) {
		if (leaving) return;

		leaving = true;
		failure = null;

		const outcome = await attempt({ run });

		if (outcome.kind === "done") return depart(outcome.value);

		leaving = false;
		failure = outcomeLine(outcome, outcome.kind === "refused" ? refusalLine(outcome.problem) : "");
	}

	const register = () =>
		leave(
			() =>
				api.POST("/workspaces/{workspaceId}/source-control/application/registration", {
					params: { path: { workspaceId } },
					body: {
						allowPrivateAddress: onOwnNetwork || undefined,
						caCertificate: authority.trim() || undefined,
					},
				}),
			async (registration) => {
				manifestAction = `${registration.target}?state=${encodeURIComponent(registration.state)}`;
				manifestBody = registration.manifest;

				await tick();
				manifestForm?.submit();
			}
		);

	const signIn = () =>
		leave(
			() =>
				api.POST("/workspaces/{workspaceId}/source-control/application/authorization", {
					params: { path: { workspaceId } },
				}),
			({ url }) => {
				window.location.href = url;
			}
		);

	async function use(handle: string, installation: SourceControlInstallation) {
		if (chosen) return;

		chosen = installation.externalId;
		failure = null;

		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/source-control/connections", {
					params: { path: { workspaceId } },
					body: {
						provider: "github",
						installationHandle: handle,
						installationId: installation.externalId,
					},
				}),
		});

		if (outcome.kind === "done") {
			await goto(sourceControlPath(workspaceSlug), { reset: false });
			showSuccess(`Connected as ${installation.accountLogin}`);
		} else {
			failure = outcomeLine(outcome, outcome.kind === "refused" ? refusalLine(outcome.problem) : "");
		}

		chosen = "";
	}
</script>

<svelte:window
	onpageshow={(event) => {
		if (event.persisted) leaving = false;
	}}
/>

<SectionPanel>
	<Heading>GitHub</Heading>

	{#if shownNotice?.kind === "registered"}
		<Notice variant="success" title="The application is registered">
			{appNoticeMessage(shownNotice)}
		</Notice>
	{:else if shownNotice}
		<Alert.Root variant="destructive">
			<Alert.Title>Couldn’t finish connecting GitHub</Alert.Title>
			<Alert.Description>{appNoticeMessage(shownNotice)}</Alert.Description>
		</Alert.Root>
	{/if}

	{#if failure}
		<Notice variant="destructive" title="Couldn’t update the GitHub connection">{failure}</Notice>
	{/if}

	{#if application.kind === "choosing"}
		<SupportingText>
			Choose which installation Norn acts through. Only the repositories you granted it are
			reachable, and you can change that on GitHub at any time.
		</SupportingText>

		<ul class="flex flex-col gap-2">
			{#each application.installations as installation (installation.externalId)}
				<li
					class="flex flex-col gap-2 rounded-md border border-line-subtle p-3 sm:flex-row sm:items-center sm:justify-between"
				>
					<div class="flex min-w-0 flex-col gap-0.5">
						<p class="truncate text-sm font-medium text-ink-900">
							{installation.accountLogin}
						</p>
						{#if installation.accountKind}
							<SupportingText>{installation.accountKind}</SupportingText>
						{/if}
					</div>
					<Button
						variant="secondary"
						loading={chosen === installation.externalId}
						disabled={chosen !== ""}
						onclick={() => use(application.handle, installation)}
					>
						Use this one
					</Button>
				</li>
			{/each}
		</ul>
	{:else if application.kind === "registered"}
		<SupportingText>
			Norn acts as an installed application rather than as one person. Nobody's personal token
			is involved, and the connection survives them leaving.
		</SupportingText>

		<ol class="flex flex-col gap-4">
			<li class="flex min-w-0 gap-3">
				<span
					class="mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-full border font-mono text-2xs {application.installed
						? 'border-success/40 text-success'
						: 'border-line-strong text-ink-900'}"
					aria-hidden="true"
				>
					{application.installed ? "✓" : "1"}
				</span>
				<div class="flex min-w-0 flex-1 flex-col gap-1.5">
					<p class="text-sm leading-normal text-ink-900 text-pretty">
						{#if application.installed && application.installedOn.length > 0}
							Installed on {application.installedOn.join(", ")}.
						{:else if application.installed}
							Installed on GitHub.
						{:else}
							Install it on the organisation and repositories you want watched.
						{/if}
					</p>
					{#if application.installUrl}
						<Button
							variant={application.installed ? "secondary" : "default"}
							size="sm"
							class="w-max"
							href={application.installUrl}
							rel="external"
						>
							{application.installed ? "Change permissions" : "Install on GitHub"}
						</Button>
					{/if}
				</div>
			</li>

			<li class="flex min-w-0 gap-3">
				<span
					class="mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-full border font-mono text-2xs {connectedTo
						? 'border-success/40 text-success'
						: application.installed
							? 'border-line-strong text-ink-900'
							: 'border-line-subtle text-muted-foreground'}"
					aria-hidden="true"
				>
					{connectedTo ? "✓" : "2"}
				</span>
				<div class="flex min-w-0 flex-1 flex-col gap-1.5">
					<p
						class="text-sm leading-normal text-pretty {application.installed || connectedTo
							? 'text-ink-900'
							: 'text-muted-foreground'}"
					>
						{#if connectedTo}
							Connected as {connectedTo}.
						{:else if application.installed}
							Sign in to GitHub and choose which installation Norn acts through.
						{:else}
							Then sign in to choose which installation Norn acts through. There is nothing
							to choose until it is installed.
						{/if}
					</p>
					{#if application.installed && !connectedTo}
						<Button size="sm" class="w-max" loading={leaving} onclick={signIn}>
							{leaving ? "Opening GitHub" : "Connect GitHub"}
						</Button>
					{/if}
				</div>
			</li>

			<li class="flex min-w-0 gap-3">
				<span
					class="mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-full border font-mono text-2xs {repositoryCount >
					0
						? 'border-success/40 text-success'
						: connectedTo
							? 'border-line-strong text-ink-900'
							: 'border-line-subtle text-muted-foreground'}"
					aria-hidden="true"
				>
					{repositoryCount > 0 ? "✓" : "3"}
				</span>
				<div class="flex min-w-0 flex-1 flex-col gap-1.5">
					<p
						class="text-sm leading-normal text-pretty {connectedTo
							? 'text-ink-900'
							: 'text-muted-foreground'}"
					>
						{#if repositoryCount === 1}
							Watching 1 repository.
						{:else if repositoryCount > 1}
							Watching {repositoryCount} repositories.
						{:else if connectedTo}
							Choose the repositories Norn watches. Until one is connected, everything GitHub
							sends is discarded.
						{:else}
							Then choose the repositories Norn watches.
						{/if}
					</p>
					{#if connectedTo && repositoryCount === 0 && connectHref}
						<Button size="sm" class="w-max" href={connectHref}>Connect a repository</Button>
					{/if}
				</div>
			</li>
		</ol>
	{:else if application.kind === "unregistered" && application.canRegister}
		<SupportingText>
			This instance holds no GitHub application yet. Registering one takes you to GitHub to
			confirm; it hands back the keys, and nothing is copied by hand.
		</SupportingText>
		<div class="flex items-start gap-2.5">
			<Checkbox
				id="application-on-own-network"
				checked={onOwnNetwork}
				disabled={leaving}
				onCheckedChange={(checked) => (onOwnNetwork = checked === true)}
			/>
			<div class="flex flex-col gap-0.5">
				<Label for="application-on-own-network">This instance is on our own network</Label>
				<SupportingText>
					Grant this application the exception it needs to reach an enterprise instance on a
					private address. Leave it off for github.com.
				</SupportingText>
			</div>
		</div>

		{#if onOwnNetwork}
			<div class="flex flex-col gap-1.5">
				<Label for="application-authority">Certificate authority</Label>
				<Textarea
					id="application-authority"
					bind:value={authority}
					disabled={leaving}
					rows={4}
					placeholder="-----BEGIN CERTIFICATE-----"
				/>
				<SupportingText>
					Only needed when the instance presents a certificate no public authority signed.
				</SupportingText>
			</div>
		{/if}

		<Button loading={leaving} onclick={register} class="self-start">
			{leaving ? "Opening GitHub" : "Register the application"}
		</Button>
	{:else}
		<SupportingText>
			This instance cannot act as a GitHub application. Hold a personal access token below
			instead.
		</SupportingText>
	{/if}
</SectionPanel>

{#if manifestAction}
	<form bind:this={manifestForm} method="POST" action={manifestAction} class="hidden">
		<input type="hidden" name="manifest" value={manifestBody} />
	</form>
{/if}
