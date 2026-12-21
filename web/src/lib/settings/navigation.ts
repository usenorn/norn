import Bell from "@lucide/svelte/icons/bell";
import Bot from "@lucide/svelte/icons/bot";
import GitBranch from "@lucide/svelte/icons/git-branch";
import Import from "@lucide/svelte/icons/import";
import KeyRound from "@lucide/svelte/icons/key-round";
import Library from "@lucide/svelte/icons/library";
import MapIcon from "@lucide/svelte/icons/map";
import Network from "@lucide/svelte/icons/network";
import ScrollText from "@lucide/svelte/icons/scroll-text";
import Server from "@lucide/svelte/icons/server";
import Settings from "@lucide/svelte/icons/settings";
import Sparkles from "@lucide/svelte/icons/sparkles";
import Tags from "@lucide/svelte/icons/tags";
import Terminal from "@lucide/svelte/icons/terminal";
import Users from "@lucide/svelte/icons/users";
import UsersRound from "@lucide/svelte/icons/users-round";
import Webhook from "@lucide/svelte/icons/webhook";
import type { ThreadIconName } from "#lib/components/norn/thread-icons.js";
import type { IconComponent } from "#lib/utils.js";
import { workspacePath } from "#lib/workspace/navigation.js";

export type SettingsNavigationEntry = {
	href: string;
	label: string;
	icon: IconComponent;
	exact?: boolean;
	thread?: ThreadIconName;
};

export type SettingsNavigationSection = {
	label: string;
	entries: SettingsNavigationEntry[];
};

export function workspaceSettingsNavigation(slug: string): SettingsNavigationSection[] {
	const settings = (path = "") => workspacePath(slug, `/settings${path}`);

	return [
		{
			label: "Workspace",
			entries: [
				{ href: settings(), label: "General", icon: Settings, thread: "settings", exact: true },
				{ href: settings("/members"), label: "Members", icon: Users },
				{ href: settings("/teams"), label: "Teams", icon: UsersRound, thread: "teams" },
				{ href: settings("/labels"), label: "Labels", icon: Tags },
				{ href: settings("/roadmap"), label: "Public roadmap", icon: MapIcon },
			],
		},
		{
			label: "Preferences",
			entries: [
				{ href: settings("/notifications"), label: "Notifications", icon: Bell },
			],
		},
		{
			label: "Automation",
			entries: [
				{ href: settings("/agents"), label: "Agents", icon: Bot },
				{ href: settings("/agent-library"), label: "Agent library", icon: Library },
				{ href: settings("/runners"), label: "Runners", icon: Server },
			],
		},
		{
			label: "Security",
			entries: [
				{ href: settings("/authentication"), label: "Authentication", icon: KeyRound },
				{ href: settings("/directory"), label: "Directory", icon: Network },
				{ href: settings("/audit"), label: "Audit log", icon: ScrollText, thread: "history" },
			],
		},
		{
			label: "Integrations",
			entries: [
				{ href: settings("/source-control"), label: "Source control", icon: GitBranch },
				{ href: settings("/imports"), label: "Imports", icon: Import },
				{ href: settings("/webhooks"), label: "Webhooks", icon: Webhook },
				{ href: settings("/ai-provider"), label: "AI provider", icon: Sparkles },
			],
		},
	];
}

export const userSettingsNavigation: SettingsNavigationSection[] = [
	{
		label: "Account",
		entries: [{ href: "/settings/tokens", label: "API tokens", icon: Terminal }],
	},
];

export function settingsEntryFor(
	pathname: string,
	sections: SettingsNavigationSection[]
): SettingsNavigationEntry | undefined {
	return sections
		.flatMap((section) => section.entries)
		.filter((entry) =>
			entry.exact ? pathname === entry.href : pathname === entry.href || pathname.startsWith(`${entry.href}/`)
		)
		.sort((left, right) => right.href.length - left.href.length)[0];
}

export const generalSections = [
	{ id: "identity", title: "Workspace identity", keywords: "name logo identifier address" },
	{ id: "defaults", title: "Time & defaults", keywords: "timezone week starts on default team" },
	{ id: "instructions", title: "Agent instructions", keywords: "guidance" },
	{ id: "storage", title: "Storage", keywords: "usage attachments imports" },
] as const;

export function settingsDetailHref(url: Pick<URL, "pathname" | "search">, section?: string): string {
	const params = new URLSearchParams(url.search);

	if (section) params.set("section", section);
	else params.delete("section");

	return params.size ? `${url.pathname}?${params}` : url.pathname;
}
