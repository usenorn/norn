import { roamShortcuts } from "./roam/shortcuts";

export type ShortcutGroup =
	| "global"
	| "navigation"
	| "list"
	| "issues"
	| "issue"
	| "agents"
	| "selection"
	| "triage"
	| "roam";

export type Shortcut = {
	id: string;
	keys: string[];
	label: string;
	group: ShortcutGroup;
	keysLabel?: string;
	whileTyping?: boolean;
	yieldsToFocus?: boolean;
	mode?: string;
};

export const shortcutGroupLabels: Record<ShortcutGroup, string> = {
	global: "Anywhere",
	navigation: "Going places",
	list: "Moving through a list",
	issues: "Issues",
	issue: "This issue",
	agents: "Agents",
	selection: "What you have selected",
	triage: "Triage",
	roam: "Moving like a game",
};

export const shortcutGroupOrder: ShortcutGroup[] = [
	"global",
	"navigation",
	"list",
	"issues",
	"issue",
	"agents",
	"selection",
	"triage",
	"roam",
];

const declared = [
	{ id: "search", keys: ["mod+k"], label: "Search", group: "global" },
	{
		id: "search-find",
		keys: ["mod+f"],
		label: "Search this workspace",
		group: "global",
		whileTyping: true,
	},
	{ id: "help", keys: ["?"], label: "Show these shortcuts", group: "global" },

	{ id: "toggle-sidebar", keys: ["["], label: "Toggle sidebar", group: "navigation" },
	{ id: "go-inbox", keys: ["g n"], label: "Inbox", group: "navigation" },
	{ id: "go-my-tasks", keys: ["g m"], label: "My tasks", group: "navigation" },
	{ id: "go-reviews", keys: ["g r"], label: "Reviews", group: "navigation" },
	{ id: "go-triage", keys: ["g t"], label: "Triage", group: "navigation" },
	{ id: "go-issues", keys: ["g i"], label: "Issues", group: "navigation" },
	{ id: "go-projects", keys: ["g p"], label: "Projects", group: "navigation" },
	{ id: "go-docs", keys: ["g d"], label: "Docs", group: "navigation" },
	{ id: "go-memories", keys: ["g e"], label: "Memories", group: "navigation" },
	{ id: "go-settings", keys: ["g s"], label: "Settings", group: "navigation" },

	{ id: "cursor-down", keys: ["j", "arrowdown"], label: "Move down", group: "list" },
	{ id: "cursor-up", keys: ["k", "arrowup"], label: "Move up", group: "list" },
	{ id: "cursor-left", keys: ["arrowleft"], label: "Previous column", group: "list" },
	{ id: "cursor-right", keys: ["arrowright"], label: "Next column", group: "list" },
	{ id: "cursor-open", keys: ["enter", "o"], label: "Open", group: "list", yieldsToFocus: true },
	{ id: "preview-close", keys: ["escape"], label: "Close preview", group: "issues" },
	{ id: "issue-preview", keys: [" "], keysLabel: "Space", label: "Preview", group: "issues", yieldsToFocus: true },
	{ id: "issue-new", keys: ["c"], label: "New issue", group: "issues" },
	{ id: "issue-filter", keys: ["f"], label: "Filter", group: "issues" },
	{ id: "issue-list", keys: ["shift+l"], label: "List", group: "issues" },
	{ id: "issue-board", keys: ["shift+b"], label: "Board", group: "issues" },
	{
		id: "status-set",
		keys: ["1", "2", "3", "4", "5", "6"],
		keysLabel: "1 – 6",
		label: "Set status",
		group: "issues",
	},
	{
		id: "issue-step",
		keys: ["j", "k"],
		keysLabel: "J K",
		label: "Next or previous issue",
		group: "issue",
	},
	{ id: "issue-status", keys: ["s"], label: "Change status", group: "issue" },
	{ id: "issue-priority", keys: ["p"], label: "Change priority", group: "issue" },
	{ id: "issue-assignee", keys: ["a"], label: "Assign", group: "issue" },
	{ id: "issue-labels", keys: ["l"], label: "Change labels", group: "issue" },
	{ id: "issue-edit", keys: ["e"], label: "Edit the description", group: "issue" },
	{ id: "issue-size", keys: ["shift+enter"], label: "Expand or collapse", group: "issue" },
	{ id: "issue-back", keys: ["escape"], label: "Back to the list", group: "issue" },
	{ id: "agent-register", keys: ["shift+a"], label: "Register agent", group: "agents" },

	{ id: "select-toggle", keys: ["x"], label: "Select", group: "selection" },
	{ id: "select-clear", keys: ["escape"], label: "Clear the selection", group: "selection" },
	{ id: "bulk-status", keys: ["s"], label: "Set status", group: "selection" },
	{ id: "bulk-assignee", keys: ["a"], label: "Set assignee", group: "selection" },
	{ id: "bulk-priority", keys: ["p"], label: "Set priority", group: "selection" },
	{ id: "bulk-cycle", keys: ["shift+c"], label: "Set cycle", group: "selection" },

	{ id: "triage-accept", keys: ["a"], label: "Accept", group: "triage" },
	{ id: "triage-decline", keys: ["d"], label: "Decline", group: "triage" },
	{ id: "triage-duplicate", keys: ["m"], label: "Mark as a duplicate", group: "triage" },
	{ id: "triage-send", keys: ["t"], label: "Send to a team", group: "triage" },
	{
		id: "triage-close",
		keys: ["escape"],
		label: "Close",
		group: "triage",
		whileTyping: true,
	},
	...roamShortcuts,
] as const satisfies readonly Shortcut[];

export type ShortcutId = (typeof declared)[number]["id"];

export const shortcuts: readonly Shortcut[] = declared;

const byId = new Map<string, Shortcut>(shortcuts.map((shortcut) => [shortcut.id, shortcut]));

export function shortcutOf(id: ShortcutId): Shortcut {
	const found = byId.get(id);

	if (!found) throw new Error(`no shortcut is declared as ${id}`);

	return found;
}

const namedKeys: Record<string, string> = {
	arrowdown: "↓",
	arrowup: "↑",
	arrowleft: "←",
	arrowright: "→",
	enter: "↵",
	escape: "Esc",
	" ": "Space",
};

export function displayKeys(binding: string, apple: boolean): string {
	return binding
		.split(" ")
		.map((chord) =>
			chord
				.split("+")
				.map((part) => {
					if (part === "mod") return apple ? "⌘" : "Ctrl";
					if (part === "shift") return "⇧";

					return namedKeys[part] ?? (part.length === 1 ? part.toUpperCase() : part);
				})
				.join(" ")
		)
		.join(" ");
}

export function keycap(shortcut: Shortcut, apple: boolean): string {
	return shortcut.keysLabel ?? displayKeys(shortcut.keys[0], apple);
}

export function isApplePlatform(): boolean {
	if (typeof navigator === "undefined") return true;

	return /mac|iphone|ipad/i.test(navigator.platform || navigator.userAgent);
}

export function isTypingTarget(target: EventTarget | null): boolean {
	if (!(target instanceof HTMLElement)) return false;

	return (
		target.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(target.tagName)
	);
}

const activatable = [
	"button",
	"summary",
	"a[href]",
	'[role="button"]',
	'[role="menuitem"]',
	'[role="option"]',
	'[role="tab"]',
	'[role="link"]',
].join(", ");

export function isActivatableTarget(target: EventTarget | null): boolean {
	if (!(target instanceof HTMLElement)) return false;

	return Boolean(target.closest(activatable));
}
