<script lang="ts">
	import LoadingStack from "#lib/components/norn/loading-stack.svelte";
	import RowGroup from "#lib/components/norn/row-group.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import Retry from "#lib/components/norn/retry.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { invalidate } from "#lib/api/invalidate.js";
	import { settingsControlsReady } from "#lib/settings/controls.svelte.js";
	import { keys } from "#lib/api/keys.js";
	import { page } from "$app/state";
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import Check from "@lucide/svelte/icons/check";
	import Merge from "@lucide/svelte/icons/merge";
	import Search from "@lucide/svelte/icons/search";
	import Tags from "@lucide/svelte/icons/tags";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import Ungroup from "@lucide/svelte/icons/ungroup";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import * as Empty from "#lib/components/ui/empty/index.js";
	import * as InputGroup from "#lib/components/ui/input-group/index.js";
	import * as Popover from "#lib/components/ui/popover/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import LabelDot from "#lib/labels/label-dot.svelte";
	import DirectoryRow from "#lib/settings/directory-row.svelte";
	import TeamKey from "#lib/components/norn/team-key.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import SettingsPage from "#lib/settings/settings-page.svelte";
	import { api } from "#lib/api/index.js";
	import { retryLine } from "#lib/api/attempt.js";
	import { SettingEdits } from "#lib/api/setting-edits.svelte.js";
	import DeleteLabelDialog from "#lib/labels/delete-label-dialog.svelte";
	import LabelEditor from "#lib/labels/label-editor.svelte";
	import MergeLabelDialog from "#lib/labels/merge-label-dialog.svelte";
	import {
		groupsOf,
		issueCount,
		kept,
		labelFailureMessage,
		labelsOf,
		matches,
		mergeTargets,
		readLabelFailure,
		refusedLabelFailure,
		sectioned,
		uncountedLabel,
		ungrouped,
		usageLabel,
		usageOf,
		withGroups,
		withLabels,
		type Label,
		type LabelBoard,
		type LabelGroup,
		type LabelUsage,
		type UsageRead,
	} from "#lib/labels/labels.js";
	import { labelSchema } from "#lib/labels/label-schema.js";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { labelsPreviewStates } from "./preview";
	import type { PageProps } from "./$types";
	import { showSuccess } from "#lib/toast/toasts.js";

	const labelFormId = "label-form";

	let { data }: PageProps = $props();

	const preview = $derived(
		import.meta.env.DEV
			? labelsPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);

	let editingId = $state("");
	let editorOpen = $state(false);
	const editorReady = settingsControlsReady();
	let nameField = $state<HTMLInputElement | null>(null);
	let query = $state("");
	let ungrouping = $state.raw<LabelGroup | null>(null);
	let ungroupOpen = $state(false);

	let mergeSource = $state<Label | null>(null);
	let mergeOpen = $state(false);
	let removalTarget = $state<Label | null>(null);
	let removalOpen = $state(false);
	let removalUsage = $state<UsageRead>({ kind: "counting" });

	let renamingGroupId = $state("");
	let renamedGroup = $state("");

	const edits = new SettingEdits<LabelBoard>(() => invalidate(keys.labels(data.workspace.id)));

	const loaded = $derived<LabelBoard>(preview?.board ?? data.board);
	const board = $derived(edits.over(loaded));
	const labels = $derived(labelsOf(board));
	const groups = $derived(groupsOf(board));
	const teams = $derived(preview?.teams ?? data.teams);
	const usage = $derived<LabelUsage>(preview?.usage ?? data.usage);
	const uncounted = $derived(usage.kind === "uncounted");
	const slug = $derived(page.params.workspace ?? "");

	const found = $derived(labels.filter((label) => matches(label, query)));
	const sections = $derived(sectioned(found, groups));
	const editing = $derived(labels.find((label) => label.id === editingId) ?? null);

	let opened = $state("");

	$effect(() => {
		const wanted = preview?.opens;

		if (!wanted || opened === wanted || labels.length === 0) return;

		opened = wanted;

		if (wanted === "editor") openEdit(labels[0]);
		if (wanted === "merge") openMerge(labels[0]);
		if (wanted === "delete") openRemoval(labels[0]);
	});

	const countLine = $derived(
		`${found.length} ${found.length === 1 ? "label" : "labels"} · ${
			groups.length === 0 ? "no groups" : `${groups.length} ${groups.length === 1 ? "group" : "groups"}`
		}`
	);

	function teamKeyOf(teamId: string | undefined): string {
		return teams.find((team) => team.id === teamId)?.key ?? "";
	}

	const form = superForm(defaults(zod4(labelSchema)), {
		id: labelFormId,
		SPA: true,
		validators: zod4Client(labelSchema),
		resetForm: false,
		invalidateAll: false,
		applyAction: false,
		onUpdate: async ({ form: pendingForm }) => {
			if (!pendingForm.valid) return;

			const { name, description, color, groupId, teamId } = pendingForm.data;
			const path = { workspaceId: data.workspace.id };
			const target = editing;

			let taken = false;

			const line = await edits.perform({
				control: "save",
				loaded: () => loaded,
				run: () =>
					target
						? api.PATCH("/workspaces/{workspaceId}/labels/{labelId}", {
								params: { path: { ...path, labelId: target.id } },
								body: { name, description, color, groupId: groupId || null },
							})
						: api.POST("/workspaces/{workspaceId}/labels", {
								params: { path },
								body: {
									name,
									description,
									color,
									...(groupId ? { groupId } : {}),
									...(teamId ? { teamId } : {}),
								},
							}),
				confirmed: (saved) => (value) => withLabels(value, (held) => kept(held, saved)),
				refused: (problem) => {
					const failure = readLabelFailure(problem);

					taken = failure.kind === "name_taken";

					return labelFailureMessage(failure);
				},
			});

			if (line !== null) {
				setError(pendingForm, taken ? "name" : "", line);

				return;
			}

			showSuccess(target ? `${name} was saved.` : `${name} was added.`);
			closeEditor();
		},
	});
	const { enhance, submitting, reset } = form;

	function openCreate() {
		editingId = "";
		reset({ data: { name: "", description: "", color: "cyan", groupId: "", teamId: "" } });
		editorOpen = true;
	}

	function openEdit(label: Label) {
		editingId = label.id;
		reset({
			data: {
				name: label.name,
				description: label.description,
				color: label.color,
				groupId: label.groupId ?? "",
				teamId: label.teamId ?? "",
			},
		});
		editorOpen = true;
	}

	function closeEditor() {
		editorOpen = false;
		editingId = "";
	}

	function openMerge(label: Label) {
		mergeSource = label;
		mergeOpen = true;
	}

	async function countUsage(label: Label) {
		removalUsage = { kind: "counting" };

		if (preview) {
			removalUsage = { kind: "counted", issues: usageOf(usage, label) ?? 0 };

			return;
		}

		const settle = (read: UsageRead) => {
			if (removalTarget?.id === label.id) removalUsage = read;
		};

		try {
			const { data: read, error, response } = await api.GET(
				"/workspaces/{workspaceId}/labels/{labelId}/usage",
				{ params: { path: { workspaceId: data.workspace.id, labelId: label.id } } }
			);

			if (error || !read) {
				settle({ kind: "refused", failure: refusedLabelFailure(error, response?.status ?? 0) });

				return;
			}

			settle({ kind: "counted", issues: read.issues });
		} catch {
			settle({ kind: "refused", failure: { kind: "unavailable" } });
		}
	}

	function openRemoval(label: Label) {
		removalTarget = label;
		removalOpen = true;
		void countUsage(label);
	}

	function retryUsage() {
		if (removalTarget) void countUsage(removalTarget);
	}

	function mergeInstead() {
		const label = removalTarget;
		removalOpen = false;

		if (label) openMerge(label);
	}

	async function confirmRemoval(): Promise<string | null> {
		const label = removalTarget;
		const counted = removalUsage;

		if (!label || counted.kind !== "counted") return null;

		const line = await edits.perform({
			control: "remove",
			loaded: () => loaded,
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/labels/{labelId}", {
					params: {
						path: { workspaceId: data.workspace.id, labelId: label.id },
						query: { acknowledgedIssues: counted.issues },
					},
				}),
			confirmed: () => (value) =>
				withLabels(value, (held) => held.filter((row) => row.id !== label.id)),
			refused: (problem) => {
				const failure = readLabelFailure(problem);

				if (failure.kind === "usage_changed") {
					removalUsage = { kind: "counted", issues: failure.issues };
				}

				return labelFailureMessage(failure);
			},
		});

		if (line === null) showSuccess(`${label.name} was removed from ${issueCount(counted.issues)}.`);

		return line;
	}

	async function confirmMerge(targetId: string): Promise<string | null> {
		const source = mergeSource;
		const target = labels.find((label) => label.id === targetId);

		if (!source || !target) return null;

		const line = await edits.perform({
			control: "merge",
			loaded: () => loaded,
			run: () =>
				api.POST("/workspaces/{workspaceId}/labels/{labelId}/merge", {
					params: { path: { workspaceId: data.workspace.id, labelId: source.id } },
					body: { intoLabelId: target.id },
				}),
			confirmed: (survivor) => (value) =>
				withLabels(value, (held) => kept(held.filter((row) => row.id !== source.id), survivor)),
			refused: (problem) => labelFailureMessage(readLabelFailure(problem)),
		});

		if (line === null) showSuccess(`${source.name} was merged into ${target.name}.`);

		return line;
	}

	async function createGroup(name: string): Promise<{ group: LabelGroup } | { line: string }> {
		let made: LabelGroup | undefined;

		const line = await edits.perform({
			control: "new-group",
			loaded: () => loaded,
			run: () =>
				api.POST("/workspaces/{workspaceId}/label-groups", {
					params: { path: { workspaceId: data.workspace.id } },
					body: { name },
				}),
			confirmed: (group) => {
				made = group;

				return (value) => withGroups(value, (held) => kept(held, group));
			},
			refused: (problem) => labelFailureMessage(readLabelFailure(problem)),
		});

		return made ? { group: made } : { line: line ?? retryLine };
	}

	function startRenamingGroup(group: LabelGroup) {
		edits.forgive(group.id);
		renamingGroupId = group.id;
		renamedGroup = group.name;
	}

	function stopRenamingGroup() {
		renamingGroupId = "";
		renamedGroup = "";
	}

	async function confirmGroupRename(group: LabelGroup) {
		const name = renamedGroup.trim();

		if (!name || name === group.name) {
			stopRenamingGroup();

			return;
		}

		if (edits.saving(group.id)) return;

		const line = await edits.perform({
			control: group.id,
			loaded: () => loaded,
			run: () =>
				api.PATCH("/workspaces/{workspaceId}/label-groups/{groupId}", {
					params: { path: { workspaceId: data.workspace.id, groupId: group.id } },
					body: { name },
				}),
			confirmed: (saved) => (value) => withGroups(value, (held) => kept(held, saved)),
			refused: (problem) => labelFailureMessage(readLabelFailure(problem)),
		});

		if (line !== null) return;

		showSuccess(`${group.name} is now ${name}.`);
		stopRenamingGroup();
	}

	function onRenameKey(event: KeyboardEvent, group: LabelGroup) {
		if (event.key === "Enter") {
			event.preventDefault();
			void confirmGroupRename(group);
		}

		if (event.key === "Escape" && !edits.saving(group.id)) {
			event.preventDefault();
			stopRenamingGroup();
		}
	}

	function askToUngroup(group: LabelGroup) {
		ungrouping = group;
		ungroupOpen = true;
	}

	async function ungroup(): Promise<string | null> {
		const group = ungrouping;

		if (!group) return null;

		const line = await edits.perform({
			control: "ungroup",
			loaded: () => loaded,
			run: () =>
				api.DELETE("/workspaces/{workspaceId}/label-groups/{groupId}", {
					params: { path: { workspaceId: data.workspace.id, groupId: group.id } },
				}),
			confirmed: () => (value) => ungrouped(value, group.id),
			refused: (problem) => labelFailureMessage(readLabelFailure(problem)),
		});

		if (line === null) {
			showSuccess(`${group.name} was removed. Its labels are still here, no longer exclusive.`);
		}

		return line;
	}
