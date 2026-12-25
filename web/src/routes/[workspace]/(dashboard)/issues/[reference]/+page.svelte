<script lang="ts">
	import LoadFailure from "#lib/components/norn/load-failure.svelte";
	import PageBar from "#lib/components/norn/page-bar.svelte";
	import { Skeleton } from "#lib/components/ui/skeleton/index.js";
	import Chisel from "#lib/components/norn/chisel.svelte";
	import ActionGroup from "#lib/components/norn/action-group.svelte";
	import Metadata from "#lib/components/norn/metadata.svelte";
	import Notice from "#lib/components/norn/notice.svelte";
	import SupportingText from "#lib/components/norn/supporting-text.svelte";
	import { tick } from "svelte";
	import type { Snippet } from "svelte";
	import { afterNavigate, goto, onNavigate, preloadData } from "$app/navigation";
	import { invalidate } from "#lib/api/invalidate.js";
	import { page } from "$app/state";
	import Archive from "@lucide/svelte/icons/archive";
	import BellOff from "@lucide/svelte/icons/bell-off";
	import BellRing from "@lucide/svelte/icons/bell-ring";
	import ChevronDown from "@lucide/svelte/icons/chevron-down";
	import ChevronLeft from "@lucide/svelte/icons/chevron-left";
	import ChevronRight from "@lucide/svelte/icons/chevron-right";
	import ChevronUp from "@lucide/svelte/icons/chevron-up";
	import CircleDashed from "@lucide/svelte/icons/circle-dashed";
	import CircleDot from "@lucide/svelte/icons/circle-dot";
	import CircleX from "@lucide/svelte/icons/circle-x";
	import Copy from "@lucide/svelte/icons/copy";
	import CornerDownLeft from "@lucide/svelte/icons/corner-down-left";
	import Gauge from "@lucide/svelte/icons/gauge";
	import Hash from "@lucide/svelte/icons/hash";
	import CirclePause from "@lucide/svelte/icons/circle-pause";
	import CirclePlay from "@lucide/svelte/icons/circle-play";
	import Type from "@lucide/svelte/icons/type";
	import Info from "@lucide/svelte/icons/info";
	import Tags from "@lucide/svelte/icons/tags";
	import TriangleAlert from "@lucide/svelte/icons/triangle-alert";
	import UserRound from "@lucide/svelte/icons/user-round";
	import * as Alert from "#lib/components/ui/alert/index.js";
	import PersonAvatar from "#lib/components/norn/person-avatar.svelte";
	import UnassignedAvatar from "#lib/components/norn/unassigned-avatar.svelte";
	import * as Popover from "#lib/components/ui/popover/index.js";
	import { Calendar } from "#lib/components/ui/calendar/index.js";
	import * as DropdownMenu from "#lib/components/ui/dropdown-menu/index.js";
	import Kbd from "#lib/components/norn/kbd.svelte";
	import ResizeHandle from "#lib/components/norn/resize-handle.svelte";
	import PanelRestore from "#lib/components/norn/panel-restore.svelte";
	import { panelBounds } from "#lib/layout/panels.js";
	import { usePanels } from "#lib/layout/panels.svelte.js";
	import { cn } from "#lib/utils.js";
	import ProgressBar from "#lib/components/norn/progress-bar.svelte";
	import StatusIcon from "#lib/components/norn/status-icon.svelte";
	import Eyebrow from "#lib/components/norn/eyebrow.svelte";
	import { Input } from "#lib/components/ui/input/index.js";
	import Heading from "#lib/components/norn/heading.svelte";
	import IssueField from "#lib/issues/issue-field.svelte";
	import PropertyPicker, { type PickerOption } from "#lib/issues/property-picker.svelte";
	import IssueQueue from "#lib/issues/issue-queue.svelte";
	import Expand from "@lucide/svelte/icons/maximize-2";
	import Collapse from "@lucide/svelte/icons/minimize-2";
	import { choiceOptions, choicesOf, entriesOf, type Choices } from "#lib/issues/choices.js";
	import { agentsWithinReach, openCycles, openProjects } from "#lib/issues/choices.remote.js";
	import DelegateDialog from "#lib/agents/delegate-dialog.svelte";
	import DelegationField from "#lib/agents/delegation-field.svelte";
	import {
		delegatableAgents,
		delegationFailureMessage,
		readDelegationFailure,
		type DelegationFailure,
		type DelegationPanel,
		type IssueDelegation,
		type Member,
	} from "#lib/agents/delegation.js";
	import { totalIssues } from "#lib/issues/board.js";
	import { cyclingTeams } from "#lib/cycles/cycles.js";
	import { assignees, personDetail } from "#lib/workspace/members.js";
	import Watchers from "#lib/issues/watchers.svelte";
	import { Button } from "#lib/components/ui/button/index.js";
	import { api } from "#lib/api/index.js";
	import { useShortcuts } from "#lib/shortcuts/registry.svelte.js";
	import { showFailure, showPending, showSuccess } from "#lib/toast/toasts.js";
	import { keys } from "#lib/api/keys.js";
	import { refetchWindowMs, useRealtime } from "#lib/realtime/connection.svelte.js";
	import { calendarDate, cycleWindow, dueValue, onDate, onDateAndTime, overdue } from "#lib/time.js";
	import { finished, statesByTeam } from "#lib/team/states.js";
	import { answerRefusal } from "#lib/issues/created-toast.js";
	import Markdown from "#lib/issues/markdown.svelte";
	import {
		issueFailureMessage,
		priorityLabel,
		readIssueFailure,
		type DescribedIssue,
		type Issue as ListedIssue,
		type IssueCandidate,
		type IssueFailure,
		type IssuePriority,
		type IssueStatus,
		type IssueRelation,
		type IssueRelationKind,
	} from "#lib/issues/issues.js";
	import { issueEditSchema } from "#lib/issues/issue-schema.js";
	import { defaults, setError, superForm } from "sveltekit-superforms";
	import { zod4, zod4Client } from "sveltekit-superforms/adapters";
	import * as Form from "#lib/components/ui/form/index.js";
	import Layers from "@lucide/svelte/icons/layers";
	import Target from "@lucide/svelte/icons/target";
	import PriorityIcon from "#lib/components/norn/priority-icon.svelte";
	import PriorityPicker from "#lib/issues/priority-picker.svelte";
	import IssueChildren from "#lib/issues/issue-children.svelte";
	import Editor from "#lib/editor/deferred-editor.svelte";
	import EditConflict from "#lib/editor/edit-conflict.svelte";
	import SaveStatus from "#lib/editor/save-status.svelte";
	import CriteriaPanel from "#lib/issues/criteria-panel.svelte";
	import {
		readEvidenceRefusal,
		withEvidence,
		withoutEvidence,
		type CriterionEvidence,
	} from "#lib/issues/criteria.js";
	import type { EvidenceInput } from "#lib/issues/evidence-schema.js";
	import DescriptionHistory from "#lib/issues/description-history.svelte";
	import { Autosave, type SaveOutcome } from "#lib/editor/autosave.svelte.js";
	import {
		asDocument,
		documentEmpty,
		documentText,
		emptyDocument,
		sameDocument,
		type Document,
		type DocumentNode,
	} from "#lib/editor/document.js";
	import NewIssueDialog from "#lib/issues/deferred-new-issue-dialog.svelte";
	import type { CreationOutcome } from "#lib/issues/creating.js";
	import type { NewIssuePrefill } from "#lib/issues/new-issue-schema.js";
	import IssuePicker from "#lib/issues/issue-picker.svelte";
	import IssueRelations from "#lib/issues/issue-relations.svelte";
	import LinkedDocs from "#lib/docs/linked-docs.svelte";
	import CommentThreadView from "#lib/comments/comment-thread.svelte";
	import {
		actorLabel,
		changeLine,
		readable,
		type ActivityFeed,
		withLatest,
	} from "#lib/activity/activity.js";
	import AttachmentList from "#lib/attachments/attachment-list.svelte";
	import { waitingOnLine, type DecisionRight } from "#lib/executions/reviews.js";
	import QuestionList from "#lib/questions/question-list.svelte";
	import RunRow from "#lib/executions/run-row.svelte";
	import RepoChange from "#lib/executions/repo-change.svelte";
	import {
		changeStatLine,
		changeTotals,
		type IssueRepositoryChange,
	} from "#lib/executions/executions.js";
	import type { Execution } from "#lib/executions/executions.js";
	import type { IssueQuestion } from "#lib/questions/questions.js";
	import CodeLinkPanel from "#lib/source-control/code-link-panel.svelte";

	import {
		conflictSummary,
		deploymentLabel,
		releaseLabel,
		sourceControlFailure,
		failureMessage as codeFailureMessage,
		type CodeLink,
		type SourceControlFailure,
	} from "#lib/source-control/source-control.js";
	import AttachmentPicker from "#lib/attachments/attachment-picker.svelte";
	import UploadList from "#lib/attachments/upload-list.svelte";
	import {
		attachmentNode,
		attachmentFailureMessage,
		readAttachmentFailure,
		type AttachmentFailure,
		type AttachmentPanel,
	} from "#lib/attachments/attachments.js";
	import {
		newTask,
		settled,
		upload,
		uploadsSettleMs,
		type UploadTask,
	} from "#lib/attachments/upload.js";
	import {
		authorLabel,
		commentFailureMessage,
		findComment,
		placeComment,
		readCommentFailure,
		replaceComment,
		threadWith,
		withReaction,
		type CommentFailure,
		type CommentMention,
		type CommentReaction,
		type CommentThread,
	} from "#lib/comments/comments.js";
	import {
		labelFailureMessage,
		refusedLabelFailure,
		type Label,
		type LabelFailure,
	} from "#lib/labels/labels.js";
	import { canCreateLabels } from "#lib/labels/create-label.js";
	import LabelChips from "#lib/labels/label-chips.svelte";
	import LabelPicker from "#lib/labels/label-picker.svelte";
	import { attempt, outcomeLine, retryLine, unknownLine, type ApiResult, type Outcome } from "#lib/api/attempt.js";
	import { Overlay } from "#lib/api/overlay.svelte.js";
	import { Pending } from "#lib/api/pending.svelte.js";
	import { coalesced } from "#lib/api/coalesced.js";
	import { issueActivity } from "#lib/activity/issue-activity.remote.js";
	import ConfirmDialog from "#lib/components/norn/confirm-dialog.svelte";
	import { expectedVersion, remember } from "#lib/issues/versions.js";
	import { bulkFields } from "#lib/issues/pending.js";
	import { IssueEdits, type IssueChange } from "#lib/issues/issue-edits.svelte.js";
	import { setIssueLabels } from "#lib/labels/set-issue-labels.js";
	import { parseDate } from "@internationalized/date";
	import { workspacePath } from "#lib/workspace/navigation.js";
	import { listReturn, withReturn } from "#lib/issues/return-to-list.js";
	import { neighboursIn, orderFor } from "#lib/issues/visit-order.js";
	import { statusIndexOf } from "#lib/issues/set-status.js";
	import ShortcutBar from "#lib/shortcuts/shortcut-bar.svelte";
	import {
		activityPreviewStates,
		attachmentPreviewStates,
		commentPreviewStates,
		delegationPreviewStates,
		issueDetailPreviewStates,
	} from "./preview";
	import {
		detailOf,
		withChild,
		withChildState,
		withRelation,
		withoutRelation,
		type IssueAround,
		type IssueDetail,
		type IssueSurroundings,
	} from "#lib/issues/detail.js";
	import type { Issue, IssueComment } from "#lib/realtime/connection.svelte.js";
	import type { PageProps } from "./$types";
	import { copyText } from "#lib/clipboard.js";
	import { registerCommandTargets } from "#lib/command/scope.svelte.js";

	let { data }: PageProps = $props();

	const panels = usePanels();
	const properties = panelBounds("properties");

	const preview = $derived(
		import.meta.env.DEV
			? issueDetailPreviewStates[page.url.searchParams.get("state") ?? ""]
			: undefined
	);
	const attachmentPreview = $derived(
		import.meta.env.DEV
			? attachmentPreviewStates[page.url.searchParams.get("attachments") ?? ""]
			: undefined
	);
	const delegationPreview = $derived(
		import.meta.env.DEV
			? delegationPreviewStates[page.url.searchParams.get("delegation") ?? ""]
			: undefined
	);
	const activityPreview = $derived(
		import.meta.env.DEV
			? activityPreviewStates[page.url.searchParams.get("activity") ?? ""]
			: undefined
	);
	const commentPreview = $derived(
		import.meta.env.DEV
			? commentPreviewStates[page.url.searchParams.get("comments") ?? ""]
			: undefined
	);

	let applied = $state<Label[] | null>(null);
	let createdLabels = $state.raw<Label[]>([]);
	let labelTurn = 0;
	let labelFailure = $state<LabelFailure | null>(null);
	let failure = $state<IssueFailure | null>(null);
	let pendingTeamId = $state("");
	let duplicateKey = "";
	let commentFailure = $state<CommentFailure | null>(null);
	let unreachable = $state.raw<CommentMention[]>([]);
	let earlierComments = $state.raw<{
		issueId: string;
		comments: IssueComment[];
		nextCursor?: string;
	} | null>(null);
	let loadingEarlier = $state(false);
	let loadedActivity = $state.raw<{ source: unknown; feed: ActivityFeed } | null>(null);
	let commentUploads = $state.raw<UploadTask[]>([]);
	let bodyUploads = $state.raw<UploadTask[]>([]);

	let editingVersion = $state(0);
	let describing = $state.raw<Document>(emptyDocument);
	let describedBase = $state.raw<Document>(emptyDocument);
	let describedConflict = $state.raw<{ mine: Document; theirs: Document } | null>(null);
	let showingHistory = $state(false);

	const edits = new IssueEdits(
		(issueId, body) =>
			api.PATCH("/workspaces/{workspaceId}/issues/{issueId}", {
				params: { path: { workspaceId: data.workspace.id, issueId } },
				body,
			}),
		(answered) => {
			if (answered.id === issue?.id && answered.version === editingVersion + 1) {
				editingVersion = answered.version;
			}
		}
	);

	const describeSaver = new Autosave(() => saveDescribed());

	async function saveDescribed(): Promise<SaveOutcome> {
		if (!issue || sameDocument(describing, describedBase)) return "saved";

		const writing = describing;

		const outcome = await edits.change(
			issue,
			{ descriptionDoc: writing },
			{ descriptionDoc: writing },
			() => editingVersion
		);

		if (outcome.kind === "unknown") return "unknown";

		if (outcome.kind === "refused") {
			if (readIssueFailure(outcome.problem).kind !== "stale") return "failed";

			await invalidate(keys.page(page.route.id));

			describedConflict = { mine: writing, theirs: asDocument(issue.descriptionDoc) };

			return "conflict";
		}

		if (!outcome.value) return "unknown";

		describedBase = writing;

		return "saved";
	}
	let descriptionEditor = $state.raw<{
		settle: (taskId: string, content: DocumentNode) => boolean;
		abandon: (taskId: string) => void;
		focus: () => void;
	} | null>(null);
	let attachmentFailure = $state<AttachmentFailure | null>(null);
	let codeLinkFailure = $state<SourceControlFailure | null>(null);
	let branchName = $state("");
	let branchCopied = $state(false);
	let copyingBranch = $state(false);

	let uploadSequence = 0;
	let settling: ReturnType<typeof setTimeout> | null = null;

	const aborts = new Map<string, () => void>();
	const sources = new Map<string, File>();
	let pendingStateId = $state("");
	const pending = new Pending();
	const surrounding = new Overlay<IssueSurroundings>();
	let confirming = $state.raw<{
		title: string;
		description: string;
		action: string;
		run: () => Promise<string | null>;
	} | null>(null);
	let confirmOpen = $state(false);
	let pushed = $state.raw<{ source: unknown; issue: Issue } | null>(null);
	let heardComments = $state.raw<{ source: unknown; comments: IssueComment[] }>({
		source: null,
		comments: [],
	});

	const realtime = useRealtime();
	const loadedDescription = $derived(
		data.opened.kind === "ready" ? data.opened.issue.description : undefined
	);

	$effect(() => {
		if (!realtime || !issue) return;

		const openIssue = issue.id;

		return realtime.on((event) => {
			if (event.issueId !== openIssue) return;

			if (event.kind === "issue.updated") {
				const arrived = event.payload as Partial<Issue>;

				if (arrived.version) pushed = { source: data.opened, issue: arrived as Issue };

				if (arrived.description !== loadedDescription) realtime.refetch(keys.issue(openIssue));
			}

			if (event.kind === "comment.posted" || event.kind === "comment.edited") {
				hear(event.payload as IssueComment);
			}

			if (event.kind === "comment.deleted") realtime.refetch(keys.issue(event.issueId));
			else askActivity();
		});
	});

	const askActivity = coalesced(async () => {
		const source = around;
		const opened = issue?.id;

		if (!opened || source?.kind !== "ready") return;

		const asked = issueActivity({ workspaceId: data.workspace.id, issueId: opened });

		await asked.refresh();

		const latest = asked.current;

		if (!latest || around !== source || issue?.id !== opened) return;

		loadedActivity = { source, feed: withLatest(activity, latest) };
	}, refetchWindowMs);

	function hear(comment: IssueComment) {
		const held = heardComments.source === around ? heardComments.comments : [];

		heardComments = {
			source: around,
			comments: [...held.filter((known) => known.id !== comment.id), comment],
		};

		if (earlierComments) {
			earlierComments = {
				...earlierComments,
				comments: replaceComment(earlierComments.comments, comment),
			};
		}
	}

	function surroundings(): IssueSurroundings | null {
		return around?.kind === "ready" ? around.around : null;
	}

	async function change<T>(
		key: string,
		run: () => Promise<ApiResult<T>>,
		show: (held: IssueSurroundings) => IssueSurroundings,
		answered?: (value: T) => (held: IssueSurroundings) => IssueSurroundings
	): Promise<Outcome<T> | undefined> {
		return pending.once(key, async () => {
			const id = surrounding.begin(show);
			const outcome = await attempt({ run });

			if (outcome.kind === "done") {
				surrounding.settle(id, surroundings(), answered?.(outcome.value));
			} else {
				surrounding.drop(id);
			}

			return outcome;
		});
	}

	function refreshBehind() {
		void invalidate(keys.page(page.route.id));
	}

	function issueRefusal(outcome: Outcome<unknown>): IssueFailure | null {
		if (outcome.kind === "done") return null;

		return outcome.kind === "refused" ? readIssueFailure(outcome.problem) : { kind: "uncertain" };
	}

	function ask(asked: NonNullable<typeof confirming>) {
		confirming = asked;
		confirmOpen = true;
	}

	async function toggleFollow() {
		if (!issue) return;

		const { id, reference } = issue;
		const self = data.member.id;
		const follow = following ? "muted" : "following";

		const outcome = await change(
			"follow",
			() =>
				api.PUT("/workspaces/{workspaceId}/issues/{issueId}/follow", {
					params: { path: { workspaceId: data.workspace.id, issueId: id } },
					body: { state: follow },
				}),
			(held) => ({
				...held,
				follow,
				watchers: [
					...held.watchers.filter((accountId) => accountId !== self),
					...(follow === "following" ? [self] : []),
				],
			})
		);

		if (!outcome) return;

		if (outcome.kind !== "done") {
			showFailure(
				follow === "following"
					? `You are not following ${reference}.`
					: `You still follow ${reference}.`,
				{ detail: outcomeLine(outcome, retryLine) }
			);

			return;
		}

		announce(
			follow === "muted"
				? `You will not be notified about ${reference} unless someone names you.`
				: `You are following ${reference}.`
		);
	}

	let delegating = $state(false);
	let addingChild = $state(false);
	let pickingProject = $state(false);
	let pickingCycle = $state(false);
	let wantsProjects = $state("");
	let wantsCycles = $state("");

	function pickProject(open: boolean) {
		pickingProject = open;

		if (!open || !issue) return;

		if (projectsAsked?.error) void projectsAsked.refresh();
		wantsProjects = issue.id;
	}

	function pickCycle(open: boolean) {
		pickingCycle = open;

		if (!open || !issue) return;

		if (cyclesAsked?.error) void cyclesAsked.refresh();
		wantsCycles = issue.id;
	}

	let delegationFailed = $state<DelegationFailure | null>(null);

	let arrived = $state.raw<IssueAround | null>(null);

	$effect(() => {
		const arriving = data.around;

		if (!(arriving instanceof Promise)) return;

		let superseded = false;

		void arriving.then((around) => {
			if (!superseded) arrived = around;
		});

		return () => {
			superseded = true;
		};
	});

	const around = $derived(data.around instanceof Promise ? arrived : data.around);
	const aroundNow = $derived<IssueAround | null>(
		around?.kind === "ready" ? { ...around, around: surrounding.over(around.around) } : around
	);
	const detail = $derived<IssueDetail>(
		preview?.detail ??
			detailOf(data.opened, aroundNow, { states: data.states, labels: data.labels, members: data.members })
	);
	const ready = $derived(detail.kind === "ready" ? detail : null);
	const delegation = $derived<DelegationPanel>(
		delegationPreview?.panel ?? (ready ? ready.delegation : { kind: "loading" })
	);
	const people = $derived(assignees(ready?.members ?? []));
	const delegationFailure = $derived(delegationFailed ?? delegationPreview?.failure ?? null);
	const read = $derived.by(() => {
		const opened = ready?.issue ?? null;
		const arrived = pushed?.source === data.opened ? pushed.issue : null;

		return arrived && arrived.version >= (opened?.version ?? 0) ? arrived : opened;
	});
	const issue = $derived(read && edits.over(read));
	const filedUnderProject = $derived(
		ready?.docs.kind === "ready" &&
			ready.docs.docs.some((doc) => doc.audience.visibility === "project")
	);
	const projectsAsked = $derived(
		issue && (addingChild || wantsProjects === issue.id || filedUnderProject)
			? openProjects({ workspaceId: data.workspace.id })
			: null
	);
	const projects = $derived(choicesOf(projectsAsked));
	const newIssueProjects = $derived(
		projects.kind === "ready" || !issue?.projectId
			? entriesOf(projects)
			: [{ id: issue.projectId, name: issue.projectName ?? "This project", slug: issue.projectSlug ?? "" }]
	);
	const cyclesAsked = $derived(
		issue && wantsCycles === issue.id
			? openCycles({ workspaceId: data.workspace.id, teamId: issue.teamId })
			: null
	);
	const cycles = $derived(choicesOf(cyclesAsked));
	const agentsAsked = $derived(
		issue && delegating ? agentsWithinReach({ workspaceId: data.workspace.id, issueId: issue.id }) : null
	);
	const agents = $derived.by((): Choices<Member> => {
		const reachable = choicesOf(agentsAsked);

		return reachable.kind === "ready"
			? { kind: "ready", entries: delegatableAgents(ready?.members ?? [], reachable.entries) }
			: reachable;
	});
	const cycling = $derived(issue ? cyclingTeams(data.cycles).has(issue.teamId) : false);
	const done = $derived(issue ? finished(issue.state.category) : false);
	registerCommandTargets("open", () => ({
		issues: issue
			? [{ id: issue.id, reference: issue.reference, title: issue.title, teamId: issue.teamId }]
			: [],
		show: (change, issueIds) => {
			const fields = bulkFields(change, data.states);

			if (!fields) return null;

			const releases = issueIds.map((issueId) => edits.show(issueId, fields));
			const drop = () => releases.forEach((release) => release());

			return {
				settle: async () => {
					await data.opened;
					drop();
				},
				drop,
			};
		},
	}));
	const assigned = $derived(delegationPreview?.assigned ?? Boolean(issue?.assigneeAccountId));
	const following = $derived(ready?.follow === "following");
	const labels = $derived(applied ?? issue?.labels ?? []);
	const slug = $derived(page.params.workspace ?? "");
	const at = $derived((path: string) => workspacePath(slug, path));
	const backToList = $derived(listReturn(page.url, slug, at("/issues")));

	const knownLabels = $derived([
		...(ready?.labels ?? []),
		...createdLabels.filter(
			(created) => !(ready?.labels ?? []).some((label) => label.id === created.id)
		),
	]);

	const teams = $derived(data.teams ?? []);
	const assigneeName = $derived(
		ready?.members.find((member) => member.accountId === issue?.assigneeAccountId)?.displayName ?? ""
	);
	const attachments = $derived<AttachmentPanel>(
		attachmentPreview?.panel ??
			(ready ? ready.attachments : ({ kind: "loading" } as AttachmentPanel))
	);
	const codeLinks = $derived<CodeLink[]>(
		ready?.codeLinks ?? []
	);
	const questions = $derived<IssueQuestion[]>(ready ? ready.questions : []);
	const right = $derived<DecisionRight>(ready ? ready.right : { canDecide: false });
	const runs = $derived<Execution[]>(ready ? ready.runs : []);
	const changed = $derived<IssueRepositoryChange[]>(ready ? (ready.changeset?.repositories ?? []) : []);
	const automationSuppressed = $derived(issue?.automationPaused ?? false);
	const mirrorConflicts = $derived(ready?.mirrorConflicts ?? []);
	const shipping = $derived(ready?.shipping ?? { releases: [], deployments: [] });
	const activity = $derived<ActivityFeed>(
		activityPreview?.feed ??
			(loadedActivity?.source === around ? loadedActivity?.feed : undefined) ??
			ready?.activity ?? { kind: "loading" }
	);
	const shownCommentUploads = $derived(attachmentPreview?.uploads ?? commentUploads);

	// The branch name is asked for rather than built here: the template belongs to the team
	// and only the server knows it.
	function problemOf(outcome: Outcome<unknown>): unknown {
		return outcome.kind === "refused" ? outcome.problem : undefined;
	}

	async function copyBranchName() {
		if (!issue) return;

		const { id } = issue;

		copyingBranch = true;
		branchCopied = false;
		codeLinkFailure = null;

		try {
			const outcome = await attempt({
				run: () =>
					api.GET("/workspaces/{workspaceId}/issues/{issueId}/branch-name", {
						params: { path: { workspaceId: data.workspace.id, issueId: id } },
					}),
			});

			if (outcome.kind !== "done") {
				codeLinkFailure = sourceControlFailure(problemOf(outcome));

				return;
			}

			branchName = outcome.value.branch;
			branchCopied = await copyText(outcome.value.branch, `Copied ${outcome.value.branch}`);
		} finally {
			copyingBranch = false;
		}
	}

	async function setAutomation(suppressed: boolean) {
		if (!issue) return;

		const { id, reference } = issue;

		codeLinkFailure = null;

		const outcome = await pending.once("automation", async () => {
			const release = edits.show(id, { automationPaused: suppressed });

			try {
				const answer = await attempt({
					run: () =>
						api.PUT("/workspaces/{workspaceId}/issues/{issueId}/code-automation", {
							params: { path: { workspaceId: data.workspace.id, issueId: id } },
							body: { suppressed },
						}),
				});

				if (answer.kind !== "refused") await invalidate(keys.page(page.route.id));

				return answer;
			} finally {
				release();
			}
		});

		if (!outcome) return;

		if (outcome.kind === "done") {
			showSuccess(
				suppressed
					? `Git automation is paused for ${reference}.`
					: `Git automation is running again for ${reference}.`
			);
		} else if (issue?.id === id) {
			codeLinkFailure = sourceControlFailure(problemOf(outcome));
		} else {
			showFailure(`Git automation did not change for ${reference}.`);
		}
	}

	function unlinkCode(link: CodeLink) {
		if (!issue) return;

		const { id, reference } = issue;

		ask({
			title: "Unlink this change?",
			description: `It stops counting towards ${reference}. The change itself is not touched.`,
			action: "Unlink",
			run: async () => {
				const outcome = await change(
					`code-link:${link.id}`,
					() =>
						api.DELETE("/workspaces/{workspaceId}/issues/{issueId}/code-links/{linkId}", {
							params: { path: { workspaceId: data.workspace.id, issueId: id, linkId: link.id } },
						}),
					(held) => ({ ...held, codeLinks: held.codeLinks.filter((other) => other.id !== link.id) })
				);

				if (!outcome || outcome.kind === "done") return null;

				return outcomeLine(outcome, codeFailureMessage(sourceControlFailure(problemOf(outcome))));
			},
		});
	}

	const thread = $derived<CommentThread>(
		threadWith(
			commentPreview?.thread ?? ready?.comments ?? { kind: "loading" },
			earlierComments?.issueId === issue?.id ? earlierComments : null,
			heardComments.source === around ? heardComments.comments : []
		)
	);

	const form = superForm(defaults(zod4(issueEditSchema)), {
		id: "issue-edit",
		SPA: true,
		validators: zod4Client(issueEditSchema),
		resetForm: false,
		onUpdate: async ({ form: pending }) => {
			if (!pending.valid || !issue) return;

			describeSaver.stop();

			const clear: NonNullable<IssueChange["clear"]> = [];
			const body: IssueChange = {};

			if (pending.data.title !== issue.title) body.title = pending.data.title;

			if (!sameDocument(describing, describedBase)) body.descriptionDoc = describing;

			if (pending.data.estimate === "") {
				if (issue.estimate) clear.push("estimate");
			} else if (Number(pending.data.estimate) !== issue.estimate) {
				body.estimate = Number(pending.data.estimate);
			}

			if (pending.data.dueOn === "") {
				if (issue.dueOn) clear.push("dueOn");
			} else if (pending.data.dueOn !== issue.dueOn) {
				body.dueOn = pending.data.dueOn;
			}

			if (clear.length > 0) body.clear = clear;

			if (Object.keys(body).length === 0) {
				editingField = null;

				return;
			}

			const written = describing;

			if (await patch(body, {}, () => editingVersion)) {
				describedBase = written;
				editingField = null;
				describedConflict = null;
				describeSaver.rest();
				announce(`Saved ${issue.reference}.`);

				return;
			}

			if (failure?.kind === "stale" && failure.fields.includes("description")) {
				describedConflict = { mine: describing, theirs: asDocument(issue.descriptionDoc) };
			}

			if (failure?.kind === "invalid") {
				for (const field of failure.fields) {
					if (field === "title") setError(pending, "title", "Give the issue a title.");
					if (field === "description") setError(pending, "description", "That description cannot be stored.");
					if (field === "estimate") setError(pending, "estimate", "Use a whole number of points.");
					if (field === "dueOn") setError(pending, "dueOn", "Use a date like 2026-09-01.");
				}
			}
		},
	});
	const { form: formData, enhance, submitting } = form;

	$effect(() => {
		if (!issue || editingField) return;

		const seed = {
			title: issue.title,
			description: issue.description,
			priority: issue.priority,
			assigneeId: issue.assigneeAccountId ?? "",
			estimate: issue.estimate ? String(issue.estimate) : "",
			dueOn: issue.dueOn ?? "",
		};

		formData.update((current) => ({ ...current, ...seed }), { taint: false });
	});
	function recall() {
		if (!issue || delegation.kind !== "held") return;

		const { id, reference } = issue;
		const { agentName } = delegation.delegation;

		ask({
			title: `Take ${reference} back from ${agentName}?`,
			description: `${agentName} will no longer hold this issue. A run already under way keeps going until you stop it.`,
			action: "Take it back",
			run: async () => {
				delegationFailed = null;

				const outcome = await change(
					"delegation",
					() =>
						api.DELETE("/workspaces/{workspaceId}/issues/{issueId}/delegation", {
							params: { path: { workspaceId: data.workspace.id, issueId: id } },
						}),
					(held) => ({ ...held, delegation: { kind: "none" } })
				);

				if (!outcome) return null;

				if (outcome.kind !== "done") {
					return outcome.kind === "unknown"
						? unknownLine
						: delegationFailureMessage(readDelegationFailure(outcome.problem));
				}

				showSuccess(`${agentName} no longer holds ${reference}.`);
				refreshBehind();

				return null;
			},
		});
	}

	function handedOver(held: IssueDelegation) {
		const show = (around: IssueSurroundings): IssueSurroundings => ({
			...around,
			delegation: { kind: "held", delegation: held },
		});

		delegationFailed = null;
		surrounding.settle(surrounding.begin(show), surroundings(), show);
		refreshBehind();
	}

	async function fileEvidence(criterionId: string, input: EvidenceInput) {
		if (!issue) return null;

		const { id } = issue;

		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/issues/{issueId}/criteria", {
					params: { path: { workspaceId: data.workspace.id, issueId: id } },
					body: { criterionId, kind: input.kind, label: input.label, url: input.url || undefined },
				}),
		});

		if (outcome.kind === "done" && issue?.id === id) {
			const filed = outcome.value;
			const show = (held: IssueSurroundings): IssueSurroundings => ({
				...held,
				criteria: withEvidence(held.criteria, filed),
			});

			surrounding.settle(surrounding.begin(show), surroundings(), show);
		}

		return readEvidenceRefusal(outcome);
	}

	function forgetEvidence(evidence: CriterionEvidence) {
		if (!issue) return;

		const { id } = issue;

		ask({
			title: "Take this evidence back?",
			description: `“${evidence.label}” no longer answers the criterion. This cannot be undone.`,
			action: "Take it back",
			run: async () => {
				const outcome = await change(
					`evidence:${evidence.id}`,
					() =>
						api.DELETE(
							"/workspaces/{workspaceId}/issues/{issueId}/criteria/evidence/{evidenceId}",
							{
								params: {
									path: { workspaceId: data.workspace.id, issueId: id, evidenceId: evidence.id },
								},
							}
						),
					(held) => ({ ...held, criteria: withoutEvidence(held.criteria, evidence.id) })
				);

				return outcome ? (readEvidenceRefusal(outcome)?.line ?? null) : null;
			},
		});
	}

	async function changeLabels(labelIds: string[]) {
		if (!issue) return;

		const turn = ++labelTurn;
		const known = knownLabels;

		labelFailure = null;
		failure = null;
		applied = labelIds.flatMap((id) => known.find((label) => label.id === id) ?? []);

		await edits.idle();

		if (turn !== labelTurn) return;

		const outcome = await setIssueLabels({ workspaceId: data.workspace.id, issue, labelIds });

		if (outcome.kind === "superseded") return;

		if (outcome.kind === "changed") {
			const count = outcome.issue.labels.length;

			edits.accept(outcome.issue);
			catchUp();

			announce(`This issue now carries ${count} ${count === 1 ? "label" : "labels"}.`);
		} else {
			labelFailure =
				outcome.kind === "refused"
					? refusedLabelFailure(outcome.problem, outcome.status)
					: { kind: "unavailable" };

			await invalidate(keys.page(page.route.id));
		}

		if (turn === labelTurn) applied = null;
	}

	async function patch(
		body: IssueChange,
		fields: Partial<DescribedIssue>,
		expected?: () => number
	): Promise<boolean> {
		if (!issue) return false;

		const target = issue;

		failure = null;
		labelFailure = null;

		const outcome = await edits.change(target, body, fields, expected);

		if (outcome.kind === "done") {
			catchUp();

			return true;
		}

		const refused: IssueFailure =
			outcome.kind === "refused" ? readIssueFailure(outcome.problem) : { kind: "uncertain" };

		if (issue?.id !== target.id) {
			showFailure(`${target.reference} did not change.`, { detail: issueFailureMessage(refused) });

			return false;
		}

		failure = refused;
		await invalidate(keys.page(page.route.id));

		return false;
	}

	function catchUp() {
		if (realtime?.connected) askActivity();
		else void invalidate(keys.page(page.route.id));
	}

	async function move(stateId: string) {
		if (!issue || issue.state.id === stateId) return;

		const target = (ready?.states ?? []).find((state) => state.id === stateId);

		if (await patch({ stateId }, target ? { state: target } : {})) {
			announce(`Moved ${issue.reference} to ${target?.name ?? "another status"}`);

			return;
		}

		if (failure?.kind === "children_open") pendingStateId = stateId;
	}

	async function answerQuestion(question: IssueQuestion, answer: string): Promise<string | null> {
		if (!issue) return null;

		const { id } = issue;

		const outcome = await change(
			`question:${question.id}`,
			() =>
				api.POST("/workspaces/{workspaceId}/issues/{issueId}/questions/{questionId}/answer", {
					params: {
						path: { workspaceId: data.workspace.id, issueId: id, questionId: question.id },
					},
					body: { answer },
				}),
			(held) => held,
			(settled) => (held) => ({
				...held,
				questions: held.questions.map((other) => (other.id === question.id ? settled : other)),
			})
		);

		if (!outcome) return null;
		if (outcome.kind === "done") {
			catchUp();

			return null;
		}

		return outcomeLine(outcome, retryLine);
	}

	async function dismissQuestion(question: IssueQuestion): Promise<string | null> {
		if (!issue) return null;

		const { id } = issue;

		const outcome = await change(
			`question:${question.id}`,
			() =>
				api.POST("/workspaces/{workspaceId}/issues/{issueId}/questions/{questionId}/dismiss", {
					params: {
						path: { workspaceId: data.workspace.id, issueId: id, questionId: question.id },
					},
				}),
			(held) => held,
			(settled) => (held) => ({
				...held,
				questions: held.questions.map((other) => (other.id === question.id ? settled : other)),
			})
		);

		if (!outcome) return null;
		if (outcome.kind === "done") {
			catchUp();

			return null;
		}

		return outcomeLine(outcome, retryLine);
	}

	async function setPriority(priority: IssuePriority) {
		if (!issue || issue.priority === priority) return;

		await patch({ priority }, { priority });
	}

	async function setAssignee(accountId: string) {
		if (!issue || (issue.assigneeAccountId ?? "") === accountId) return;

		await patch(accountId === "" ? { clear: ["assignee"] } : { assigneeId: accountId }, {
			assigneeAccountId: accountId || undefined,
		});
	}

	async function setCycle(cycleId: string) {
		if (!issue || (issue.cycleId ?? "") === cycleId) return;

		await patch(cycleId === "" ? { clear: ["cycle"] } : { cycleId }, {
			cycleId: cycleId || undefined,
			cycleNumber: entriesOf(cycles).find((cycle) => cycle.id === cycleId)?.number,
		});
	}

	async function setProject(projectId: string) {
		if (!issue || (issue.projectId ?? "") === projectId) return;

		const project = entriesOf(projects).find((candidate) => candidate.id === projectId);

		await patch(projectId === "" ? { clear: ["project"] } : { projectId }, {
			projectId: projectId || undefined,
			projectName: project?.name,
			projectSlug: project?.slug,
		});
	}

	async function addRelation(
		kind: IssueRelationKind,
		counterpartId: string,
		closeDuplicate: boolean
	): Promise<void> {
		if (!issue) return;

		const { id } = issue;

		failure = null;

		const outcome = await change(
			"relation",
			() =>
				api.POST("/workspaces/{workspaceId}/issues/{issueId}/relations", {
					params: { path: { workspaceId: data.workspace.id, issueId: id } },
					body: { kind, issueId: counterpartId, closeDuplicate },
				}),
			(held) => held,
			(added) => (held) =>
				"kind" in added && "issue" in added
					? { ...held, relations: withRelation(held.relations, added) }
					: held
		);

		if (!outcome) return;

		failure = issueRefusal(outcome);
		refreshBehind();
	}

	async function removeRelation(relation: IssueRelation) {
		if (!issue) return;

		const { id } = issue;

		failure = null;

		const outcome = await change(
			`relation:${relation.id}`,
			() =>
				api.DELETE("/workspaces/{workspaceId}/issues/{issueId}/relations/{relationId}", {
					params: {
						path: { workspaceId: data.workspace.id, issueId: id, relationId: relation.id },
					},
				}),
			(held) => ({ ...held, relations: withoutRelation(held.relations, relation.id) })
		);

		if (!outcome) return;

		failure = issueRefusal(outcome);
		refreshBehind();

		if (outcome.kind === "done") {
			showSuccess(`${relation.issue.reference} is no longer linked.`, {
				action: "Undo",
				onaction: () => {
					if (issue?.id === id) void addRelation(relation.kind, relation.issue.id, false);
				},
			});
		}
	}

	async function setParent(parent: IssueCandidate | null) {
		const parentId = parent?.id ?? null;

		if (!issue || (issue.parentId ?? null) === parentId) return;

		const target = issue;

		failure = null;

		const outcome = await edits.perform(
			target,
			{
				parentId: parentId ?? undefined,
				parentReference: parent?.reference,
			},
			(version) =>
				api.POST("/workspaces/{workspaceId}/issues/{issueId}/parent", {
					params: { path: { workspaceId: data.workspace.id, issueId: target.id } },
					body: { expectedVersion: version, parentId },
				})
		);

		if (issue?.id === target.id) failure = issueRefusal(outcome);
		refreshBehind();
	}

	async function completeAnyway() {
		if (!issue || !pendingStateId) return;

		const stateId = pendingStateId;
		pendingStateId = "";

		const target = (ready?.states ?? []).find((state) => state.id === stateId);

		await patch({ stateId, acknowledgeOpenChildren: true }, target ? { state: target } : {});
	}

	async function setStatus(status: IssueStatus) {
		if (!issue || issue.status === status) return;

		const target = issue;

		failure = null;

		const outcome = await edits.perform(target, { status }, (version) =>
			api.POST("/workspaces/{workspaceId}/issues/{issueId}/status", {
				params: { path: { workspaceId: data.workspace.id, issueId: target.id } },
				body: { expectedVersion: version, status },
			})
		);

		refreshBehind();

		if (outcome.kind !== "done") {
			if (issue?.id === target.id) failure = issueRefusal(outcome);

			return;
		}

		if (status === "active") {
			announce(`${target.reference} is back.`);

			return;
		}

		showSuccess(`${target.reference} is ${status === "archived" ? "archived" : "deleted"}.`, {
			action: "Undo",
			onaction: () => {
				if (issue?.id === target.id) void setStatus(target.status);
			},
		});
	}

	async function moveToTeam(teamId: string, acknowledgeLabelLoss: boolean) {
		if (!issue || issue.teamId === teamId) return;

		const target = issue;

		failure = null;

		await pending.once("team", async () => {
			await edits.idle();

			const outcome = await attempt({
				run: () =>
					api.POST("/workspaces/{workspaceId}/issues/{issueId}/team", {
						params: { path: { workspaceId: data.workspace.id, issueId: target.id } },
						body: { expectedVersion: expectedVersion(target), teamId, acknowledgeLabelLoss },
					}),
			});

			if (outcome.kind === "done") {
				pendingTeamId = "";
				remember(outcome.value);
				showSuccess(`${target.reference} is now ${outcome.value.reference}.`);

				if (issue?.id === target.id) await goto(at(`/issues/${outcome.value.reference}`));

				return;
			}

			const refused = issueRefusal(outcome) ?? { kind: "unavailable" };

			if (issue?.id !== target.id) {
				showFailure(`${target.reference} stayed on its team.`, {
					detail: issueFailureMessage(refused),
				});

				return;
			}

			failure = refused;
			pendingTeamId = refused.kind === "labels_out_of_scope" ? teamId : "";
		});
	}

	async function comment(
		body: Document,
		attachmentIds: string[],
		parentCommentId?: string
	): Promise<boolean> {
		if (!issue) return false;

		const { id } = issue;

		commentFailure = null;

		const outcome = await attempt({
			run: () =>
				api.POST("/workspaces/{workspaceId}/issues/{issueId}/comments", {
					params: { path: { workspaceId: data.workspace.id, issueId: id } },
					body: { body: documentText(body), bodyDoc: body, parentCommentId, attachmentIds },
				}),
		});

		if (outcome.kind !== "done" || !("unreachable" in outcome.value)) {
			commentFailure = readCommentFailure(problemOf(outcome));

			return false;
		}

		unreachable = outcome.value.unreachable;
		commentUploads = [];
		if (issue?.id === id) hear(outcome.value.comment);
		catchUp();

		return true;
	}

	async function editComment(commentId: string, body: Document): Promise<boolean> {
		if (!issue) return false;

		const { id } = issue;

		commentFailure = null;

		const outcome = await attempt({
			run: () =>
				api.PATCH("/workspaces/{workspaceId}/issues/{issueId}/comments/{commentId}", {
					params: { path: { workspaceId: data.workspace.id, issueId: id, commentId } },
					body: { body: documentText(body), bodyDoc: body },
				}),
		});

		if (outcome.kind !== "done") {
			commentFailure = readCommentFailure(problemOf(outcome));

			return false;
		}

		if (issue?.id === id) hear(outcome.value);

		return true;
	}

	function removeComment(commentId: string) {
		const held = thread.kind === "ready" ? findComment(thread.comments, commentId) : undefined;

		if (!issue || !held) return;

		const { id } = issue;

		ask({
			title: "Delete this comment?",
			description: "Its text is gone for everyone. Replies to it stay.",
			action: "Delete comment",
			run: async () => {
				const outcome = await attempt({
					run: () =>
						api.DELETE("/workspaces/{workspaceId}/issues/{issueId}/comments/{commentId}", {
							params: { path: { workspaceId: data.workspace.id, issueId: id, commentId } },
						}),
				});

				if (outcome.kind !== "done") {
					return outcomeLine(outcome, commentFailureMessage(readCommentFailure(problemOf(outcome))));
				}

				if (issue?.id === id) hear({ ...held, deleted: true, body: "", reactions: [] });

				return null;
			},
		});
	}

	async function react(commentId: string, reaction: CommentReaction, on: boolean): Promise<void> {
		const held = thread.kind === "ready" ? findComment(thread.comments, commentId) : undefined;

		if (!issue || !held) return;

		const path = { workspaceId: data.workspace.id, issueId: issue.id, commentId, reaction };

		commentFailure = null;

		await pending.once(`react:${commentId}:${reaction}`, async () => {
			const outcome = await attempt({
				optimistic: () => hear(withReaction(held, reaction, data.member.id, on)),
				run: () =>
					on
						? api.PUT(
								"/workspaces/{workspaceId}/issues/{issueId}/comments/{commentId}/reactions/{reaction}",
								{ params: { path } }
							)
						: api.DELETE(
								"/workspaces/{workspaceId}/issues/{issueId}/comments/{commentId}/reactions/{reaction}",
								{ params: { path } }
							),
			});

			if (issue?.id !== path.issueId) return;

			if (outcome.kind === "done") {
				hear(outcome.value);

				return;
			}

			const current = thread.kind === "ready" ? findComment(thread.comments, commentId) : undefined;

			hear(withReaction(current ?? held, reaction, data.member.id, !on));
			commentFailure = readCommentFailure(problemOf(outcome));
		});
	}

	async function moreComments(): Promise<void> {
		const base = thread;

		if (!issue || base.kind !== "ready" || !base.nextCursor) return;

		const opened = issue.id;

		await act(async () => {
			const { data: page, error } = await api.GET(
				"/workspaces/{workspaceId}/issues/{issueId}/comments",
				{
					params: {
						path: { workspaceId: data.workspace.id, issueId: issue.id },
						query: { cursor: base.nextCursor },
					},
				}
			);

			if (error || !page) {
				commentFailure = readCommentFailure(error);

				return;
			}

			earlierComments = {
				issueId: opened,
				comments: page.comments.reduce(placeComment, base.comments),
				nextCursor: page.nextCursor,
			};
		});
	}

	async function moreActivity(): Promise<void> {
		const base = activity;

		if (!issue || base.kind !== "ready" || !base.nextCursor) return;

		await act(async () => {
			const { data: page, error } = await api.GET(
				"/workspaces/{workspaceId}/issues/{issueId}/activity",
				{
					params: {
						path: { workspaceId: data.workspace.id, issueId: issue.id },
						query: { cursor: base.nextCursor },
					},
				}
			);

			if (error || !page) {
				commentFailure = readCommentFailure(error);

				return;
			}

			loadedActivity = {
				source: around,
				feed: {
					kind: "ready",
					events: [...base.events, ...page.events],
					nextCursor: page.nextCursor,
				},
			};
		});
	}

	async function act(run: () => Promise<void>): Promise<void> {
		commentFailure = null;

		try {
			await run();
		} catch {
			commentFailure = { kind: "unavailable" };
		}
	}

	function replaceTask(into: "comment" | "body", task: UploadTask) {
		const list = into === "comment" ? commentUploads : bodyUploads;
		const next = list.some((entry) => entry.id === task.id)
			? list.map((entry) => (entry.id === task.id ? task : entry))
			: [...list, task];

		if (into === "comment") {
			commentUploads = next;
		} else {
			bodyUploads = next;
		}
	}

	function refreshOnceUploadsSettle() {
		if (settling !== null) clearTimeout(settling);

		settling = setTimeout(() => {
			settling = null;
			void invalidate(keys.page(page.route.id));
		}, uploadsSettleMs);
	}

	function begin(into: "comment" | "body", files: File[]): string[] {
		if (!issue) return [];

		attachmentFailure = null;

		return files.map((file) => {
			const taskId = `upload-${(uploadSequence += 1)}`;
			const task = newTask(taskId, file);

			sources.set(taskId, file);
			replaceTask(into, task);

			void run(into, taskId, file, task);

			return taskId;
		});
	}

	async function run(into: "comment" | "body", taskId: string, file: File, task: UploadTask) {
		if (!issue) return;

		try {
			await sendFile(into, taskId, file, task);
		} catch {
			replaceTask(into, { ...task, state: "failed", failure: { kind: "unavailable" } });

			if (into === "body") descriptionEditor?.abandon(taskId);
		}
	}

	async function sendFile(into: "comment" | "body", taskId: string, file: File, task: UploadTask) {
		if (!issue) return;

		await upload(
			{ workspaceId: data.workspace.id, issueId: issue.id },
			file,
			task,
			(next) => {
				replaceTask(into, next);

				if (into === "body" && (next.state === "cancelled" || next.state === "failed")) {
					descriptionEditor?.abandon(taskId);
				}

				if (next.state === "done" && next.attachment) {
					if (into === "body") descriptionEditor?.settle(taskId, attachmentNode(next.attachment));

					refreshOnceUploadsSettle();
				}
			},
			(abort) => aborts.set(taskId, abort)
		);
	}

	function cancelUpload(taskId: string) {
		aborts.get(taskId)?.();
	}

	function retryUpload(into: "comment" | "body", taskId: string) {
		const file = sources.get(taskId);

		if (!file) return;

		const task = newTask(taskId, file);

		replaceTask(into, task);
		void run(into, taskId, file, task);
	}

	function dismissUpload(into: "comment" | "body", taskId: string) {
		if (into === "body") descriptionEditor?.abandon(taskId);

		const list = into === "comment" ? commentUploads : bodyUploads;
		const next = list.filter((entry) => entry.id !== taskId);

		if (into === "comment") {
			commentUploads = next;
		} else {
			bodyUploads = next;
		}
	}

	function removeAttachment(attachmentId: string) {
		if (!issue) return;

		const { id } = issue;
		const named =
			attachments.kind === "ready"
				? attachments.attachments.find((held) => held.id === attachmentId)?.fileName
				: undefined;

		attachmentFailure = null;

		ask({
			title: `Remove ${named ?? "this file"}?`,
			description: "The file is deleted for everyone. Anywhere it is shown will be left without it.",
			action: "Remove file",
			run: async () => {
				const outcome = await change(
					`attachment:${attachmentId}`,
					() =>
						api.DELETE("/workspaces/{workspaceId}/issues/{issueId}/attachments/{attachmentId}", {
							params: { path: { workspaceId: data.workspace.id, issueId: id, attachmentId } },
						}),
					(held) => {
						if (held.attachments.kind !== "ready") return held;

						const left = held.attachments.attachments.filter((other) => other.id !== attachmentId);

						return {
							...held,
							attachments: left.length > 0 ? { kind: "ready", attachments: left } : { kind: "empty" },
						};
					}
				);

				if (!outcome || outcome.kind === "done") return null;

				return outcomeLine(
					outcome,
					attachmentFailureMessage(readAttachmentFailure(problemOf(outcome)))
				);
			},
		});
	}

	function when(timestamp: string): string {
		return onDateAndTime(timestamp, data.workspace.timezone);
	}

	let editingField = $state<"title" | "description" | null>(null);
	let titleField = $state<HTMLInputElement | null>(null);
	let parentPicking = $state(false);
	let pickingDue = $state(false);
	let pickingStatus = $state(false);
	let pickingPriority = $state(false);
	let pickingAssignee = $state(false);
	let pickingLabels = $state(false);
	let stripStatus = $state(false);
	let showingDetails = $state(false);
	let stripPriority = $state(false);
	let stripAssignee = $state(false);

	let detailWidth = $state(0);
	let workspaceWidth = $state(0);
	const splitWidth = 615;
	let expanded = $state(false);
	const docked = $derived(Boolean(data.queue) && !expanded);
	const railShown = $derived(detailWidth >= 760 && !panels.collapsed("properties"));
	const sizeLabel = $derived(expanded ? "Collapse to Dock" : "Expand issue");

	function togglePage() {
		expanded = !expanded;
	}

	const statusOptions = $derived(
		(ready?.states ?? []).map((state, index) => ({
			value: state.id,
			label: state.name,
			checked: state.id === issue?.state.id,
			hint: index < 6 ? String(index + 1) : undefined,
		}))
	);
	const assigneeOptions = $derived([
		{ value: "", label: "Unassigned", checked: !issue?.assigneeAccountId },
		...people.map((member) => ({
			value: member.accountId,
			label: member.displayName || member.email || member.accountId,
			checked: member.accountId === issue?.assigneeAccountId,
		})),
	]);
	let filingUnder = $state.raw<{ id: string; reference: string } | null>(null);
	let childPrefill = $state<NewIssuePrefill | undefined>(undefined);

	function addSubIssue() {
		childPrefill = undefined;
		filingUnder = issue ? { id: issue.id, reference: issue.reference } : null;
		addingChild = true;
	}

	const due =$derived(issue?.dueOn ? parseDate(issue.dueOn) : undefined);
	let shown = $state<"all" | "comments">("all");

	const role = $derived(
		preview?.role ??
			ready?.members.find((member) => member.accountId === data.member.id)?.role ??
			"member"
	);
	const canEdit = $derived(Boolean(issue) && role !== "viewer" && issue?.status === "active");
	const closedIssue = $derived(
		issue?.state.category === "complete" || issue?.state.category === "abandoned"
	);

	function nameOf(accountId: string | undefined): string {
		if (!accountId) return "";

		const member = ready?.members.find((candidate) => candidate.accountId === accountId);

		return member?.displayName || member?.email || "";
	}

	function settleUnder(parent: { id: string; reference: string } | null) {
		return (outcome: CreationOutcome) => settle(outcome, parent);
	}

	function settle(outcome: CreationOutcome, parent: { id: string; reference: string } | null) {
		if (outcome.kind === "refused") {
			answerRefusal(outcome, (input) => {
				childPrefill = input;
				filingUnder = parent;
				addingChild = true;
			});

			return;
		}

		const { issue: raised } = outcome;

		remember(raised);

		if (!parent || issue?.id !== parent.id) return;

		const show = (held: IssueSurroundings) => withChild(held, raised);

		surrounding.settle(surrounding.begin(show), surroundings(), show);
		announce(`${raised.reference} is filed under ${parent.reference}`);
		catchUp();
	}

	async function moveChild(child: ListedIssue, stateId: string) {
		const state = ready?.states.find((candidate) => candidate.id === stateId);

		if (!state || child.state.id === stateId) return;

		failure = null;

		const outcome = await change(
			`child:${child.id}`,
			() =>
				api.PATCH("/workspaces/{workspaceId}/issues/{issueId}", {
					params: { path: { workspaceId: data.workspace.id, issueId: child.id } },
					body: { expectedVersion: expectedVersion(child), stateId },
				}),
			(held) => withChildState(held, child.id, state)
		);

		if (!outcome) return;

		if (outcome.kind === "done") {
			remember(outcome.value);

			return;
		}

		showFailure(`${child.reference} is still ${child.state.name}.`, {
			detail: issueFailureMessage(issueRefusal(outcome) ?? { kind: "unavailable" }),
		});
		refreshBehind();
	}

	async function setEstimate(points: string) {
		if (!issue) return;

		const estimate = points === "" ? undefined : Number(points);
		if (issue.estimate === estimate) return;

		await patch(estimate === undefined ? { clear: ["estimate"] } : { estimate }, { estimate });
	}

	async function setDue(date: string) {
		if (!issue || (issue.dueOn ?? "") === date) return;

		await patch(date === "" ? { clear: ["dueOn"] } : { dueOn: date }, { dueOn: date || undefined });
	}
	const dirty = $derived(
		Boolean(issue) &&
			(($formData.title !== issue?.title && editingField === "title") ||
				(!sameDocument(describing, describedBase) && editingField === "description"))
	);

	$effect(() => {
		const writing = describing;

		if (editingField !== "description" || !issue) return;

		if (sameDocument(writing, describedBase)) return;

		if (describedConflict) return;

		describeSaver.schedule();
	});

	$effect(() => {
		if (editingField === "description") return;

		describeSaver.stop();
	});

	const unsaved = $derived(
		Boolean(issue) && editingField !== "description" && !edits.saving && !sameDocument(describing, describedBase)
	);

	const watchers = $derived(
		(ready?.watchers ?? []).flatMap((accountId) => {
			const member = ready?.members.find((candidate) => candidate.accountId === accountId);
			const detail = member ? personDetail(member) : null;

			return detail ? [detail] : [];
		})
	);

	const reporter = $derived(
		ready?.members.find((member) => member.accountId === issue?.createdByAccountId)?.displayName ??
			"Someone"
	);
	const commentTotal = $derived(thread.kind === "ready" ? thread.comments.length : 0);
	const lastActivity = $derived(
		activity.kind === "ready" ? (activity.events.at(-1)?.createdAt ?? null) : null
	);
	const issueLink = $derived(
		issue ? `${page.url.host}${at(`/issues/${issue.reference}`)}` : ""
	);
	let linking = $state(false);

	const showChildren = $derived((ready?.children.length ?? 0) > 0);
	const showLinks = $derived((ready?.relations.length ?? 0) > 0 || linking);
	const showDocs = $derived(
		ready?.docs.kind === "unavailable" || (ready?.docs.kind === "ready" && ready.docs.docs.length > 0)
	);
	const showAttachments = $derived(
		attachments.kind === "ready" ||
			attachments.kind === "unavailable" ||
			attachmentFailure !== null ||
			(editingField !== "description" &&
				(attachmentPreview?.bodyUploads ?? bodyUploads).length > 0)
	);
	const showCodeLinks = $derived(
		codeLinks.length > 0 ||
			shipping.releases.length > 0 ||
			shipping.deployments.length > 0 ||
			mirrorConflicts.length > 0 ||
			codeLinkFailure !== null ||
			(branchName !== "" && !branchCopied) ||
			automationSuppressed
	);

	let visitOrder = $state<string[] | null>(null);

	$effect(() => {
		visitOrder = orderFor(backToList);
	});

	const neighbours = $derived(issue ? neighboursIn(visitOrder, issue.reference) : null);
	const openedFrom = $derived(page.url.searchParams.get("from"));
	const stepHref = $derived((reference: string) => {
		const href = at(`/issues/${reference}`);

		return openedFrom ? withReturn(href, openedFrom) : href;
	});

	const reopenState = $derived(
		(ready?.states ?? []).find(
			(state) => state.category !== "complete" && state.category !== "abandoned"
		)
	);

	const events = $derived(
		activity.kind === "ready"
			? activity.events.filter((event) => readable(event)).map((event) => ({
					id: event.id,
					at: event.createdAt,
					line: `${actorLabel(event)} · ${event.changes.map(changeLine).join(", ")}`,
				}))
			: []
	);

	async function loadEarlier() {
		if (loadingEarlier) return;

		loadingEarlier = true;

		try {
			await Promise.all([moreComments(), moreActivity()]);
		} finally {
			loadingEarlier = false;
		}
	}

	function announce(message: string) {
		showSuccess(message);
	}

	async function copy(text: string, said: string) {
		await copyText(text, said);
	}

	function startEditing(field: "title" | "description") {
		if (!canEdit || !issue) return;

		formData.update((current) => ({ ...current, title: issue.title }), { taint: false });

		if (!unsaved) {
			describedBase = asDocument(issue.descriptionDoc);
			describing = describedBase;
			editingVersion = issue.version;
			describedConflict = null;
		}

		editingField = field;
	}

	const editedField = $derived(editingField === "title" ? titleField : null);

	$effect(() => {
		if (!editedField) return;

		editedField.focus();
		editedField.setSelectionRange(editedField.value.length, editedField.value.length);
	});

	function stopEditing() {
		editingField = null;
		failure = null;

		if (!sameDocument(describing, describedBase) && !describedConflict) {
			void describeSaver.flush();
		}
	}

	function breakOut(selected: string) {
		if (!issue) return;

		const said = selected.trim();

		childPrefill = {
			teamId: issue.teamId,
			projectId: issue.projectId ?? "",
			title: said,
			description: {
				type: "doc",
				content: [
					{
						type: "paragraph",
						content: [
							{ type: "text", text: "Broken out of " },
							{
								type: "issueRef",
								attrs: {
									issueId: issue.id,
									reference: issue.reference,
									title: issue.title,
									href: at(`/issues/${issue.reference}`),
								},
							},
							{ type: "text", text: "." },
						],
					},
				],
			},
		};

		filingUnder = { id: issue.id, reference: issue.reference };
		addingChild = true;
	}

	function promote(comment: IssueComment, into: "issue" | "description") {
		if (!issue) return;

		const said = asDocument(comment.bodyDoc);
		const source: Document = {
			type: "doc",
			content: [
				...(said.content ?? []),
				{
					type: "paragraph",
					content: [
						{ type: "text", text: "Said by " },
						{ type: "text", text: authorLabel(comment) },
						{ type: "text", text: " in " },
						{
							type: "text",
							text: "the conversation",
							marks: [
								{
									type: "link",
									attrs: { href: `${at(`/issues/${issue.reference}`)}#comment-${comment.id}` },
								},
							],
						},
						{ type: "text", text: "." },
					],
				},
			],
		};

		if (into === "issue") {
			childPrefill = {
				teamId: issue.teamId,
				projectId: issue.projectId ?? "",
				title: documentText(said).slice(0, 200),
				description: source,
			};

			filingUnder = { id: issue.id, reference: issue.reference };
			addingChild = true;

			return;
		}

		startEditing("description");

		describing = {
			type: "doc",
			content: [...(describing.content ?? []), ...(source.content ?? [])],
		};
	}

	function resumeEditing() {
		if (!canEdit) return;

		editingField = "description";
	}

	function discard() {
		if (!issue) return;

		formData.update((current) => ({ ...current, title: issue.title }), { taint: false });

		describing = asDocument(issue.descriptionDoc);
		describedBase = describing;
		describedConflict = null;
		editingField = null;
		failure = null;
		describeSaver.rest();
	}

	function keepMine() {
		if (!issue) return;

		describedBase = asDocument(issue.descriptionDoc);
		editingVersion = issue.version;
		describedConflict = null;
		failure = null;
		describeSaver.rest();
		(document.getElementById("issue-edit-form") as HTMLFormElement | null)?.requestSubmit();
	}

	function takeTheirs() {
		if (!issue) return;

		describing = asDocument(issue.descriptionDoc);
		describedBase = describing;
		editingVersion = issue.version;
		describedConflict = null;
		failure = null;
		describeSaver.rest();
	}

	async function reopen() {
		if (!reopenState) return;

		await move(reopenState.id);
	}

	async function duplicate() {
		if (!issue) return;

		const source = issue;

		duplicateKey ||= crypto.randomUUID();

		await pending.once("duplicate", async () => {
			const release = showPending(`Duplicating ${source.reference}…`);

			const outcome = await attempt({
				run: () =>
					api.POST("/workspaces/{workspaceId}/issues", {
						params: { path: { workspaceId: data.workspace.id } },
						body: {
							teamId: source.teamId,
							title: `${source.title} (copy)`,
							idempotencyKey: duplicateKey,
							descriptionDoc: asDocument(source.descriptionDoc),
							priority: source.priority,
							labelIds: labels.map((label) => label.id),
							...(source.projectId ? { projectId: source.projectId } : {}),
						},
					}),
			}).finally(release);

			if (outcome.kind !== "done") {
				if (outcome.kind === "refused") duplicateKey = "";

				showFailure(`${source.reference} was not duplicated.`, {
					detail:
						outcome.kind === "unknown"
							? "Try again — it will not be created twice."
							: issueFailureMessage(readIssueFailure(outcome.problem)),
					action: "Try again",
					onaction: () => {
						if (issue?.id === source.id) void duplicate();
					},
				});

				return;
			}

			duplicateKey = "";

			const href = at(`/issues/${outcome.value.reference}`);

			showSuccess(`Duplicated as ${outcome.value.reference}.`, { href });

			if (issue?.id === source.id) await goto(href);
		});
	}

	function onPointerDown(event: PointerEvent) {
		if (editingField !== "description") return;

		const target = event.target as HTMLElement | null;

		if (target?.closest("[data-editing-region]")) return;

		stopEditing();
	}

	const shortcuts = useShortcuts();

	$effect(() => {
		if (!canEdit || editingField) return;

		return shortcuts.register("issue-edit", () => startEditing("description"));
	});

	$effect(() => {
		if (!canEdit || !cycling || editingField) return;

		return shortcuts.register("bulk-cycle", () => pickCycle(true));
	});

	let leaving = $state(false);

	onNavigate(() => {
		leaving = true;
	});
	afterNavigate(({ from }) => {
		leaving = false;
		if (!from?.params?.reference || !data.queue) expanded = false;
	});

	$effect(() => {
		if (!data.queue || leaving) return;
		return shortcuts.register("issue-size", togglePage);
	});

	$effect(() => {
		if (!canEdit || editingField || !ready || leaving) return;

		const states = ready.states;
		const released = [
			shortcuts.register("issue-status", () =>
				openPicker("Status", () =>
					railShown || docked ? (pickingStatus = true) : (stripStatus = true)
				)
			),
			shortcuts.register("issue-priority", () =>
				openPicker("Priority", () =>
					railShown || docked ? (pickingPriority = true) : (stripPriority = true)
				)
			),
			shortcuts.register("issue-assignee", () =>
				openPicker("Assignee", () =>
					railShown || docked ? (pickingAssignee = true) : (stripAssignee = true)
				)
			),
			shortcuts.register("issue-labels", () =>
				openPicker("Labels", () => (pickingLabels = true))
			),
			shortcuts.register("status-set", (binding) => {
				const state = states[statusIndexOf(binding)];

				if (state && state.id !== issue?.state.id) void move(state.id);
			}),
		];

		return () => released.forEach((release) => release());
	});

	$effect(() => {
		if (editingField || !neighbours || leaving) return;

		const { previous, next } = neighbours;

		return shortcuts.register("issue-step", (binding) => {
			const reference = binding === "j" ? next : previous;

			if (!reference) return;

			const beyond = neighboursIn(visitOrder, reference)?.[binding === "j" ? "next" : "previous"];

			void goto(stepHref(reference)).then(() => {
				if (beyond && issue?.reference === reference) void preloadData(stepHref(beyond));
			});
		});
	});

	$effect(() => {
		if (editingField || leaving) return;

		return shortcuts.register("issue-back", () => {
			if (overlayOpen()) return;
			if (expanded) {
				expanded = false;
				return;
			}

			void goto(backToList);
		});
	});

	function overlayOpen(): boolean {
		return Boolean(
			document.querySelector(
				'[role="dialog"], [role="alertdialog"], [role="menu"], [role="listbox"], [data-slot="popover-content"]'
			)
		);
	}

	async function openPicker(property: string, open: () => void) {
		showingDetails = true;
		await tick();

		const trigger = [...document.querySelectorAll<HTMLElement>(`[data-property="${property}"]`)].find(
			(element) => element.offsetParent !== null
		);

		trigger?.scrollIntoView({ block: "nearest" });
		trigger?.focus({ preventScroll: true });
		open();
	}

	function onKey(event: KeyboardEvent) {
		const target = event.target as HTMLElement | null;
		const typing = target?.tagName === "INPUT" || target?.tagName === "TEXTAREA";

		if ((event.metaKey || event.ctrlKey) && event.key === "Enter") {
			if (!editingField) return;

			event.preventDefault();
			(document.getElementById("issue-edit-form") as HTMLFormElement | null)?.requestSubmit();

			return;
		}

		if (event.key === "Escape") {
			if (editingField) {
				event.preventDefault();
				stopEditing();
			}

			return;
		}

	}
