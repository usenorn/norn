<script lang="ts">
	import SectionDisclosure from "#lib/components/norn/section-disclosure.svelte";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import ControlFailure from "#lib/components/norn/control-failure.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { onDestroy, tick, untrack } from "svelte";
	import ChevronDown from "@lucide/svelte/icons/chevron-down";
	import FileText from "@lucide/svelte/icons/file-text";
	import ChevronRight from "@lucide/svelte/icons/chevron-right";
	import X from "@lucide/svelte/icons/x";
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import { api } from "#lib/api/index.js";
	import { attempt, type Outcome } from "#lib/api/attempt.js";
	import { showFailure, showPending, showToast } from "#lib/toast/toasts.js";
	import UnassignedAvatar from "#lib/components/norn/unassigned-avatar.svelte";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import * as Dialog from "#lib/components/ui/dialog/index.js";
	import * as Form from "#lib/components/ui/form/index.js";
	import { Button } from "#lib/components/ui/button/index.js";
	import { Input } from "#lib/components/ui/input/index.js";
	import { Switch } from "#lib/components/ui/switch/index.js";
	import { isApplePlatform } from "#lib/shortcuts/shortcuts.js";
	import Kbd from "#lib/components/norn/kbd.svelte";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import TeamKey from "#lib/components/norn/team-key.svelte";
	import LabelPicker from "#lib/labels/label-picker.svelte";
	import { onCalendarDate } from "#lib/time.js";
	import { attachmentNode, formatBytes, type Attachment } from "#lib/attachments/attachments.js";
	import AttachmentPicker from "#lib/attachments/attachment-picker.svelte";
	import UploadList from "#lib/attachments/upload-list.svelte";
	import type { UploadTask } from "#lib/attachments/upload.js";
	import { assignable, type AccountKind } from "#lib/workspace/members.js";
	import type { Label } from "#lib/labels/labels.js";
	import {
		attachFailureMessage,
		attachPending,
		describeFailureMessage,
		describedAll,
		describedWith,
		pendingFrom,
		type PendingFile,
	} from "./new-issue-attachments";
	import type { ProjectSummary } from "#lib/projects/projects.js";
	import type { WorkflowState } from "#lib/team/states.js";
	import type { Team } from "#lib/team/teams.js";
	import PriorityPicker from "./priority-picker.svelte";
	import PropertyPicker, { type PickerOption } from "./property-picker.svelte";
	import { duePresets } from "./facets";
	import {
		newIssueSchema,
		type NewIssueInput,
		type NewIssuePrefill,
		type NewIssueRefusal,
	} from "./new-issue-schema";
	import { useNewIssue } from "./new-issue.svelte";
	import { outlivesPage } from "#lib/editor/keepalive.js";
	import { draftFiles, DraftShelf, Writing } from "./draft-shelf.svelte";
	import { TemplateShelf } from "./template-shelf.svelte";
	import { templatesOf, type IssueTemplate } from "./templates";
	import {
		draftLabel,
		worthKeeping,
		type DraftFields,
		type IssueDraft,
	} from "./drafts";
	import { draftIssue, type CreationOutcome } from "./creating";
	import Editor from "#lib/editor/editor.svelte";
	import {
		asDocument,
		documentEmpty,
		documentText,
		emptyDocument,
		type Document,
		type DocumentNode,
	} from "#lib/editor/document.js";
	import { issueFailureMessage, readIssueFailure } from "./issues";
	import type { DescribedIssue, Issue } from "./issues";

	let {
		open = $bindable(false),
		workspaceId,
		workspace,
		teams,
		states,
		members,
		labels,
		projects,
		today,
		now,
		prefill,
		canCreateLabel = false,
		parentId,
		formId = "new-issue",
		onraising,
		onsettled,
	}: {
		open?: boolean;
		workspaceId: string;
		workspace: string;
		teams: Team[];
		states: Record<string, WorkflowState[]>;
		members: { accountId: string; displayName?: string; kind?: AccountKind }[];
		labels: Label[];
		projects: Pick<ProjectSummary, "id" | "name" | "slug">[];
		today: string;
		now: string;
		prefill?: NewIssuePrefill;
		canCreateLabel?: boolean;
		parentId?: string;
		formId?: string;
		onraising?: (key: string, draft: Issue) => boolean;
		onsettled?: (outcome: CreationOutcome) => void | Promise<void>;
	} = $props();

	let failure = $state<string | null>(null);
	let wasOpen = $state(false);
	let titleField = $state<HTMLInputElement | null>(null);
	let fields = $state<HTMLFormElement | null>(null);
	let attaching = $state.raw<PendingFile[]>([]);
	let uploads = $state.raw<UploadTask[]>([]);
	let dragging = $state(false);
	let retryKey = $state("");
	let describing = $state.raw<Document>(emptyDocument);
	let writing = $state.raw(new Writing());
	let unsaved = $state(false);
	let lastKept = "";
	let templateId = $state("");
	let replacing = $state.raw<IssueTemplate | null>(null);
	let resumable = $state(false);
	let opening = $state(0);
	let filed = $state(false);
	let draftParent = $state("");
	let thrown = $state.raw<{ draft: IssueDraft; files: PendingFile[] } | null>(null);
	let thrownFailure = $state<string | null>(null);
	let restoring = $state(false);
	let filing = $state.raw<Submission[]>([]);
	let keeping = 0;
	let gone = false;

	const shelf = new DraftShelf(() => workspaceId);
	const templateShelf = new TemplateShelf(() => workspaceId);
	const reopening = useNewIssue();
	const unconfirmed = $derived(retryKey !== "");
	const unknownCreate =
		"We could not tell whether the issue was created. Try again — it will not be created twice.";
	const retryPauses = [800, 2500];
	const typingPauseMs = 1000;
	let aborts = new Map<string, () => void>();

	type Submission = {
		key: string;
		opening: number;
		writing: Writing;
		workspaceId: string;
		parentId: string | undefined;
		consumer: ((outcome: CreationOutcome) => void | Promise<void>) | undefined;
		files: PendingFile[];
		description: Document;
		issue: DescribedIssue | null;
		attached: Attachment[];
		settled: boolean;
		running: boolean;
		unresolved: boolean;
	};

	let live = $state.raw<Submission | null>(null);
	let holding = $state<{ issue: DescribedIssue | null; running: boolean }>({ issue: null, running: false });

	const raised = $derived(holding.issue);

	function settle(own: Submission) {
		if (own.settled || !own.issue) return;

		own.settled = true;
		announce(own, { key: own.key, kind: "created", issue: own.issue });
	}

	function announce(own: Submission, outcome: CreationOutcome) {
		try {
			const handled = own.consumer?.(outcome);

			if (handled) void handled.catch((reason: unknown) => reportConsumer(own, reason));
		} catch (reason) {
			reportConsumer(own, reason);
		}
	}

	function reportConsumer(own: Submission, _reason: unknown) {
		const reference = own.issue?.reference;

		showToast(
			reference
				? `${reference} was created, but what should have happened next did not.`
				: "The issue was created, but what should have happened next did not."
		);
	}

	function abandon() {
		const own = live;

		live = null;
		holding = { issue: null, running: false };

		if (!own) return;

		if (!own.unresolved) {
			settle(own);

			return;
		}

		void currentIssue(own).then((current) => {
			if (current) {
				own.issue = current;
				own.unresolved = false;
				settle(own);

				return;
			}

			showToast(
				own.issue
					? `${own.issue.reference} was created and its files are attached, but we could not ` +
							"confirm the rest. Open it to check."
					: "The issue was created, but we could not confirm the rest."
			);
		});
	}
	let coined = $state.raw<Label[]>([]);
	let resuming = $state(false);
	let describer = $state.raw<{
		settle: (taskId: string, content: DocumentNode) => boolean;
		abandon: (taskId: string) => void;
	} | null>(null);
	const placed = new Set<string>();

	function takeFiles(files: File[]): string[] {
		if (files.length === 0 || busy) return [];

		const waiting = pendingFrom(files, () => crypto.randomUUID());

		setPending([...attaching, ...waiting]);

		return waiting.map((held) => held.key);
	}

	function setPending(next: PendingFile[]) {
		attaching = next;

		if (live && !holding.running) live.files = next;
	}

	function carriesFiles(event: DragEvent): boolean {
		return Array.from(event.dataTransfer?.types ?? []).includes("Files");
	}

	function dragEnter(event: DragEvent) {
		if (!carriesFiles(event)) return;

		event.preventDefault();
		dragging = !busy;
	}

	function dragLeave(event: DragEvent) {
		if (event.currentTarget === event.target) dragging = false;
	}

	function dropFiles(event: DragEvent) {
		if (!carriesFiles(event)) return;

		dragging = false;

		if (event.defaultPrevented) return;

		event.preventDefault();

		takeFiles(Array.from(event.dataTransfer?.files ?? []));
	}

	function dropPending(key: string) {
		describer?.abandon(key);
		setPending(attaching.filter((file) => file.key !== key));
	}

	const form = superForm(defaults(zod4(newIssueSchema)), {
		id: untrack(() => formId),
		SPA: true,
		validators: zod4Client(newIssueSchema),
		resetForm: false,
		invalidateAll: false,
		onUpdate: async ({ form: pending, cancel }) => {
			if (!pending.valid) return;

			const own: Submission = live ?? {
				key: retryKey || crypto.randomUUID(),
				opening,
				writing,
				workspaceId,
				parentId: parentId ?? (draftParent || undefined),
				consumer: onsettled,
				files: attaching,
				description: describing,
				issue: null,
				attached: [],
				settled: false,
				running: false,
				unresolved: false,
			};

			const mine = () => live === own;
			const showing = () => !gone && own.opening === opening;

			own.running = true;
			live = own;
			holding = { issue: own.issue, running: true };
			failure = null;
			filed = false;

			if (!own.issue) {
				const state = openState ?? available.find((candidate) => candidate.isDefault);
				const draft =
					team && state
						? draftIssue(own.key, pending.data, {
								workspaceId,
								team,
								state,
								labels: known,
								assigneeName: assignee,
								projects,
								now,
							})
						: undefined;
				const detached =
					Boolean(draft) && !unconfirmed && own.files.length === 0 && !pending.data.createMore;

				const shown = draft && !unconfirmed ? onraising?.(own.key, draft) : false;
				const settlePending =
					detached && !shown ? showPending(`Creating “${pending.data.title}”`) : undefined;
				const chosenTemplateId = templateId;

				if (detached) {
					live = null;
					holding = { issue: null, running: false };
					filed = true;
					open = false;
					cancel();
					void fileApart(own, { ...pending.data }, chosenTemplateId).finally(settlePending);

					return;
				}

				const outcome = await create(own, pending.data, chosenTemplateId);

				own.running = false;

				if (outcome.kind !== "done") {
					const refusal = refusalOf(own, outcome);

					if (!showing()) {
						await handBack(own, inputOf(own, pending.data, chosenTemplateId, refusal));
						cancel();

						return;
					}

					own.settled = true;
					announce(own, { key: own.key, kind: "refused", failure: refusal.message });

					live = null;
					holding = { issue: null, running: false };
					retryKey = refusal.retryKey ?? "";
					failure = refusal.message;

					for (const field of refusal.fields) {
						const line = refusedFieldLines[field];

						if (line) setError(pending, field as "title" | "dueOn", line);
					}

					return;
				}

				const created = outcome.value;

				if (mine()) retryKey = "";

				own.issue = created;
				own.running = true;

				if (mine()) holding = { issue: created, running: true };
			}

			if (own.files.length > 0) {
				const outcome = await attachPending(
					own.workspaceId,
					own.issue.id,
					own.files,
					(tasks) => {
						if (!mine()) return;

						uploads = tasks;

						for (const task of tasks) {
							if (placed.has(task.id)) continue;

							if (task.state === "done" && task.attachment) {
								placed.add(task.id);
								describer?.settle(task.id, attachmentNode(task.attachment));

								continue;
							}

							if (task.state === "failed" || task.state === "cancelled") {
								placed.add(task.id);
								describer?.abandon(task.id);
							}
						}
					},
					(key, abort) => aborts.set(key, abort)
				);

				aborts.clear();
				own.attached = [...own.attached, ...outcome.attached];
				own.files = [...outcome.failed, ...outcome.cancelled];

				if (mine()) {
					attaching = own.files;
					uploads = [];
					own.description = describing;
				}
			}

			if (own.attached.length > 0 && own.files.length === 0) {
				const saved = await describeIssue(own);

				if (!saved) {
					const unresolved = describeUncertain;

					own.running = false;
					own.unresolved = unresolved;

					if (!unresolved) settle(own);

					if (!mine()) {
						cancel();

						return;
					}

					holding = { issue: own.issue, running: false };
					failure = unresolved
						? describeFailureMessage("uncertain")
						: describeFailureMessage(describeConflict ? "conflict" : "unavailable");

					return;
				}

				own.issue = saved;
				own.attached = [];
				own.unresolved = false;
			}

			own.running = false;

			if (mine()) holding = { issue: own.issue, running: false };

			if (own.files.length > 0) {
				if (!mine() || gone) {
					settle(own);
					showFailure(`${own.issue.reference} is missing files.`, {
						detail: attachFailureMessage(own.files),
						href: `/${workspace}/issues/${own.issue.reference}`,
					});
					cancel();

					return;
				}

				failure = attachFailureMessage(own.files);

				return;
			}

			if (showing()) {
				filed = !pending.data.createMore;
				if (writing === own.writing) writing = new Writing();
			}

			void retire(own.writing);

			settle(own);

			if (!mine()) {
				cancel();

				return;
			}

			live = null;
			holding = { issue: null, running: false };

			if (!pending.data.createMore) {
				open = false;

				return;
			}

			attaching = [];
			uploads = [];
			pending.data.title = "";
			describing = emptyDocument;

			resuming = true;
		},
	});

	const refusedFieldLines: Record<string, string> = {
		title: "Give the issue a title.",
		dueOn: "Use a date like 2026-09-01.",
	};

	function refusalOf(
		own: Submission,
		outcome: Exclude<Outcome<DescribedIssue>, { kind: "done" }>
	): NewIssueRefusal {
		const read = outcome.kind === "refused" ? readIssueFailure(outcome.problem) : undefined;

		return {
			message: read ? issueFailureMessage(read) : unknownCreate,
			fields: read?.kind === "invalid" ? read.fields : [],
			...(read ? {} : { retryKey: own.key }),
		};
	}

	function inputOf(
		own: Submission,
		data: NewIssueInput,
		usedTemplateId: string,
		refusal: NewIssueRefusal
	): NewIssuePrefill {
		return {
			...data,
			description: own.description,
			templateId: usedTemplateId,
			draftId: own.writing.id,
			parentIssueId: own.parentId,
			files: own.files,
			refusal,
		};
	}

	async function fileApart(own: Submission, data: NewIssueInput, usedTemplateId: string) {
		filing = [...filing, own];

		try {
			const outcome = await create(own, data, usedTemplateId);

			own.running = false;

			if (outcome.kind !== "done") {
				const refusal = refusalOf(own, outcome);
				const input = inputOf(own, data, usedTemplateId, refusal);

				if (gone || own.opening !== opening) {
					await handBack(own, input);
				} else {
					own.settled = true;
					announce(own, { key: own.key, kind: "refused", failure: refusal.message, input });
				}

				return;
			}

			own.issue = outcome.value;

			const retired = retire(own.writing);

			settle(own);
			await retired;
		} finally {
			filing = filing.filter((other) => other !== own);
		}
	}

	async function handBack(own: Submission, input: NewIssuePrefill) {
		const failure = input.refusal?.message ?? unknownCreate;
		const kept = await shelf.keep(own.writing, draftFrom(input), {
			files: own.files,
			workspaceId: own.workspaceId,
		});

		own.settled = true;
		announce(own, { key: own.key, kind: "refused", failure, kept });

		if (!kept) offerBack(failure, { ...input, draftId: own.writing.id });
	}

	function offerBack(message: string, input: NewIssuePrefill) {
		showToast(message, {
			tone: "failure",
			detail: "It could not be kept in your drafts.",
			duration: Number.POSITIVE_INFINITY,
			action: "Reopen it",
			onaction: async () => {
				if (reopening.open) {
					reopening.open = false;
					await tick();
				}

				reopening.raise(input);
			},
		});
	}

	async function create(
		own: Submission,
		input: NewIssueInput,
		usedTemplateId: string
	): Promise<Outcome<DescribedIssue>> {
		const run = () =>
			api.POST("/workspaces/{workspaceId}/issues", {
				params: { path: { workspaceId: own.workspaceId } },
				body: {
					teamId: input.teamId,
					title: input.title,
					idempotencyKey: own.key,
					templateId: usedTemplateId || undefined,
					description: documentText(own.description) || undefined,
					descriptionDoc: documentEmpty(own.description) ? undefined : own.description,
					priority: input.priority,
					stateId: input.stateId || undefined,
					assigneeId: input.assigneeId || undefined,
					projectId: input.projectId || undefined,
					cycleId: input.cycleId || undefined,
					parentId: own.parentId,
					labelIds: input.labelIds.length > 0 ? input.labelIds : undefined,
					dueOn: input.dueOn || undefined,
				},
			});

		let outcome = await attempt<DescribedIssue>({ run });

		for (const pause of retryPauses) {
			if (outcome.kind !== "unknown") break;

			await new Promise((settled) => setTimeout(settled, pause));
			outcome = await attempt<DescribedIssue>({ run });
		}

		return outcome;
	}

	let describeConflict = false;
	let describeUncertain = false;

	async function describeIssue(own: Submission): Promise<DescribedIssue | null> {
		if (!own.issue) return null;

		describeConflict = false;
		describeUncertain = false;

		const saved = await saveDescription(
			own,
			own.issue.version,
			describedWith(own.description, own.attached)
		);

		if (saved) return saved;

		if (!describeConflict && !describeUncertain) return null;

		const current = await currentIssue(own);

		if (!current) return null;

		const held = asDocument(current.descriptionDoc);

		if (describedAll(held, own.attached)) {
			describeConflict = false;
			describeUncertain = false;

			return current;
		}

		if (describeUncertain) {
			own.issue = current;
			describeUncertain = false;
			describeConflict = false;
		}

		return saveDescription(own, current.version, describedWith(held, own.attached));
	}

	async function saveDescription(
		own: Submission,
		expectedVersion: number,
		description: Document
	): Promise<DescribedIssue | null> {
		if (!own.issue) return null;

		try {
			const described = await api.PATCH("/workspaces/{workspaceId}/issues/{issueId}", {
				params: { path: { workspaceId: own.workspaceId, issueId: own.issue.id } },
				body: { expectedVersion, descriptionDoc: description },
			});

			if (described.data && "id" in described.data) return described.data;

			describeConflict = readIssueFailure(described.error).kind === "stale";

			return null;
		} catch {
			describeUncertain = true;

			return null;
		}
	}

	async function currentIssue(own: Submission): Promise<DescribedIssue | null> {
		if (!own.issue) return null;

		try {
			const read = await api.GET("/workspaces/{workspaceId}/issues/{issueId}", {
				params: { path: { workspaceId: own.workspaceId, issueId: own.issue.id } },
			});

			return read.data ?? null;
		} catch {
			return null;
		}
	}

	const { form: formData, enhance, submitting } = form;

	const busy = $derived(holding.running || $submitting);
	const locked = $derived(busy || Boolean(raised) || unconfirmed);

	$effect(() => {
		if (open || busy) return;

		abandon();
	});

	const team = $derived(teams.find((candidate) => candidate.id === $formData.teamId) ?? teams[0]);

	const available = $derived(team ? (states[team.id] ?? []) : []);

	const openState = $derived(available.find((state) => state.id === $formData.stateId));

	const people = $derived(members.filter((member) => assignable(member.kind)));

	const assignee = $derived(
		people.find((member) => member.accountId === $formData.assigneeId)?.displayName ?? ""
	);

	const project = $derived(projects.find((candidate) => candidate.id === $formData.projectId));

	const known = $derived([...labels, ...coined]);

	const chosenLabels = $derived(known.filter((label) => $formData.labelIds.includes(label.id)));


	$effect(() => {
		const justClosed = !open && wasOpen;

		if (!justClosed || filed) return;

		untrack(() => void setAside(standing));
	});

	function draftFrom(input: NewIssuePrefill): Omit<DraftFields, "draftId"> {
		return {
			teamId: input.teamId,
			title: input.title ?? "",
			description: input.description ?? emptyDocument,
			stateId: input.stateId,
			projectId: input.projectId,
			cycleId: input.cycleId,
			assigneeId: input.assigneeId,
			parentIssueId: input.parentIssueId,
			labelIds: input.labelIds,
			priority: input.priority,
			dueOn: input.dueOn,
		};
	}

	const entered = $derived<NewIssuePrefill>({
		...$formData,
		description: describing,
		templateId,
		parentIssueId: parentId ?? (draftParent || undefined),
		files: attaching,
	});
	const written = $derived(draftFrom(entered));

	type Standing = {
		open: boolean;
		raised: boolean;
		writing: Writing;
		input: NewIssuePrefill;
		fields: Omit<DraftFields, "draftId">;
		files: PendingFile[];
		workspaceId: string;
	};

	let standing: Standing = untrack(() => stand());

	function stand(): Standing {
		return {
			open,
			raised: holding.running || holding.issue !== null,
			writing,
			input: entered,
			fields: written,
			files: attaching,
			workspaceId,
		};
	}

	$effect.pre(() => {
		const latest = stand();

		if (latest.open) standing = latest;
		else standing = { ...standing, open: false };
	});

	function unkept(own: Standing): boolean {
		return (
			(worthKeeping(own.fields) || own.files.length > 0) && JSON.stringify(own.fields) !== lastKept
		);
	}

	function keepWhileHiding() {
		if (!standing.open || standing.raised || !unkept(standing)) return;

		void keepWritten(standing.writing, standing.fields, standing.files, true);
	}

	function warnOfLoss(event: BeforeUnloadEvent) {
		const lost =
			filing.length > 0 ||
			(standing.open &&
				(standing.raised ||
					standing.files.length > 0 ||
					(unkept(standing) && (keeping > 0 || unsaved || !outlivesPage(standing.fields)))));

		if (lost) event.preventDefault();

		keepWhileHiding();
	}

	onDestroy(() => {
		gone = true;

		if (standing.open && !standing.raised && !filed) void setAside(standing);
	});

	async function keepWritten(
		own: Writing,
		fields: Omit<DraftFields, "draftId">,
		files: PendingFile[],
		hiding = false
	) {
		keeping += 1;

		const kept = await shelf.keep(own, fields, { files, hiding }).finally(() => (keeping -= 1));

		if (own !== writing) return;

		unsaved = !kept;
		if (kept) lastKept = JSON.stringify(fields);
	}

	async function setAside({ writing: own, input, fields, files, ...held }: Standing) {
		if (held.raised || (!worthKeeping(fields) && files.length === 0)) {
			void retire(own);

			return;
		}

		const alreadyKept =
			files.length === 0 && own.id !== "" && JSON.stringify(fields) === lastKept;

		if (alreadyKept || (await shelf.keep(own, fields, { files, workspaceId: held.workspaceId }))) {
			showToast("Kept in your drafts", {
				detail:
					files.length > 0 ? "Attached files stay only until you close or reload this tab." : undefined,
			});

			return;
		}

		offerBack("We could not keep your unfinished issue.", { ...input, draftId: own.id });
	}

	$effect(() => {
		const fields = written;
		const serialized = JSON.stringify(fields);

		if (!open || locked || serialized === lastKept) return;
		if (!worthKeeping(fields)) return;

		const own = writing;
		const pause = setTimeout(
			() => void keepWritten(own, fields, untrack(() => attaching)),
			typingPauseMs
		);

		return () => clearTimeout(pause);
	});

	$effect(() => {
		const chosen = $formData.teamId;

		if (!open || chosen === "") return;

		untrack(() => void templateShelf.read(chosen));
	});

	const templateList = $derived(templateShelf.of($formData.teamId));
	const templates = $derived(templatesOf(templateList));
	const templateOptions = $derived<PickerOption[]>(
		templates.map((template) => ({
			value: template.id,
			label: template.name,
			checked: template.id === templateId,
		}))
	);
	const chosenTemplate = $derived(templates.find((template) => template.id === templateId));

	function chooseTemplate(id: string) {
		const template = templates.find((held) => held.id === id);

		if (!template) return;

		if ($formData.title.trim() !== "" || !documentEmpty(describing)) {
			replacing = template;

			return;
		}

		apply(template);
	}

	function apply(template: IssueTemplate) {
		templateId = template.id;
		replacing = null;

		if (template.title) $formData.title = template.title;

		describing = asDocument(template.bodyDoc ?? emptyDocument);

		formData.update(
			(current) => ({
				...current,
				stateId: template.stateId ?? current.stateId,
				projectId: template.projectId ?? current.projectId,
				assigneeId: template.assigneeId ?? current.assigneeId,
				labelIds: template.labelIds?.length ? template.labelIds : current.labelIds,
				priority: template.priority ?? current.priority,
			}),
			{ taint: false }
		);
	}

	async function retire(own: Writing) {
		if (await shelf.retire(own)) return;

		showFailure("We could not remove a draft you no longer need.");
	}

	const untouched = $derived(
		$formData.title.trim() === "" && documentEmpty(describing) && attaching.length === 0
	);
	const drafts = $derived(
		shelf.drafts.filter(
			(draft) =>
				draft.id !== writing.id && !filing.some((creation) => creation.writing.id === draft.id)
		)
	);

	async function offerDrafts() {
		const current = opening;

		resumable = shelf.state === "ready";
		await shelf.read();

		if (current === opening && untouched && shelf.state === "ready") resumable = true;
	}

	function resume(draft: IssueDraft) {
		writing = new Writing(draft.id);
		describing = asDocument(draft.descriptionDoc ?? emptyDocument);
		draftParent = draft.parentIssueId ?? "";
		attaching = draftFiles(draft.id);
		resumable = false;

		formData.update(
			(current) => ({
				...current,
				title: draft.title,
				teamId: draft.teamId ?? current.teamId,
				stateId: draft.stateId ?? "",
				projectId: draft.projectId ?? "",
				cycleId: draft.cycleId ?? "",
				assigneeId: draft.assigneeId ?? "",
				labelIds: draft.labelIds ?? [],
				priority: draft.priority,
				dueOn: draft.dueOn ?? "",
			}),
			{ taint: false }
		);
	}

	async function forget(draft: IssueDraft) {
		const label = draftLabel(draft);
		const files = draftFiles(draft.id);

		if (!(await shelf.drop(draft.id))) {
			showFailure(`We could not throw away “${label}”.`, {
				detail: "It is still in your drafts.",
			});

			return;
		}

		thrownFailure = null;
		thrown = { draft, files };
	}

	async function bringBack() {
		const held = thrown;

		if (!held || restoring) return;

		restoring = true;
		thrownFailure = null;

		const back = await shelf.restore(held.draft, held.files);

		restoring = false;

		if (thrown !== held) return;

		if (back) thrown = null;
		else thrownFailure = "It could not be brought back. Try again in a moment.";
	}

	$effect(() => {
		const justOpened = open && !wasOpen;

		wasOpen = open;

		if (!justOpened) return;

		describing = asDocument(prefill?.description ?? emptyDocument);
		writing = new Writing(prefill?.draftId);
		unsaved = false;
		lastKept = "";
		opening += 1;
		filed = false;
		draftParent = prefill?.parentIssueId ?? "";
		thrown = null;
		thrownFailure = null;
		templateId = prefill?.templateId ?? "";
		replacing = null;
		abandon();
		failure = prefill?.refusal?.message ?? null;
		retryKey = prefill?.refusal?.retryKey ?? "";
		attaching = prefill?.files ?? [];
		uploads = [];
		dragging = false;
		aborts.clear();
		coined = [];

		form.reset({
			keepMessage: false,
			data: {
				title: prefill?.title ?? "",
				labelIds: prefill?.labelIds ?? [],
				dueOn: prefill?.dueOn ?? "",
				createMore: false,
				teamId: prefill?.teamId || teams[0]?.id || "",
				stateId: prefill?.stateId ?? "",
				priority: prefill?.priority ?? "none",
				assigneeId: prefill?.assigneeId ?? "",
				projectId: prefill?.projectId ?? "",
				cycleId: prefill?.cycleId ?? "",
			},
		});

		for (const field of prefill?.refusal?.fields ?? []) {
			const line = refusedFieldLines[field];

			if (line) form.errors.update((held) => ({ ...held, [field]: [line] }));
		}

		untrack(() => void offerDrafts());
	});

	$effect(() => {
		if (!resuming || $submitting || !titleField) return;

		titleField.focus();
		resuming = false;
	});

	function chooseTeam(teamId: string) {
		$formData.teamId = teamId;
		$formData.stateId = "";
		$formData.labelIds = [];
		$formData.cycleId = "";
		templateId = "";
		replacing = null;
	}

	function submitOnMeta(event: KeyboardEvent & { currentTarget: HTMLElement }) {
		if (busy) return;

		if (!(event.metaKey || event.ctrlKey) || event.key !== "Enter") return;

		event.preventDefault();
		event.currentTarget.closest("form")?.requestSubmit();
	}

	function submitForm() {
		if (busy) return;

		fields?.requestSubmit();
	}

	const teamOptions = $derived<PickerOption[]>(
		teams.map((candidate) => ({
			value: candidate.id,
			label: candidate.name,
			checked: candidate.id === team?.id,
		}))
	);

	const stateOptions = $derived<PickerOption[]>(
		available.map((state) => ({
			value: state.id,
			label: state.name,
			checked: state.id === $formData.stateId,
		}))
	);

	const assigneeOptions = $derived<PickerOption[]>([
		...people.map((member) => ({
			value: member.accountId,
			label: member.displayName ?? "Someone",
			checked: member.accountId === $formData.assigneeId,
		})),
		{ value: "", label: "Unassigned", checked: $formData.assigneeId === "" },
	]);

	const projectOptions = $derived<PickerOption[]>([
		...projects.map((candidate) => ({
			value: candidate.id,
			label: candidate.name,
			checked: candidate.id === $formData.projectId,
		})),
		{ value: "", label: "No project", checked: $formData.projectId === "" },
	]);

	const dueOptions = $derived<PickerOption[]>(
		duePresets(today).map((preset) => ({
			value: preset.value,
			label: preset.label,
			hint: preset.hint,
			checked: preset.value === $formData.dueOn,
		}))
	);