</script>

<svelte:head><title>Labels · {data.workspace.name} · Norn</title></svelte:head>

<SettingsPage
	title="Labels"
	description="Labels shared across teams"
	meta={board.kind === "loading" ? "loading" : String(labels.length)}
>
	{#snippet actions()}
		<Popover.Root
			open={editorOpen}
			onOpenChange={(next) => {
				if ($submitting) return;

				editorOpen = next;

				if (!next) editingId = "";
			}}
		>
			<Popover.Trigger disabled={!editorReady() || board.kind !== "ready"}>
				{#snippet child({ props })}
					<Button {...props} onclick={openCreate}>
						<Chisel name="add" />
						New label
					</Button>
				{/snippet}
			</Popover.Trigger>
			<Popover.Content
				align="end"
				size="body"
				class="w-[min(20rem,calc(100vw-2rem))]"
				onOpenAutoFocus={(event) => {
					if (!nameField) return;
					event.preventDefault();
					nameField.focus({ preventScroll: true });
				}}
			>
				<Popover.Header class="pb-2">
					<Popover.Title>{editing ? "Edit label" : "New label"}</Popover.Title>
				</Popover.Header>

				<form id={labelFormId} method="POST" use:enhance>
					<LabelEditor
						bind:nameField
						{form}
						formId={labelFormId}
						{groups}
						{teams}
						editing={editing !== null}
						submitting={$submitting}
						oncreategroup={createGroup}
						oncancel={closeEditor}
					/>
				</form>
			</Popover.Content>
		</Popover.Root>
	{/snippet}

	{#if board.kind === "loading"}
		<LoadingStack label="Loading labels" class="gap-2">
			{#each [0, 1, 2, 3] as row (row)}
				<Skeleton class="h-10 w-full" />
			{/each}
		</LoadingStack>
	{:else if board.kind === "unavailable"}
		<LoadFailure resource="the labels" retry source={keys.labels(data.workspace.id)} />
	{:else if labels.length === 0}
		<Empty.Root>
			<Empty.Media variant="icon"><Tags aria-hidden="true" /></Empty.Media>
			<Empty.Header>
				<Empty.Title>No labels yet</Empty.Title>
				<Empty.Description>
					Labels are for the crosscutting things status cannot say — bug, needs spec, tech debt.
					Four or five is usually the whole set.
				</Empty.Description>
			</Empty.Header>
			<Empty.Content>
				<Button disabled={!editorReady()} onclick={openCreate}>
					<Chisel name="add" />
					New label
				</Button>
			</Empty.Content>
		</Empty.Root>
	{:else}
		<div class="flex flex-col gap-4">
			<div class="flex flex-wrap items-center gap-3">
				<InputGroup.Root class="min-w-0 flex-1">
					<InputGroup.Addon>
						<Chisel name="search" />
					</InputGroup.Addon>
					<InputGroup.Input
						placeholder="Search labels"
						aria-label="Search labels"
						bind:value={query}
					/>
				</InputGroup.Root>
				<Metadata size="label" format="number">{countLine}</Metadata>
			</div>

			{#if uncounted}
				<Alert.Root>
					<TriangleAlert aria-hidden="true" />
					<Alert.Title>Issue counts are unavailable</Alert.Title>
					<Alert.Description>
						The count of issues carrying each label could not be read, so every label shows {uncountedLabel}
						instead of a number. Everything else on this page still works.
					</Alert.Description>
					<Alert.Action><Retry source={keys.labels(data.workspace.id)} /></Alert.Action>
				</Alert.Root>
			{/if}

			{#if found.length === 0}
				<Empty.Root>
					<Empty.Media variant="icon"><Chisel name="search" /></Empty.Media>
					<Empty.Header>
						<Empty.Title>Nothing matches “{query}”</Empty.Title>
						<Empty.Description>
							Search runs over label names and their descriptions.
						</Empty.Description>
					</Empty.Header>
				</Empty.Root>
			{:else}
				{#each sections as section (section.group?.id ?? "ungrouped")}
					<div class="flex flex-col gap-2">
						<div class="flex items-center gap-2">
							{#if section.group && renamingGroupId === section.group.id}
								{@const renaming = edits.saving(section.group.id)}
								<Input
									bind:value={renamedGroup}
									disabled={renaming}
									aria-label="Group name"
									class="w-44"
									autofocus
									onkeydown={(event) => onRenameKey(event, section.group!)}
								/>
								<Button
									size="icon-sm"
									loading={renaming}
									aria-label="Save group name"
									onclick={() => confirmGroupRename(section.group!)}
								>
									{#if !renaming}<Check aria-hidden="true" />{/if}
								</Button>
								<Button variant="ghost" size="sm" disabled={renaming} onclick={stopRenamingGroup}>
									Cancel
								</Button>
								<ControlFailure line={edits.failure(section.group.id)} />
							{:else}
								<Heading>{section.group ? section.group.name : "Ungrouped"}</Heading>
								{#if section.group}
									<span
										class="rounded-full border border-line-default px-1.5 text-xs font-medium text-muted-foreground"
									>
										one at a time
									</span>
								{/if}
								<span class="flex-1" aria-hidden="true"></span>
								<Metadata size="micro" format="number">
									{section.labels.length}
								</Metadata>
								{#if section.group}
									<DropdownMenu.Root>
										<DropdownMenu.Trigger>
											{#snippet child({ props })}
												<Button
													{...props}
													variant="ghost"
													size="icon-sm"
													aria-label={`Actions for ${section.group!.name}`}
												>
													<Chisel name="more" />
												</Button>
											{/snippet}
										</DropdownMenu.Trigger>
										<DropdownMenu.Content align="end">
											<DropdownMenu.Item onSelect={() => startRenamingGroup(section.group!)}>
												<Chisel name="edit" />
												Rename group
											</DropdownMenu.Item>
											<DropdownMenu.Item
												variant="destructive"
												onSelect={() => askToUngroup(section.group!)}
											>
												<Ungroup aria-hidden="true" />
												Ungroup these labels
											</DropdownMenu.Item>
										</DropdownMenu.Content>
									</DropdownMenu.Root>
								{/if}
							{/if}
						</div>

						{#if section.labels.length === 0}
							<SupportingText>Nothing in this group yet.</SupportingText>
						{:else}
							<RowGroup as="ul">
								{#each section.labels as label (label.id)}
									<li class="grid min-w-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-1 pr-3">
										<DirectoryRow
											title={label.name}
											description={label.description}
											onclick={() => openEdit(label)}
										>
											{#snippet mark()}<LabelDot color={label.color} class="size-3" />{/snippet}
											{#snippet trailing()}
												{#if label.teamId}<TeamKey key={teamKeyOf(label.teamId)} />{/if}
												<Metadata size="label" format="number" class="truncate">{usageLabel(usage, label)}</Metadata>
											{/snippet}
										</DirectoryRow>
										<DropdownMenu.Root>
											<DropdownMenu.Trigger>
												{#snippet child({ props })}
													<Button
														{...props}
														variant="ghost"
														size="icon-sm"
														aria-label={`Actions for ${label.name}`}
													>
														<Chisel name="more" />
													</Button>
												{/snippet}
											</DropdownMenu.Trigger>
											<DropdownMenu.Content
												align="end"
												onCloseAutoFocus={(event) => {
													if (editorOpen) event.preventDefault();
												}}
											>
												<DropdownMenu.Item onSelect={() => openEdit(label)}>
													<Chisel name="edit" />
													Edit label
												</DropdownMenu.Item>
												<DropdownMenu.Item>
													{#snippet child({ props })}
														<a {...props} href={workspacePath(slug, `/issues?label=${label.id}`)}>
															<Chisel name="list" />
															See tagged issues
														</a>
													{/snippet}
												</DropdownMenu.Item>
												{#if mergeTargets(label, labels).length > 0}
													<DropdownMenu.Item onSelect={() => openMerge(label)}>
														<Merge aria-hidden="true" />
														Merge into another label
													</DropdownMenu.Item>
												{/if}
												<DropdownMenu.Separator />
												<DropdownMenu.Item
													variant="destructive"
													onSelect={() => openRemoval(label)}
												>
													<Chisel name="delete" />
													Delete label
												</DropdownMenu.Item>
											</DropdownMenu.Content>
										</DropdownMenu.Root>
									</li>
								{/each}
							</RowGroup>
						{/if}
					</div>
				{/each}

				<SupportingText>
					A group makes its labels mutually exclusive, so picking one clears the other. Everything
					else stacks freely. Labels appear on every issue in
					<Button
						href={workspacePath(slug, "/issues")}
						variant="link"
						size="inline"
					>
						the issue board
					</Button>.
				</SupportingText>
			{/if}
		</div>
	{/if}
</SettingsPage>

<MergeLabelDialog
	bind:open={mergeOpen}
	source={mergeSource}
	{labels}
	{usage}
	onconfirm={confirmMerge}
/>

<DeleteLabelDialog
	bind:open={removalOpen}
	label={removalTarget}
	{labels}
	usage={removalUsage}
	onconfirm={confirmRemoval}
	onretry={retryUsage}
	onmergeinstead={mergeInstead}
/>

<ConfirmDialog
	bind:open={ungroupOpen}
	title="Ungroup {ungrouping?.name}?"
	description="The group goes away and its labels stop being exclusive, so an issue can carry several of them. The labels themselves stay."
	action="Ungroup labels"
	onconfirm={ungroup}
/>