</script>

<svelte:window onkeydown={onKey} onpointerdown={onPointerDown} />

<svelte:head>
	<title>{issue ? `${issue.reference} · ${issue.title}` : "Issue"} · Norn</title>
</svelte:head>

<div class="issue-workspace" data-docked={docked} bind:clientWidth={workspaceWidth}>
	{#if data.queue}
		<IssueQueue
			scope={data}
			queue={data.queue}
			covered={workspaceWidth > 0 && workspaceWidth < splitWidth}
			current={page.params.reference ?? ""}
			{expanded}
		/>
		{#if docked}
			<a href={backToList} tabindex="-1" class="issue-shade" aria-label="Return to queue"></a>
		{/if}
	{/if}
	<div class="issue-detail @container/issue" bind:clientWidth={detailWidth}>
	<PageBar divided class="issue-toolbar">
		<Button variant="ghost" size="icon-touch" href={backToList} aria-label="Back to the list">
			<ChevronLeft aria-hidden="true" />
		</Button>

		<div class="issue-crumbs flex min-w-0 flex-1 items-center gap-1.5">
			<a
				href={backToList}
				class="relative text-md whitespace-nowrap text-ink-600 motion-control hover:text-ink-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring pointer-coarse:after:absolute pointer-coarse:after:-inset-3"
			>
				{data.queue?.from.split("?")[0] === at("/my-tasks") ? "My tasks" : "Issues"}
			</a>
			{#if issue}
				{#if issue.projectName && issue.projectSlug}
					<span class="hidden text-sm text-text-disabled @[600px]/issue:inline" aria-hidden="true">/</span>
					<a
						href={at(`/projects/${issue.projectSlug}`)}
						class="hidden min-w-0 items-center gap-1.25 text-sm whitespace-nowrap text-ink-600 motion-control hover:text-ink-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring @[600px]/issue:inline-flex"
					>
						<Target class="size-3.25 text-muted-foreground" aria-hidden="true" />
						<span class="truncate">{issue.projectName}</span>
					</a>
				{/if}
				<span class="text-sm text-text-disabled" aria-hidden="true">/</span>
				<span class="truncate text-sm font-semibold tabular-nums text-ink-900" title={issue.reference}>{issue.reference}</span>
				<Button
					variant="ghost"
					size="icon-xs"
					aria-label="Copy the identifier"
					onclick={() => copy(issue.reference, `Copied ${issue.reference}`)}
				>
					<Copy aria-hidden="true" />
				</Button>
			{/if}
		</div>

		{#if issue && neighbours}
			<span class="hidden tabular-nums text-xs text-muted-foreground @[600px]/issue:inline">
				{neighbours.position + 1} of {neighbours.total}
			</span>
			<div class="hidden gap-0.5 @[450px]/issue:flex">
				<Button
					variant="ghost"
					size="icon-touch"
					aria-label="Previous issue"
					disabled={!neighbours.previous}
					href={neighbours.previous ? stepHref(neighbours.previous) : undefined}
				>
					<ChevronUp aria-hidden="true" />
				</Button>
				<Button
					variant="ghost"
					size="icon-touch"
					aria-label="Next issue"
					disabled={!neighbours.next}
					href={neighbours.next ? stepHref(neighbours.next) : undefined}
				>
					<ChevronDown aria-hidden="true" />
				</Button>
			</div>
		{/if}

		{#if data.queue}
			<Button
				variant="ghost"
				size="icon-touch"
				aria-label={sizeLabel}
				aria-expanded={expanded}
				title={sizeLabel + "  ⇧ Enter"}
				data-editing-region
				onclick={togglePage}
			>
				{#if expanded}<Collapse />{:else}<Expand />{/if}
			</Button>
		{/if}

		{#if issue}
			{#if canEdit}
				<Button
					variant="ghost"
					size="sm"
					aria-label="Edit issue"
					disabled={Boolean(editingField)}
					onclick={() => startEditing("description")}
					class="hidden @[450px]/issue:inline-flex"
				>
					<Chisel name="edit" /> Edit
				</Button>
			{/if}
			<Button
				variant="ghost"
				size="icon-touch"
				aria-label={following ? "Stop following this issue" : "Follow this issue"}
				title={following ? "You follow this issue. Click to stop." : "Follow this issue"}
				aria-pressed={following}
				onclick={toggleFollow}
			>
				{#if following}
					<BellRing aria-hidden="true" />
				{:else}
					<BellOff aria-hidden="true" />
				{/if}
			</Button>

			<DropdownMenu.Root>
				<DropdownMenu.Trigger>
					{#snippet child({ props })}
						<Button {...props} variant="ghost" size="icon-touch" aria-label="More on this issue">
							<Chisel name="more" />
						</Button>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="end" class="w-53">
					<DropdownMenu.Item
						onSelect={() => copy(`${page.url.origin}${at(`/issues/${issue.reference}`)}`, `Copied a link to ${issue.reference}`)}
					>
						<Chisel name="link" />
						Copy link
					</DropdownMenu.Item>
					<DropdownMenu.Item onSelect={() => copy(issue.reference, `Copied ${issue.reference}`)}>
						<Hash aria-hidden="true" />
						Copy identifier
					</DropdownMenu.Item>
					{#if issue.description.trim()}
						<DropdownMenu.Item onSelect={() => (showingHistory = true)}>
							<Chisel name="history" />
							Description history
						</DropdownMenu.Item>
						<DropdownMenu.Separator />
					{/if}
					<DropdownMenu.Item onSelect={() => copy(issue.title, "Copied the title")}>
						<Type aria-hidden="true" />
						Copy title
					</DropdownMenu.Item>
					{#if canEdit}
						<DropdownMenu.Item disabled={copyingBranch} onSelect={() => void copyBranchName()}>
							<Chisel name="branch" />
							Copy branch name
						</DropdownMenu.Item>
						<DropdownMenu.Item
							disabled={pending.busy("automation")}
							onSelect={() => void setAutomation(!automationSuppressed)}
						>
							{#if automationSuppressed}
								<CirclePlay aria-hidden="true" />
								Resume git automation
							{:else}
								<CirclePause aria-hidden="true" />
								Pause git automation
							{/if}
						</DropdownMenu.Item>
						<DropdownMenu.Separator />
						<DropdownMenu.Item disabled={pending.busy("duplicate")} onSelect={() => void duplicate()}>
							<Copy aria-hidden="true" />
							Duplicate issue
						</DropdownMenu.Item>
						<DropdownMenu.Item onSelect={() => void openPicker("Parent", () => (parentPicking = true))}>
							<CornerDownLeft aria-hidden="true" />
							Convert to sub-issue
						</DropdownMenu.Item>
						<DropdownMenu.Separator />
						<DropdownMenu.Item onSelect={() => setStatus("archived")}>
							<Chisel name="archive" />
							Archive issue
						</DropdownMenu.Item>
						<DropdownMenu.Item
							variant="destructive"
							onSelect={() => setStatus("pending_deletion")}
						>
							<Chisel name="delete" />
							Delete issue
						</DropdownMenu.Item>
					{/if}
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		{/if}
	</PageBar>

	{#snippet banner(glyph: Snippet, line: string, detail: string, action?: Snippet)}
		<div
			class="flex min-h-8 flex-none flex-wrap items-center gap-2 border-b border-line-strong bg-paper-2 px-3.5 py-1.5"
		>
			{@render glyph()}
			<span class="text-sm text-ink-600">{line}</span>
			<Metadata size="label">{detail}</Metadata>
			<div class="flex-1"></div>
			{@render action?.()}
		</div>
	{/snippet}

	{#if issue && ready}
		{#if closedIssue && issue.status === "active"}
			{#snippet closedGlyph()}
				<StatusIcon category={issue.state.category} decorative />
			{/snippet}
			{#snippet reopenAction()}
				{#if canEdit && reopenState}
					<Button variant="ghost" size="sm" onclick={reopen}>Reopen</Button>
				{/if}
			{/snippet}
			{@render banner(
				closedGlyph,
				`${issue.state.name} since ${issue.completedAt ? onDate(issue.completedAt, data.workspace.timezone) : when(issue.stateEnteredAt)}`,
				"· reopening keeps the history",
				reopenAction
			)}
		{/if}

		{#if issue.status !== "active"}
			{#snippet archivedGlyph()}
				<Chisel name="archive" class="size-icon-row text-muted-foreground" aria-hidden="true" />
			{/snippet}
			{#snippet restoreAction()}
				{#if role !== "viewer"}
					<Button variant="ghost" size="sm" onclick={() => setStatus("active")}>
						Restore
					</Button>
				{/if}
			{/snippet}
			{@render banner(
				archivedGlyph,
				issue.status === "archived"
					? `Archived ${issue.archivedAt ? onDate(issue.archivedAt, data.workspace.timezone) : ""}.`
					: "This issue is on its way out.",
				issue.status === "archived"
					? "Archived issues are read-only."
					: "It is removed for good after 30 days.",
				restoreAction
			)}
		{/if}

		{#if role === "viewer"}
			{#snippet readOnlyGlyph()}
				<Info class="size-icon-row text-muted-foreground" aria-hidden="true" />
			{/snippet}
			{@render banner(
				readOnlyGlyph,
				`You have read access to ${issue.teamKey}.`,
				"Properties, comments and attachments are locked."
			)}
		{/if}

		{#if issue.blocked}
			{#snippet blockedGlyph()}
				<Chisel name="link" class="size-icon-row text-muted-foreground" aria-hidden="true" />
			{/snippet}
			{@render banner(
				blockedGlyph,
				"Something this issue is blocked by is still open.",
				"It cannot be started until that clears."
			)}
		{/if}
	{/if}

	{#if detail.kind === "loading"}
		<div class="flex min-h-0 flex-1" style="--properties-width: {panels.width('properties')}px">
			<div class="min-w-0 flex-1 px-8 py-6">
				<div class="mx-auto flex max-w-192 flex-col gap-3.5" aria-busy="true">
					<h1 class="sr-only">Loading issue</h1>
					<Skeleton as="span" class="h-6 w-3/5" />
					<Skeleton as="span" class="h-3 w-1/3" />
					<span class="my-1.5 h-px bg-line-subtle"></span>
					{#each ["w-full", "w-11/12", "w-3/4", "w-1/2"] as width (width)}
						<Skeleton as="span" class="h-3 {width}" />
					{/each}
				</div>
			</div>
			<aside
				class={cn(
					"hidden w-(--properties-width) flex-none flex-col gap-3 border-l border-line-default p-3.5",
					!panels.collapsed("properties") && "@[760px]/issue:flex"
				)}
			>
				{#each [1, 2, 3, 4, 5, 6] as row (row)}
					<span class="flex items-center gap-2.5">
						<Skeleton as="span" class="h-2.5 w-15" />
						<Skeleton as="span" class="h-3 flex-1" />
					</span>
				{/each}
			</aside>
		</div>
	{:else if detail.kind === "not_found"}
		<div class="flex flex-1 items-center justify-center p-10">
			<div class="flex max-w-95 flex-col items-center gap-2.5 text-center">
				<CircleX class="size-4 text-muted-foreground" aria-hidden="true" />
				<Heading as="h1" size="label">{page.params.reference} is unavailable</Heading>
				<SupportingText size="body">
					The issue may have been deleted, or you may need access to its team.
				</SupportingText>
				<div class="mt-1 flex gap-2">
					<Button size="sm" href={backToList}>Back to issues</Button>
				</div>
			</div>
		</div>
	{:else if detail.kind === "unavailable" || !issue || !ready}
		<div class="flex flex-1 items-start justify-center p-10">
			<h1 class="sr-only">Issue details</h1>
			<LoadFailure resource="this issue" retry />
		</div>
	{:else}
		<div
			class="relative flex min-h-0 flex-1 flex-col overflow-y-auto @[760px]/issue:flex-row @[760px]/issue:overflow-hidden"
			style="--properties-width: {panels.width('properties')}px"
		>
			{#if panels.collapsed("properties")}
				<PanelRestore
					side="trailing"
					label="Show the issue properties"
					onrestore={() => panels.restore("properties")}
					class="hidden @[760px]/issue:flex"
				/>
			{/if}

			{#snippet projectFields()}
				<IssueField label="Labels" control={canEdit ? labelControl : undefined}>
					{#snippet glyph()}
						<Tags class="size-icon-row text-muted-foreground" aria-hidden="true" />
					{/snippet}
					{#snippet value()}
						{#if labels.length > 0}
							<LabelChips {labels} place="field" />
						{:else}
							<Metadata>None</Metadata>
						{/if}
					{/snippet}
				</IssueField>

				{#snippet labelControl()}
					<LabelPicker
						workspaceId={data.workspace.id}
						labels={knownLabels}
						chosen={labels}
						teamId={issue.teamId}
						place="field"
						bind:open={pickingLabels}
						canCreate={canCreateLabels(role)}
						onchange={changeLabels}
						oncreated={(label) => (createdLabels = [...createdLabels, label])}
					/>
				{/snippet}

				<IssueField
					label="Project"
					valueText={issue.projectName || "No project"}
					placeholder="Move to project…"
					editable={canEdit}
					empty="No projects in this workspace yet"
					options={[
						{ value: "", label: "No project", checked: !issue.projectId },
						...choiceOptions(
							projects,
							issue.projectId
								? { value: issue.projectId, label: issue.projectName ?? "This project", checked: true }
								: null,
							(project) => ({
								value: project.id,
								label: project.name,
								checked: project.id === issue.projectId,
							})
						),
					]}
					bind:open={() => pickingProject, pickProject}
					onpick={setProject}
				>
					{#snippet glyph()}
						<Target class="size-icon-row text-muted-foreground" aria-hidden="true" />
					{/snippet}
					{#snippet value()}
						<span
							class="min-w-0 flex-1 truncate {issue.projectName ? '' : 'text-muted-foreground'}"
						>
							{issue.projectName || "No project"}
						</span>
					{/snippet}
				</IssueField>
			{/snippet}

			{#snippet dueField()}
				<div class="relative flex min-h-7 items-center gap-1.5">
					<span
						class="w-19.5 flex-none caption text-muted-foreground"
					>
						Due
					</span>
					{#if canEdit}
						<Popover.Root bind:open={pickingDue}>
							<Popover.Trigger>
								{#snippet child({ props })}
									<Button
										{...props}
										aria-label="Due date: change"
										variant="row"
										size="field"
									>
										<Chisel name="due-date" class="size-icon-row text-muted-foreground" aria-hidden="true" />
										<span
											class="truncate {issue.dueOn
												? !done && overdue(issue.dueOn, data.now, data.workspace.timezone)
													? 'text-priority-urgent'
													: 'text-ink-900'
												: 'text-muted-foreground'}"
										>
											{issue.dueOn
												? dueValue(issue.dueOn, data.now, data.workspace.timezone, done)
												: "No due date"}
										</span>
									</Button>
								{/snippet}
							</Popover.Trigger>
							<Popover.Content align="start" class="w-auto p-0">
								<Calendar
									type="single"
									value={due}
									onValueChange={(picked) => {
										pickingDue = false;
										setDue(picked ? picked.toString() : "");
									}}
								/>
								{#if issue.dueOn}
									<div class="border-t border-line-subtle p-1.5">
										<Button
											variant="ghost"
											size="sm"
											class="w-full"
											onclick={() => {
												pickingDue = false;
												setDue("");
											}}
										>
											Clear the due date
										</Button>
									</div>
								{/if}
							</Popover.Content>
						</Popover.Root>
					{:else}
						<span class="flex min-h-6 min-w-0 flex-1 items-center gap-1.75 text-md">
							<Chisel name="due-date" class="size-icon-row text-muted-foreground" aria-hidden="true" />
							<span class="truncate {issue.dueOn ? 'text-ink-900' : 'text-muted-foreground'}">
								{issue.dueOn
									? dueValue(issue.dueOn, data.now, data.workspace.timezone, done)
									: "No due date"}
							</span>
						</span>
					{/if}
				</div>
			{/snippet}

			{#snippet coreFields()}
				<IssueField
					label="Status"
					valueText={issue.state.name}
					placeholder="Set status…"
					editable={canEdit}
					bind:open={pickingStatus}
					options={statusOptions}
					onpick={move}
					mark={statusMark}
				>
					{#snippet glyph()}
						<StatusIcon category={issue.state.category} decorative />
					{/snippet}
					{#snippet value()}
						<span class="min-w-0 flex-1 truncate">{issue.state.name}</span>
					{/snippet}
				</IssueField>

				<IssueField label="Priority" control={canEdit ? priorityControl : undefined}>
					{#snippet glyph()}
						<PriorityIcon priority={issue.priority} />
					{/snippet}
					{#snippet value()}
						<span class="min-w-0 flex-1 truncate">{priorityLabel(issue.priority)}</span>
					{/snippet}
				</IssueField>

				{#snippet priorityControl()}
					<PriorityPicker
						chosen={issue.priority}
						place="field"
						bind:open={pickingPriority}
						onchange={(priority) => setPriority(priority)}
					/>
				{/snippet}

				<IssueField
					label="Assignee"
					valueText={assigneeName || "Unassigned"}
					placeholder="Assign to…"
					editable={canEdit}
					bind:open={pickingAssignee}
					options={assigneeOptions}
					onpick={setAssignee}
					mark={assigneeMark}
				>
					{#snippet glyph()}
						{#if assigneeName}
							<PersonAvatar
								accountId={issue?.assigneeAccountId ?? ""}
								name={assigneeName}
								size="xs"
							/>
						{:else}
							<UserRound class="size-icon-row text-muted-foreground" aria-hidden="true" />
						{/if}
					{/snippet}
					{#snippet value()}
						<span
							class="min-w-0 flex-1 truncate {assigneeName ? '' : 'text-muted-foreground'}"
						>
							{assigneeName || "Unassigned"}
						</span>
					{/snippet}
				</IssueField>
			{/snippet}

			<div class="issue-paper contents @[760px]/issue:relative @[760px]/issue:block @[760px]/issue:min-w-0 @[760px]/issue:flex-1 @[760px]/issue:overflow-auto">
				<div class="order-1 mx-auto flex w-full max-w-186 flex-col gap-5 px-5 pt-5 pb-6 @[760px]/issue:px-8 @[760px]/issue:pt-10">
					{#if labelFailure}
						<Notice variant="destructive" title="Couldn’t update labels">
							{labelFailureMessage(labelFailure)}
						</Notice>
					{/if}

					{#if delegationFailure}
						<Notice variant="destructive" title="Couldn’t update the assignment">
							{delegationFailureMessage(delegationFailure)}
						</Notice>
					{/if}

					{#if failure}
						<Alert.Root
							{@attach (alert) => alert.scrollIntoView({ block: "nearest" })}
							variant={failure.kind === "labels_out_of_scope" ? "default" : "destructive"}
						>
							<CircleX aria-hidden="true" />
							<Alert.Title>
								{failure.kind === "stale"
									? "Someone got there first"
									: failure.kind === "labels_out_of_scope"
										? "This move drops labels"
										: failure.kind === "children_open"
											? "Work beneath this is unfinished"
											: failure.kind === "uncertain"
												? "That may not have saved"
												: "Couldn’t update the issue"}
							</Alert.Title>
							<Alert.Description>
								{issueFailureMessage(failure)}
								{#if failure.kind === "labels_out_of_scope" && pendingTeamId}
									<span class="mt-2 block">
										<Button
											variant="secondary"
											size="sm"
											loading={pending.busy("team")}
											onclick={() => moveToTeam(pendingTeamId, true)}
										>
											Move anyway
										</Button>
									</span>
								{/if}
								{#if failure.kind === "children_open" && pendingStateId}
									<span class="mt-2 block">
										<Button
											variant="secondary"
											size="sm"
											onclick={completeAnyway}
										>
											Finish it anyway
										</Button>
									</span>
								{/if}
							</Alert.Description>
						</Alert.Root>
					{/if}

					<form
						id="issue-edit-form"
						method="POST"
						use:enhance
						class="flex flex-col gap-2.25"
					>
						{#if issue.parentReference}
							<Button
								variant="chip"
								size="chip"
								href={at(`/issues/${issue.parentReference}`)}
								class="w-max max-w-full"
							>
								<CornerDownLeft aria-hidden="true" />
								<Metadata format="code">{issue.parentReference}</Metadata>
								<span class="truncate">Parent issue</span>
							</Button>
						{/if}

						{#if editingField === "title"}
							<div class="flex flex-col gap-2.5">
								<Form.Field {form} name="title">
									<Form.Control>
										{#snippet children({ props })}
											<Form.Label class="sr-only">Title</Form.Label>
											<Input
												{...props}
												bind:ref={titleField}
												bind:value={$formData.title}
												disabled={$submitting}
												variant="heading"
											/>
										{/snippet}
									</Form.Control>
									<Form.FieldErrors />
								</Form.Field>
								<div class="flex items-center gap-2">
									<Button type="submit" size="sm" disabled={$submitting}>
										{$submitting ? "Saving" : "Save title"}
									</Button>
									<Button
										type="button"
										variant="ghost"
										size="sm"
										disabled={$submitting}
										onclick={discard}
									>
										Cancel
									</Button>
									<span class="flex items-center gap-1.5 text-xs text-muted-foreground">
										<Kbd keys="⌘ ↵" /> save
									</span>
								</div>
							</div>
						{:else}
							<div class="flex items-start gap-1">
								<Heading as="h1" size="page" class="min-w-0 wrap-anywhere">
									<Button
										variant="editable"
										size="content"
										disabled={!canEdit}
										onclick={() => startEditing("title")}
										title={canEdit ? "Click to rename" : ""}
									>
										{issue.title}
									</Button>
								</Heading>
								<Button
									variant="ghost"
									size="icon-xs"
									aria-label="Copy the title"
									class="mt-1.25"
									onclick={() => copy(issue.title, "Copied the title")}
								>
									<Copy aria-hidden="true" />
								</Button>
							</div>
						{/if}

						<ActionGroup>
							<PersonAvatar
								accountId={issue?.createdByAccountId ?? ""}
								name={reporter}
								size="xs"
							/>
							<Metadata size="label">{reporter} opened this</Metadata>
							<Metadata format="number">
								<time datetime={issue.createdAt} title={when(issue.createdAt)}>
									{onDate(issue.createdAt, data.workspace.timezone)}
								</time>
							</Metadata>
							{#if lastActivity && lastActivity !== issue.createdAt}
								<span class="text-text-disabled" aria-hidden="true">·</span>
								<Metadata format="number">
									updated <time datetime={lastActivity}>{when(lastActivity)}</time>
								</Metadata>
							{/if}
							{#if commentTotal > 0}
								<span class="text-text-disabled" aria-hidden="true">·</span>
								<Metadata format="number">
									{commentTotal}
									{commentTotal === 1 ? "comment" : "comments"}
								</Metadata>
							{/if}
						</ActionGroup>

						{#if docked}
							<div class="flex flex-col gap-0.5 py-1">
								{@render coreFields()}
								{@render dueField()}
								{@render projectFields()}
							</div>
						{:else}
						<div
							class={cn(
								"mt-1 flex flex-wrap items-center gap-1.5",
								!panels.collapsed("properties") && "@[760px]/issue:hidden"
							)}
						>
							{#if canEdit}
								<PropertyPicker
									options={statusOptions}
									placeholder="Set status…"
									bind:open={stripStatus}
									onpick={move}
									mark={statusMark}
								>
									{#snippet trigger(props)}
										<Button
											{...props}
											variant="property"
											size="property"
											aria-label="Status: {issue.state.name}"
											data-property="Status"
										>
											<StatusIcon category={issue.state.category} decorative />
											{issue.state.name}
										</Button>
									{/snippet}
								</PropertyPicker>
								<PriorityPicker
									chosen={issue.priority}
									place="dialog"
									bind:open={stripPriority}
									onchange={(priority) => setPriority(priority)}
								/>
								<PropertyPicker
									options={assigneeOptions}
									placeholder="Assign to…"
									mark={assigneeMark}
									bind:open={stripAssignee}
									onpick={setAssignee}
								>
									{#snippet trigger(props)}
										<Button
											{...props}
											variant="property"
											size="property"
											aria-label="Assignee: {assigneeName || 'Unassigned'}"
											data-property="Assignee"
										>
											{#if assigneeName}
												<PersonAvatar
													accountId={issue.assigneeAccountId ?? ""}
													name={assigneeName}
													size="xs"
												/>
												{assigneeName}
											{:else}
												<UserRound aria-hidden="true" />
												Unassigned
											{/if}
										</Button>
									{/snippet}
								</PropertyPicker>
							{:else}
								<span class="inline-flex items-center gap-1.5 text-sm text-ink-900">
									<StatusIcon category={issue.state.category} decorative />
									{issue.state.name}
								</span>
								<span class="inline-flex items-center gap-1.5 text-sm text-ink-900">
									<PriorityIcon priority={issue.priority} />
									{priorityLabel(issue.priority)}
								</span>
								<span class="inline-flex items-center gap-1.5 text-sm text-ink-900">
									{assigneeName || "Unassigned"}
								</span>
							{/if}
						</div>

						{/if}

						<div class="mt-3 flex flex-col gap-2">
							<Heading size="label">Description</Heading>

							{#if editingField === "description"}
								<div data-editing-region class="flex flex-col gap-3">
									<Form.Field {form} name="description">
										<Form.Control>
											{#snippet children({ props })}
												<Form.Label class="sr-only">Description</Form.Label>
												<div class="rounded-md border border-line-strong bg-paper-0 px-3 py-1.5 motion-control focus-within:border-ring">
													<Editor
														{...props}
														bind:this={descriptionEditor}
														bind:document={describing}
														workspaceId={data.workspace.id}
														workspace={data.workspace.slug}
														disabled={$submitting}
														autofocus
														onfiles={(files) => begin("body", files)}
														onmetaenter={() => {
															(
																window.document.getElementById(
																	"issue-edit-form"
																) as HTMLFormElement | null
															)?.requestSubmit();

															return true;
														}}
														onsubissue={breakOut}
														placeholder="Describe the issue…"
														minHeight="min-h-47"
														label="Description"
													/>
												</div>
											{/snippet}
										</Form.Control>
										<Form.FieldErrors />
									</Form.Field>

									<UploadList
										uploads={attachmentPreview?.bodyUploads ?? bodyUploads}
										oncancel={cancelUpload}
										onretry={(taskId) => retryUpload("body", taskId)}
										ondismiss={(taskId) => dismissUpload("body", taskId)}
									/>

									{#if describedConflict}
										<EditConflict
											mine={describedConflict.mine}
											theirs={describedConflict.theirs}
											workspaceId={data.workspace.id}
											workspace={data.workspace.slug}
											summary="Somebody saved a different description while you were writing. Neither has been thrown away."
											mineLabel="The description you wrote"
											theirsLabel="The description that was saved"
											busy={$submitting}
											onkeep={keepMine}
											ontake={takeTheirs}
										/>
									{/if}

									<ActionGroup>
										<Button type="submit" size="sm" disabled={$submitting}>
											{$submitting ? "Saving" : "Save description"}
										</Button>
										<Button
											type="button"
											variant="ghost"
											size="sm"
											disabled={$submitting}
											onclick={discard}
										>
											Cancel
										</Button>
										<span class="flex items-center gap-1.5 text-xs text-muted-foreground">
											<Kbd keys="⌘ ↵" /> save
										</span>
										<span class="flex-1"></span>
										<SaveStatus standing={describeSaver.state} onretry={() => void describeSaver.flush()} />
									</ActionGroup>
								</div>
							{:else if issue.description.trim() || unsaved}
								{#if unsaved}
									<div
										class="mb-2 flex flex-wrap items-center gap-2 rounded-md border border-line-strong px-2.5 py-1.75"
									>
										<span class="min-w-0 flex-1 text-sm text-ink-900">
											You have unsaved changes to this description.
										</span>
										<Button variant="secondary" size="sm" onclick={resumeEditing}>
											Keep writing
										</Button>
										<Button variant="ghost" size="sm" onclick={discard}>Discard</Button>
									</div>
								{/if}
								<Button
									disabled={!canEdit}
									title={canEdit ? "Edit the description" : undefined}
									onclick={() => startEditing("description")}
									variant="editable"
									size="content"
								>
									<Markdown source={issue.description} />
								</Button>
							{:else}
								<Button
									disabled={!canEdit}
									title={canEdit ? "Edit the description" : undefined}
									onclick={() => startEditing("description")}
									variant="editable"
									size="content"
								>
									<Metadata size="body">{canEdit ? "Add a description" : "No description."}</Metadata>
								</Button>
							{/if}
						</div>
					</form>

					{#if canEdit && (!showChildren || !showLinks || !showAttachments)}
						<div class="-mt-3 -ml-2 flex flex-wrap items-center gap-1">
							{#if !showChildren}
								<Button variant="ghost" size="sm" onclick={addSubIssue}>
									<Chisel name="add" />
									Sub-issue
								</Button>
							{/if}
							{#if !showLinks}
								<Button
									variant="ghost"
									size="sm"
									onclick={() => (linking = true)}
								>
									<Chisel name="link" />
									Link an issue
								</Button>
							{/if}
							{#if !showAttachments}
								<span data-editing-region class="contents">
									<AttachmentPicker
										label="Attach a file"
										onfiles={(files) => begin("body", files)}
									/>
								</span>
							{/if}
						</div>
					{/if}

					{#if changed.length > 0}
						<section class="flex min-w-0 flex-col gap-1.5">
							<div class="flex items-center gap-2.5">
								<h2 class="min-w-0 flex-1">
									<Eyebrow rule class="text-ink-600">What changed</Eyebrow>
								</h2>
							</div>
							<p class="font-mono text-xs text-muted-foreground">
								{changeStatLine(changeTotals(changed))}
							</p>
							<ul class="flex min-w-0 flex-col">
								{#each changed as change (change.repository)}
									<RepoChange
										execution={runs.find((run) => run.id === change.executionId)}
										{change}
										links={codeLinks}
										download={`/v1/workspaces/${data.workspace.id}/executions/${change.executionId}/artifacts/${change.diffArtifactId}/content`}
										review={workspacePath(data.workspace.slug, `/executions/${change.executionId}/review`)}
									/>
								{/each}
							</ul>
						</section>
					{/if}

					{#if runs.length > 0}
						<section class="flex min-w-0 flex-col gap-1.5">
							<div class="flex items-center gap-2.5">
								<h2 class="min-w-0 flex-1">
									<Eyebrow rule class="text-ink-600">Runs</Eyebrow>
								</h2>
							</div>
							<ul class="flex min-w-0 flex-col">
								{#each runs as run (run.id)}
									<li class="min-w-0">
										<RunRow
											execution={run}
											href={workspacePath(data.workspace.slug, `/executions/${run.id}`)}
											timezone={data.workspace.timezone}
										/>
									</li>
								{/each}
							</ul>
						</section>
					{/if}

					{#if questions.length > 0}
						<section class="flex min-w-0 flex-col gap-1.5">
							<div class="flex items-center gap-2.5">
								<h2 class="min-w-0 flex-1">
									<Eyebrow rule class="text-ink-600">Questions</Eyebrow>
								</h2>
							</div>
							<QuestionList
								{questions}
								timezone={data.workspace.timezone}
								canAnswer={right.canDecide}
								refusal={waitingOnLine(right)}
								onanswer={answerQuestion}
								ondismiss={dismissQuestion}
							/>
						</section>
					{/if}

					<CriteriaPanel
						panel={ready.criteria}
						{canEdit}
						{when}
						onfile={fileEvidence}
						onforget={forgetEvidence}
					/>

					{#if showChildren}
						<section class="flex flex-col gap-1.5">
							<div class="flex items-center gap-2.5">
								<h2 class="min-w-0 flex-1">
									<Eyebrow rule class="text-ink-600">
										Sub-issues
									</Eyebrow>
								</h2>
								{#if ready.children.length > 0}
									<span class="inline-flex items-center gap-1.75">
										<Metadata format="number">
											{ready.childProgress.complete}/{totalIssues(ready.childProgress)}
										</Metadata>
										<ProgressBar progress={ready.childProgress} label={false} class="w-14" />
									</span>
								{/if}
								{#if canEdit}
									<Button
										variant="ghost"
										size="icon-xs"
										aria-label="Add a sub-issue"
										onclick={addSubIssue}
									>
										<Chisel name="add" />
									</Button>
								{/if}
							</div>
							<IssueChildren
								children={ready.children}
								{at}
								states={canEdit ? ready.states : []}
								now={data.now}
								timezone={data.workspace.timezone}
								nameOf={nameOf}
								onstate={moveChild}
							/>
						</section>
					{/if}

					{#if showLinks}
						<section class="flex flex-col gap-1.5">
							<div class="flex items-center gap-2.5">
								<h2 class="min-w-0 flex-1">
									<Eyebrow rule class="text-ink-600">
										Links
									</Eyebrow>
								</h2>
								{#if ready.relations.length === 0}
									<Button variant="ghost" size="sm" onclick={() => (linking = false)}>
										Cancel
									</Button>
								{/if}
							</div>
							<IssueRelations
								{issue}
								groups={ready.relations}
								workspaceId={data.workspace.id}
								{at}
								editable={canEdit}
								adding={pending.busy("relation")}
								onadd={addRelation}
								onremove={removeRelation}
							/>
						</section>
					{/if}

					{#if showDocs}
						<section class="flex flex-col gap-1.5">
							<h2>
								<Eyebrow rule class="text-ink-600">Docs</Eyebrow>
							</h2>
							<LinkedDocs docs={ready.docs} workspace={data.workspace.slug} projects={entriesOf(projects)} />
						</section>
					{/if}

					{#if showAttachments}
						<section class="flex flex-col gap-1.5">
							<div class="flex items-center gap-2.5">
								<h2 class="min-w-0 flex-1">
									<Eyebrow rule class="text-ink-600">
										Attachments
									</Eyebrow>
								</h2>
								{#if canEdit}
									<span data-editing-region class="contents">
										<AttachmentPicker
											label="Attach"
											onfiles={(files) => begin("body", files)}
										/>
									</span>
								{/if}
							</div>

							{#if attachmentFailure}
								<Notice variant="destructive" title="Couldn’t update attachments">
									{attachmentFailureMessage(attachmentFailure)}
								</Notice>
							{/if}

							<AttachmentList
								panel={attachments}
								working={!canEdit}
								onremove={removeAttachment}
							/>

							{#if editingField !== "description"}
								<UploadList
									uploads={attachmentPreview?.bodyUploads ?? bodyUploads}
									oncancel={cancelUpload}
									onretry={(taskId) => retryUpload("body", taskId)}
									ondismiss={(taskId) => dismissUpload("body", taskId)}
								/>
							{/if}
						</section>
					{/if}

					{#if showCodeLinks}
						<section class="flex flex-col gap-0.5">
							<div class="mb-1.5 flex items-center gap-2.5">
								<h2 class="min-w-0 flex-1">
									<Eyebrow rule class="text-ink-600">
										Linked changes
									</Eyebrow>
								</h2>
							</div>

							{#if codeLinkFailure}
								<Notice variant="destructive" title="Couldn’t update the code link">
									{codeFailureMessage(codeLinkFailure)}
								</Notice>
							{/if}

							<CodeLinkPanel
								links={codeLinks}
								busy={false}
								onunlink={canEdit ? unlinkCode : undefined}
							/>

							{#if shipping.releases.length > 0 || shipping.deployments.length > 0}
								<div class="flex flex-col gap-1 pt-1">
									{#if shipping.releases.length > 0}
										<p class="text-sm text-ink-900">
											Shipped in
											{#each shipping.releases as release, index (release.id)}{#if index > 0}, {/if}{#if release.url}<a
													href={release.url}
													target="_blank"
													rel="noreferrer"
													class="underline underline-offset-2">{releaseLabel(release)}</a
												>{:else}{releaseLabel(release)}{/if}{/each}
										</p>
									{/if}
									{#if shipping.deployments.length > 0}
										<ul class="flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-muted-foreground">
											{#each shipping.deployments as deployment (deployment.id)}
												<li class:text-success={deployment.state === "succeeded"}
													class:text-destructive={deployment.state === "failed"}>
													{deploymentLabel(deployment)}
												</li>
											{/each}
										</ul>
									{/if}
								</div>
							{/if}

							{#if mirrorConflicts.length > 0}
								<div class="flex flex-col gap-2 rounded-md border border-warning/40 p-3">
									<p class="text-sm text-ink-900">
										An edit here and one on the platform landed together. Whichever moved last was
										kept; the other is below so nothing is lost.
									</p>
									{#each mirrorConflicts as conflict (conflict.id)}
										<div class="flex flex-col gap-0.5">
											<SupportingText size="caption">
												{conflict.field} · {conflictSummary(conflict)}
											</SupportingText>
											<pre class="overflow-x-auto rounded-sm bg-muted p-2 text-xs whitespace-pre-wrap text-ink-900">{conflict.discarded}</pre>
										</div>
									{/each}
								</div>
							{/if}

							{#if branchName && !branchCopied}
								<p class="pt-1 font-mono text-xs break-all text-ink-700 select-all">{branchName}</p>
							{/if}

							{#if automationSuppressed}
								<div class="flex flex-wrap items-center gap-2 pt-1">
									<p class="min-w-0 flex-1 text-xs text-muted-foreground text-pretty">
										Git automation is paused. Source control still records what happens to the code
										here; it just does not move this issue.
									</p>
									{#if canEdit}
										<Button
											variant="ghost"
											size="sm"
											disabled={pending.busy("automation")}
											onclick={() => setAutomation(false)}
										>
											Resume
										</Button>
									{/if}
								</div>
							{/if}
						</section>
					{/if}
				</div>

				<div
					class="order-3 mx-auto w-full max-w-186 px-5 pt-6 pb-[calc(--spacing(16)+env(safe-area-inset-bottom))] @[760px]/issue:px-8 @[760px]/issue:pt-0"
				>
					<section class="flex flex-col gap-0.5">
						<div class="mb-1.5 flex items-center gap-2.5">
							<h2 class="min-w-0 flex-1">
								<Eyebrow rule class="text-ink-600">
									Activity
								</Eyebrow>
							</h2>
							{#if commentTotal > 0}
								<div class="inline-flex gap-0.5 rounded-sm border border-line-default p-0.5">
									{#each [{ key: "all", label: "All" }, { key: "comments", label: "Comments" }] as choice (choice.key)}
										<Button
											aria-pressed={shown === choice.key}
											onclick={() => (shown = choice.key as "all" | "comments")}
											variant="filter"
											size="filter"
										>
											{choice.label}
										</Button>
									{/each}
								</div>
							{/if}
						</div>

						<CommentThreadView
							{thread}
							events={shown === "all" || commentTotal === 0 ? events : []}
							uploads={shownCommentUploads}
							onfiles={(files) => begin("comment", files)}
							oncancelupload={cancelUpload}
							onretryupload={(taskId) => retryUpload("comment", taskId)}
							ondismissupload={(taskId) => dismissUpload("comment", taskId)}
							workspaceId={data.workspace.id}
							workspace={data.workspace.slug}
							accountId={data.member.id}
							{when}
							{canEdit}
							lockedLine={issue.status === "archived"
								? "Archived issues cannot be commented on. Restore it first."
								: `You have read access to ${issue.teamKey}. Ask an admin to comment.`}
							working={Boolean(commentPreview?.working)}
							{loadingEarlier}
							failure={commentFailure ?? commentPreview?.failure ?? null}
							unreachable={commentPreview?.unreachable ?? unreachable}
							onpost={comment}
							onedit={editComment}
							onremove={removeComment}
							onreact={react}
							onmore={loadEarlier}
							onpromote={canEdit ? promote : undefined}
						/>
					</section>
				</div>
			</div>

			{#snippet assigneeMark(option: PickerOption)}
				{#if option.value}
					<PersonAvatar accountId={option.value} name={option.label} size="xs" />
				{:else}
					<UnassignedAvatar />
				{/if}
			{/snippet}

			{#snippet statusMark(option: PickerOption)}
				{@const state = ready.states.find((each) => each.id === option.value)}
				{#if state}
					<StatusIcon category={state.category} decorative />
				{/if}
			{/snippet}

			<aside
				id="issue-properties"
				aria-label="Issue properties"
				class={cn(
					"relative order-2 w-full flex-none border-y border-line-default px-5 py-2 @[760px]/issue:w-(--properties-width) @[760px]/issue:overflow-auto @[760px]/issue:border-y-0 @[760px]/issue:border-l @[760px]/issue:pt-5 @[760px]/issue:pb-6",
					panels.collapsed("properties") && "@[760px]/issue:hidden"
				)}
			>
				<ResizeHandle
					side="trailing"
					width={panels.width("properties")}
					minimum={properties.minimum}
					maximum={properties.maximum}
					label="Issue properties width"
					onresize={(width, room) => panels.resize("properties", width, room)}
					oncollapse={() => panels.collapse("properties")}
					class="hidden @[760px]/issue:flex"
				/>

				<Heading class="mb-3 hidden @[760px]/issue:block" size="label">Properties</Heading>

				<Button
					aria-expanded={showingDetails}
					aria-controls="issue-property-list"
					onclick={() => (showingDetails = !showingDetails)}
					variant="row"
					size="option"
					class="@[760px]/issue:hidden"
				>
					<ChevronRight
						class="size-icon-row flex-none text-muted-foreground motion-control {showingDetails
							? 'rotate-90'
							: ''}"
						aria-hidden="true"
					/>
					<span class="text-md font-medium text-ink-900">Details</span>
					<span class="min-w-0 truncate text-sm text-muted-foreground">
						{docked ? "Delegation, team and more" : "Labels, project, due date and more"}
					</span>
				</Button>

				<div
					id="issue-property-list"
					class={cn("flex flex-col gap-0.75 pb-4 @[760px]/issue:flex @[760px]/issue:pb-0", !showingDetails && "hidden")}
				>
					{#if !docked}
						<div class="hidden @[760px]/issue:contents">
							{@render coreFields()}
						</div>
					{/if}

					<DelegationField
						panel={delegation}
						editable={canEdit}
						{assigned}
						working={pending.busy("delegation") || Boolean(delegationPreview?.working)}
						timezone={data.workspace.timezone}
						ondelegate={() => (delegating = true)}
						onrecall={recall}
					/>

					{#if !docked}
						{@render projectFields()}
					{/if}

					{#if cycling}
						<IssueField
							label="Cycle"
							valueText={issue.cycleNumber ? `Cycle ${issue.cycleNumber}` : "No cycle"}
							placeholder="Move to cycle…"
							editable={canEdit}
							bind:open={() => pickingCycle, pickCycle}
							options={[
								{ value: "", label: "No cycle", checked: !issue.cycleId },
								...choiceOptions(
									cycles,
									issue.cycleId
										? { value: issue.cycleId, label: `Cycle ${issue.cycleNumber}`, checked: true }
										: null,
									(cycle) => ({
										value: cycle.id,
										label: `${cycle.name} · ${cycleWindow(cycle.startsOn, cycle.endsOn)}`,
										checked: cycle.id === issue.cycleId,
									})
								),
							]}
							onpick={setCycle}
						>
							{#snippet glyph()}
								<Layers class="size-icon-row text-muted-foreground" aria-hidden="true" />
							{/snippet}
							{#snippet value()}
								<span
									class="min-w-0 flex-1 truncate {issue.cycleNumber ? '' : 'text-muted-foreground'}"
								>
									{issue.cycleNumber ? `Cycle ${issue.cycleNumber}` : "No cycle"}
								</span>
							{/snippet}
						</IssueField>
					{/if}

					{#if !docked}
						{@render dueField()}
					{/if}

					<IssueField
						label="Estimate"
						valueText={issue.estimate
							? `${issue.estimate} ${issue.estimate === 1 ? "point" : "points"}`
							: "No estimate"}
						placeholder="Set an estimate…"
						editable={canEdit}
						options={[
							{ value: "", label: "No estimate", checked: !issue.estimate },
							...[1, 2, 3, 5, 8].map((points) => ({
								value: String(points),
								label: `${points} ${points === 1 ? "point" : "points"}`,
								checked: issue.estimate === points,
							})),
						]}
						onpick={setEstimate}
					>
						{#snippet glyph()}
							<Gauge class="size-icon-row text-muted-foreground" aria-hidden="true" />
						{/snippet}
						{#snippet value()}
							<span class="min-w-0 flex-1 truncate {issue.estimate ? '' : 'text-muted-foreground'}">
								{issue.estimate
									? `${issue.estimate} ${issue.estimate === 1 ? "point" : "points"}`
									: "No estimate"}
							</span>
						{/snippet}
					</IssueField>

					<IssueField
						label="Parent"
						valueText={issue.parentReference || "No parent"}
						editable={canEdit}
					>
						{#snippet picker(trigger)}
							<IssuePicker
								workspaceId={data.workspace.id}
								bind:open={parentPicking}
								leading={[{ value: "", label: "No parent", checked: !issue.parentId }]}
								excluded={[issue.id]}
								chosen={issue.parentId}
								onpick={setParent}
								onlead={() => setParent(null)}
								{trigger}
							/>
						{/snippet}
						{#snippet glyph()}
							<CornerDownLeft class="size-icon-row text-muted-foreground" aria-hidden="true" />
						{/snippet}
						{#snippet value()}
							<span
								class="min-w-0 flex-1 truncate {issue.parentReference ? '' : 'text-muted-foreground'}"
							>
								{issue.parentReference || "No parent"}
							</span>
						{/snippet}
					</IssueField>

					<IssueField
						label="Team"
						valueText={teams.find((team) => team.id === issue.teamId)?.name ?? issue.teamKey}
						placeholder="Move to team…"
						editable={canEdit}
						pending={pending.busy("team")}
						options={teams.map((team) => ({
							value: team.id,
							label: `${team.key} · ${team.name}`,
							checked: team.id === issue.teamId,
						}))}
						onpick={(teamId) => moveToTeam(teamId, false)}
					>
						{#snippet glyph()}
							<Chisel name="teams" class="size-icon-row text-muted-foreground" aria-hidden="true" />
						{/snippet}
						{#snippet value()}
							<span class="min-w-0 flex-1 truncate">
								{teams.find((team) => team.id === issue.teamId)?.name ?? issue.teamKey}
								<span class="ml-1 font-mono text-xs text-muted-foreground">{issue.teamKey}</span>
							</span>
						{/snippet}
					</IssueField>

					<span class="my-2.5 h-px bg-line-subtle"></span>

					<div class="flex min-h-7 items-center gap-2">
						<span
							class="w-19.5 flex-none caption text-muted-foreground"
						>
							Watching
						</span>
						<Watchers {watchers} />
					</div>

					<div class="flex min-h-7 items-center gap-2">
						<span class="w-19.5 flex-none caption text-muted-foreground">Link</span>
						<Button
							aria-label="Copy the link to {issue.reference}"
							title="Copy"
							onclick={() =>
								copy(`${page.url.origin}${at(`/issues/${issue.reference}`)}`, `Copied a link to ${issue.reference}`)}
							variant="reference"
							size="reference"
						>
							<span class="min-w-0 truncate">{issueLink}</span>
							<Copy class="size-3 flex-none" aria-hidden="true" />
						</Button>
					</div>
				</div>
			</aside>
		</div>

		{#if editingField && (dirty || $submitting)}
			<div
				data-editing-region
				class="flex h-10 flex-none items-center gap-2.25 border-t border-line-strong bg-paper-2 px-4"
			>
				{#if $submitting}
					<CircleDashed class="size-icon-row text-muted-foreground" aria-hidden="true" />
					<span class="text-sm text-ink-600">Saving</span>
				{:else if failure}
					<TriangleAlert class="size-icon-row text-destructive" aria-hidden="true" />
					<span class="text-sm text-destructive">Could not save</span>
					<Metadata size="label">· nothing was changed</Metadata>
				{:else}
					<CircleDot class="size-icon-row text-muted-foreground" aria-hidden="true" />
					<span class="text-sm text-ink-600">Unsaved changes</span>
					<Metadata size="label">· ⌘↵ to save</Metadata>
				{/if}
				<div class="flex-1"></div>
				{#if !$submitting}
					<Button variant="ghost" size="sm" onclick={discard}>Discard</Button>
					<Button type="submit" form="issue-edit-form" size="sm">
						{failure ? "Retry" : "Save"}
					</Button>
				{/if}
			</div>
		{/if}

		{#if editingField}
			<div
				class="hidden h-8.5 flex-none items-center gap-4 border-t border-line-subtle bg-card px-3.5 md:flex"
			>
				<span class="flex-1"></span>
				<span class="flex items-center gap-1.5 text-xs text-muted-foreground">
					<Kbd keys="⌘ ↵" /> Save
				</span>
				<span class="flex items-center gap-1.5 text-xs text-muted-foreground">
					<Kbd keys="Esc" /> Stop editing
				</span>
			</div>
		{:else}
			<ShortcutBar
				ids={[
					"issue-step",
					"issue-size",
					"issue-status",
					"issue-priority",
					"issue-assignee",
					"issue-labels",
					"issue-edit",
					"issue-back",
					"help",
				]}
			/>
		{/if}
	{/if}
	</div>
</div>

{#if issue}
	<DescriptionHistory
		bind:open={showingHistory}
		workspaceId={data.workspace.id}
		workspace={data.workspace.slug}
		issueId={issue.id}
		version={issue.version}
		{when}
		{nameOf}
		onrestored={(restored) => {
			describedConflict = null;
			edits.accept(restored);
			showSuccess("The description was put back.");
			catchUp();
		}}
	/>
{/if}

{#if confirming}
	<ConfirmDialog
		bind:open={confirmOpen}
		title={confirming.title}
		description={confirming.description}
		action={confirming.action}
		onconfirm={confirming.run}
	/>
{/if}

{#if ready && issue}
	<NewIssueDialog
		bind:open={addingChild}
		workspaceId={data.workspace.id}
		workspace={data.workspace.slug}
		teams={data.teams ?? []}
		states={statesByTeam(data.states)}
		members={ready.members.map((member) => ({
			accountId: member.accountId,
			displayName: member.displayName,
			kind: member.kind,
		}))}
		labels={ready.labels}
		projects={newIssueProjects}
		today={calendarDate(data.now, data.workspace.timezone)}
		now={data.now}
		prefill={childPrefill ?? { teamId: issue.teamId, projectId: issue.projectId ?? "" }}
		canCreateLabel={canCreateLabels(role)}
		formId="new-sub-issue"
		parentId={filingUnder?.id}
		onsettled={settleUnder(filingUnder)}
	/>

	<DelegateDialog
		bind:open={delegating}
		workspaceId={data.workspace.id}
		issueId={issue.id}
		reference={issue.reference}
		{agents}
		ondelegated={handedOver}
	/>

{/if}
