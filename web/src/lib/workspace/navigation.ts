import type { ReadonlyURLSearchParams } from "$app/state";
import type { ThreadIconName } from "#lib/components/norn/thread-icons.js";

export type NavEntry = {
	thread: ThreadIconName;
	label: string;
	href: string;
	count?: number;
};

export function workspacePath(workspace: string, path = ""): string {
	return `/${workspace}${path}`;
}

const countCeiling = 1000;

export function countLabel(count: number): string {
	return count < countCeiling ? String(count) : `${countCeiling - 1}+`;
}

export function primaryNav(workspace: string, waiting = 0, unread = 0): NavEntry[] {
	const at = (path: string) => workspacePath(workspace, path);
	return [
		{
			label: "Inbox",
			thread: "inbox",
			href: at("/inbox"),
			count: unread || undefined,
		},
		{
			label: "My tasks",
			thread: "my-issues",
			href: at("/my-tasks"),
		},
		{
			label: "Issues",
			thread: "issues",
			href: at("/issues"),
		},
		{
			label: "Reviews",
			thread: "review",
			href: at("/reviews"),
		},
		{
			label: "Triage",
			thread: "filter",
			href: at("/triage"),
			count: waiting || undefined,
		},
		{
			label: "Projects",
			thread: "projects",
			href: at("/projects"),
		},
		{
			label: "Docs",
			thread: "logs",
			href: at("/docs"),
		},
		{
			label: "Memories",
			thread: "history",
			href: at("/memories"),
		},
	];
}

export function mobileNav(workspace: string): NavEntry[] {
	const at = (path: string) => workspacePath(workspace, path);
	return [
		{ label: "Inbox", href: at("/inbox"), thread: "inbox" },
		{ label: "My tasks", href: at("/my-tasks"), thread: "my-issues" },
		{ label: "Issues", href: at("/issues"), thread: "issues" },
		{ label: "Menu", href: at("/menu"), thread: "more" },
	];
}

export function isCurrent(pathname: string, search: ReadonlyURLSearchParams, href: string): boolean {
	const [path, query] = href.split("?");

	if (!query) return pathname === path || pathname.startsWith(`${path}/`);
	if (pathname !== path) return false;

	const wanted = new URLSearchParams(query);
	for (const [key, value] of wanted) {
		if (search.get(key) !== value) return false;
	}

	return true;
}

export function isExactly(pathname: string, href: string): boolean {
	return pathname === href.split("?")[0];
}