</script>

<svelte:window onbeforeunload={warnOfLoss} />
<svelte:document
	onvisibilitychange={() => document.visibilityState === "hidden" && keepWhileHiding()}
/>

<Dialog.Root bind:open={() => open, (next) => (open = next || !busy ? next : open)}>
	<Dialog.Content
		variant="composer"
		showCloseButton={false}
		onOpenAutoFocus={(event) => {
			event.preventDefault();
			titleField?.focus();
		}}
	>
		<Dialog.Description class="sr-only">
			Raise an issue in a team you can see, and set its properties before it is created.
		</Dialog.Description>

		<form
			bind:this={fields}
			method="POST"
			use:enhance
			class="relative flex min-h-0 w-full min-w-0 flex-col"
			ondragenter={dragEnter}
			ondragover={dragEnter}
			ondragleave={dragLeave}
			ondrop={dropFiles}
		>
			{#if dragging}
				<div
					class="pointer-events-none absolute inset-2 z-10 flex items-center justify-center rounded-lg border-2 border-dashed border-primary bg-paper-0/85 text-md text-ink-900"
				>
					Drop files to attach them
				</div>
			{/if}
			<div
				class="flex h-12 flex-none items-center gap-2 border-b border-line-default bg-paper-3 pr-3 pl-4"
			>
				<PropertyPicker
					options={teamOptions}
					placeholder="Move to team…"
					onpick={chooseTeam}
					class="w-51.5"
				>
					{#snippet trigger(props)}
						<Button
							{...props}
							variant="ghost"
							size="sm"
							class="min-w-0 shrink"
							disabled={locked}
						>
							{#if team}
								<TeamKey key={team.key} />
								<span class="truncate">{team.name}</span>
							{:else}
								Choose a team
							{/if}
							<ChevronDown class="text-muted-foreground" aria-hidden="true" />
						</Button>
					{/snippet}
				</PropertyPicker>

				<ChevronRight class="size-3.25 text-muted-foreground" aria-hidden="true" />
				<Dialog.Title compact>New issue</Dialog.Title>

				{#if templateList.kind === "unavailable"}
					<Button
						type="button"
						variant="ghost"
						size="sm"
						onclick={() => templateShelf.read($formData.teamId)}
					>
						Load templates again
					</Button>
				{:else if templateList.kind === "loading"}
					<Button type="button" variant="ghost" size="sm" loading>Template</Button>
				{:else if templates.length > 0}
					<PropertyPicker
						options={templateOptions}
						placeholder="Choose a template…"
						onpick={chooseTemplate}
						class="w-51.5"
					>
						{#snippet trigger(props)}
							<Button
								{...props}
								variant="ghost"
								size="sm"
								class="min-w-0 shrink"
								disabled={locked}
							>
								<FileText class="text-muted-foreground" aria-hidden="true" />
								<span class="truncate">{chosenTemplate?.name ?? "Template"}</span>
								<ChevronDown class="text-muted-foreground" aria-hidden="true" />
							</Button>
						{/snippet}
					</PropertyPicker>
				{/if}
				<span class="flex-1"></span>
				<Button
					type="button"
					variant="ghost"
					size="icon-sm"
					aria-label="Close"
					disabled={busy}
					onclick={() => (open = false)}
				>
					<X aria-hidden="true" />
				</Button>
			</div>

			<div class="flex min-h-0 flex-1 flex-col overflow-y-auto">
				<div class="flex min-w-0 flex-col gap-1 px-5 pt-4 pb-3">
					{#if replacing}
						<div class="flex flex-col gap-2 rounded-md border border-line-strong p-2.5">
							<p class="text-sm text-ink-900">
								Using <span class="font-medium">{replacing.name}</span> replaces what you have
								written here. Nothing is replaced until you say so.
							</p>
							<ActionGroup>
								<Button
									type="button"
									size="sm"
									disabled={busy}
									onclick={() => replacing && apply(replacing)}
								>
									Replace it
								</Button>
								<Button
									type="button"
									variant="ghost"
									size="sm"
									disabled={busy}
									onclick={() => (replacing = null)}
								>
									Keep what I wrote
								</Button>
							</ActionGroup>
						</div>
					{/if}

					{#if chosenTemplate && chosenTemplate.requiredFields.length > 0}
						<SupportingText>
							{chosenTemplate.name} needs {chosenTemplate.requiredFields.join(", ")} before this
							issue can be raised.
						</SupportingText>
					{/if}

					{#if resumable && thrown}
						<div class="flex flex-col gap-1">
							<div class="flex items-center gap-2" role="status">
								<span class="min-w-0 flex-1 truncate text-sm text-ink-600">
									Threw away “{draftLabel(thrown.draft)}”.
								</span>
								<Button
									type="button"
									variant="ghost"
									size="sm"
									loading={restoring}
									onclick={bringBack}
								>
									Undo
								</Button>
							</div>
							<ControlFailure line={thrownFailure} />
						</div>
					{/if}

					{#if resumable && drafts.length > 0}
						<div class="flex flex-col gap-1.5 rounded-md border border-line-strong p-2.5">
							<div class="flex items-center gap-2">
								<span class="min-w-0 flex-1 text-sm text-ink-900">
									{drafts.length === 1
										? "You left one issue unfinished."
										: `You left ${drafts.length} issues unfinished.`}
								</span>
								<Button
									type="button"
									variant="ghost"
									size="sm"
									onclick={() => (resumable = false)}
								>
									Start fresh
								</Button>
							</div>
							{#snippet unfinished(items: IssueDraft[])}
								<ul class="flex flex-col gap-0.5">
									{#each items as draft (draft.id)}
										<li class="flex items-center gap-2">
											<Button
												onclick={() => resume(draft)}
												variant="row"
												size="item"
												class="flex-1"
											>
												<span class="truncate">{draftLabel(draft)}</span>
											</Button>
											<Button
												type="button"
												variant="ghost"
												size="sm"
												aria-label="Throw away {draftLabel(draft)}"
												onclick={() => forget(draft)}
											>
												<X aria-hidden="true" />
											</Button>
										</li>
									{/each}
								</ul>
							{/snippet}
							{@render unfinished(drafts.slice(0, 1))}
							{#if drafts.length > 1}
								<SectionDisclosure title="Earlier drafts ({drafts.length - 1})">
									{@render unfinished(drafts.slice(1))}
								</SectionDisclosure>
							{/if}
						</div>
					{/if}

					{#if shelf.state === "unavailable" && untouched}
						<ActionGroup>
							<SupportingText>We could not load your unfinished issues.</SupportingText>
							<Button type="button" variant="ghost" size="sm" onclick={offerDrafts}>Try again</Button>
						</ActionGroup>
					{/if}

					<Form.Field {form} name="title">
						<Form.Control>
							{#snippet children({ props })}
								<Form.Label class="sr-only">Issue title</Form.Label>
								<Input
									{...props}
									bind:ref={titleField}
									bind:value={$formData.title}
									variant="title"
									placeholder="Issue title"
									disabled={locked}
									onkeydown={submitOnMeta}
								/>
							{/snippet}
						</Form.Control>
						<Form.FieldErrors />
					</Form.Field>

					<Editor
						bind:this={describer}
						bind:document={describing}
						{workspaceId}
						{workspace}
						disabled={locked}
						onfiles={takeFiles}
						onmetaenter={() => {
							submitForm();

							return true;
						}}
						placeholder="Add description… What is broken, what should happen instead."
						label="Description"
					/>

					{#if uploads.length > 0}
						<UploadList {uploads} oncancel={(id) => aborts.get(id)?.()} />
						<SupportingText size="caption">
							The issue is created. Leave this open until the files finish, or they will not reach
							it.
						</SupportingText>
					{:else if attaching.length > 0}
						<ul class="flex flex-col gap-1">
							{#each attaching as file (file.key)}
								<li
									class="flex items-center gap-2 rounded-md border border-line-subtle px-2 py-1.5 text-sm"
								>
									<Chisel name="attach"
										class="size-icon-row flex-none text-muted-foreground"
										aria-hidden="true"
									/>
									<span class="min-w-0 flex-1 truncate text-ink-900">{file.name}</span>
									<span class="flex-none text-xs tabular-nums text-muted-foreground">
										{formatBytes(file.size)}
									</span>
									<Button
										type="button"
										variant="ghost"
										size="icon-sm"
										aria-label="Remove {file.name}"
										disabled={busy}
										onclick={() => dropPending(file.key)}
									>
										<X aria-hidden="true" />
									</Button>
								</li>
							{/each}
						</ul>
						<SupportingText size="caption">
							{#if raised}
								{attaching.length === 1 ? "This file" : "These files"} did not upload. The issue is
								saved; Finish attaching tries {attaching.length === 1 ? "it" : "them"} again against
								it, and the issue's own fields can no longer be changed here.
							{:else}
								{attaching.length === 1 ? "This file is" : "These files are"} attached once the issue
								is created.
							{/if}
						</SupportingText>
					{/if}
				</div>

				<div class="mt-auto grid shrink-0 grid-cols-2 gap-1.5 px-5 pb-2 sm:flex sm:flex-wrap">
					<PropertyPicker
						options={stateOptions}
						placeholder="Set status…"
						empty={available.length === 0 ? "We could not load that team’s states" : "No matches"}
						onpick={(value) => ($formData.stateId = value)}
					>
						{#snippet trigger(props)}
							<Button
								{...props}
								variant="property"
								size="property"
								disabled={locked}
							>
								{#if openState}
									<StatusIcon category={openState.category} decorative />
									{openState.name}
								{:else}
									<StatusIcon category="not_started" decorative />
									Status
								{/if}
							</Button>
						{/snippet}
						{#snippet mark(option)}
							{@const state = available.find((candidate) => candidate.id === option.value)}
							{#if state}
								<StatusIcon category={state.category} decorative />
							{/if}
						{/snippet}
					</PropertyPicker>

					<PriorityPicker
						chosen={$formData.priority}
						place="dialog"
						disabled={locked}
						onchange={(priority) => ($formData.priority = priority)}
					/>

					<PropertyPicker
						options={assigneeOptions}
						placeholder="Assign to…"
						onpick={(value) => ($formData.assigneeId = value)}
					>
						{#snippet trigger(props)}
							<Button
								{...props}
								variant="property"
								size="property"
								disabled={locked}
							>
								{#if assignee}
									<PersonAvatar accountId={$formData.assigneeId} name={assignee} size="xs" />
									{assignee}
								{:else}
									<UnassignedAvatar />
									Unassigned
								{/if}
							</Button>
						{/snippet}
						{#snippet mark(option)}
							{#if option.value}
								<PersonAvatar accountId={option.value} name={option.label} size="xs" />
							{:else}
								<UnassignedAvatar />
							{/if}
						{/snippet}
					</PropertyPicker>

					<LabelPicker
						{workspaceId}
						labels={known}
						chosen={chosenLabels}
						teamId={team?.id ?? ""}
						place="dialog"
						canCreate={canCreateLabel}
						disabled={locked}
						onchange={(labelIds) => ($formData.labelIds = labelIds)}
						oncreated={(label) => (coined = [...coined, label])}
					/>

					<PropertyPicker
						options={projectOptions}
						placeholder="Move to project…"
						onpick={(value) => ($formData.projectId = value)}
					>
						{#snippet trigger(props)}
							<Button
								{...props}
								variant="property"
								size="property"
								disabled={locked}
							>
								{project ? project.name : "Project"}
							</Button>
						{/snippet}
					</PropertyPicker>

					<PropertyPicker
						options={dueOptions}
						placeholder="Set due date…"
						onpick={(value) => ($formData.dueOn = value)}
					>
						{#snippet trigger(props)}
							<Button
								{...props}
								variant="property"
								size="property"
								disabled={locked}
							>
								<Chisel name="due-date" class="text-muted-foreground" aria-hidden="true" />
								{$formData.dueOn ? onCalendarDate($formData.dueOn) : "Due date"}
							</Button>
						{/snippet}
						{#snippet mark()}
							<Chisel name="due-date" class="text-muted-foreground" aria-hidden="true" />
						{/snippet}
					</PropertyPicker>
				</div>

				<div class="min-h-6 shrink-0 px-5 text-sm">
					<p class="text-destructive" role="alert">{failure ?? ""}</p>
					{#if unsaved && !failure}
						<p class="text-muted-foreground" role="status">
							Your draft is not saved yet. We try again as you type.
						</p>
					{/if}
				</div>
			</div>

			<div class="flex flex-none flex-col gap-3 border-t border-line-default bg-paper-3 px-5 py-3 sm:flex-row sm:items-center sm:justify-between">
				<div class="flex items-center justify-between gap-3">
					<AttachmentPicker disabled={busy} onfiles={takeFiles} />
					<label class="flex items-center gap-2 text-md">
						<Switch bind:checked={$formData.createMore} disabled={locked} />
						Create more
					</label>
				</div>
				<div class="flex items-center justify-end gap-2">
					<Button
						type="button"
						variant="ghost"
						disabled={busy}
						onclick={() => (open = false)}
					>
						Cancel
					</Button>
					<Button
						type="submit"
						class="min-w-32 sm:min-w-42"
						loading={busy}
						disabled={!$formData.title.trim()}
					>
						{#if uploads.length > 0}
							Attaching files
						{:else if busy}
							{raised ? "Finishing" : "Creating issue"}
						{:else if unconfirmed}
							Try again
						{:else if raised}
							Finish attaching
						{:else}
							Create issue
						{/if}
						{#if !busy}
							<Kbd keys={isApplePlatform() ? "⌘ ↵" : "Ctrl ↵"} tone="inverse" class="hidden sm:inline-flex" />
						{/if}
					</Button>
				</div>
			</div>
		</form>
	</Dialog.Content>
</Dialog.Root>
