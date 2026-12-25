import { signInFor } from "#lib/auth/return-to.js";
import { error, redirect, type RequestEvent } from "@sveltejs/kit";
import { reachOfSlug, sessionParam, withSlot, type SignedInAccount } from "#lib/account/accounts.js";
import { apiForEvent } from "#lib/api/server.js";
import type { components } from "#lib/api/dashboard.gen.js";
import type { TeamCycle } from "#lib/cycles/cycles.js";
import type { Label } from "#lib/labels/labels.js";
import type { ProjectSummary } from "#lib/projects/projects.js";
import type { Team } from "#lib/team/teams.js";
import type { WorkflowState } from "#lib/team/states.js";
import type { SavedView } from "#lib/views/views.js";
import type { Membership } from "#lib/workspace/members.js";

export type WorkspaceSummary = components["schemas"]["Workspace"];

export type WorkspaceMember = { id: string; name: string; email: string; slot: string };

export type WorkspaceReach = {
	workspace: WorkspaceSummary;
	workspaces: WorkspaceSummary[];
	accounts: SignedInAccount[];
	member: WorkspaceMember;
};

export type WorkspaceScopeReader = {
	now: string;
	reach: () => Promise<WorkspaceReach>;
	teams: () => Promise<Team[] | null>;
	narrowed: () => Promise<boolean>;
	incomplete: () => boolean;
	states: () => Promise<WorkflowState[]>;
	members: () => Promise<Membership[]>;
	projects: () => Promise<ProjectSummary[]>;
	views: () => Promise<SavedView[] | null>;
	labels: () => Promise<Label[]>;
	cycles: () => Promise<TeamCycle[]>;
};

const sharedMemberLimit = 200;

type AskedOf = { params: { workspace?: string }; url: URL };

export type WorkspaceScope = (asked: AskedOf) => WorkspaceScopeReader;

function once<T>(read: () => Promise<T>): () => Promise<T> {
	let held: Promise<T> | undefined;

	return () => (held ??= read());
}

function requiresProvider(problem: unknown): boolean {
	return (
		typeof problem === "object" &&
		problem !== null &&
		"reason" in problem &&
		problem.reason === "auth_method_not_permitted"
	);
}

async function formerAddressTarget(
	event: RequestEvent,
	accounts: SignedInAccount[],
	former: string
): Promise<string | undefined> {
	for (const signedIn of accounts) {
		const { data } = await apiForEvent(event, Promise.resolve(signedIn.defaultSlot)).GET(
			"/workspace-addresses/{slug}",
			{ params: { path: { slug: former } } }
		);

		const reach = data && signedIn.workspaces.find((held) => held.workspace.id === data.id);

		if (!reach) continue;

		const { pathname, search } = event.url;
		const rest = pathname.slice(`/${former}`.length);

		return withSlot(`/${reach.workspace.slug}${rest}${search}`, reach.slot);
	}

	return undefined;
}

async function reachOf(event: RequestEvent): Promise<WorkspaceReach> {
	const slug = event.params.workspace;

	if (!slug) error(404, "That workspace does not exist, or you are not a member of it.");

	const [accounts, slot] = await Promise.all([event.locals.signedIn, event.locals.acting]);

	if (!slot) redirect(307, signInFor(event.url));

	const reach = reachOfSlug(accounts, slug, slot);

	if (!reach) {
		const moved = await formerAddressTarget(event, accounts, slug);

		if (moved) redirect(307, moved);

		error(404, "That workspace does not exist, or you are not a member of it.");
	}

	return {
		workspace: reach.workspace.workspace,
		workspaces: reach.account.workspaces.map((held) => held.workspace),
		accounts,
		member: {
			id: reach.account.account.id,
			name: reach.account.account.displayName,
			email: reach.account.account.email,
			slot: reach.workspace.slot,
		},
	};
}

function readerOf(event: RequestEvent): WorkspaceScopeReader {
	const reach = once(() => reachOf(event));
	const path = async () => ({ workspaceId: (await reach()).workspace.id });
	const api = () => event.locals.api;
	let missed = false;

	function held<T>({ data, response }: { data?: T; response: Response }): T | undefined {
		if (data === undefined && response.status !== 403) missed = true;

		return data;
	}

	const teams = once(async () =>
		api().GET("/workspaces/{workspaceId}/teams", { params: { path: await path() } })
	);

	const states = once(async () => {
		const read = await api().GET("/workspaces/{workspaceId}/states", {
			params: { path: await path() },
		});

		return held(read) ?? [];
	});

	return {
		now: new Date().toISOString(),
		reach,
		teams: async () => held(await teams()) ?? null,
		incomplete: () => missed,
		narrowed: async () => requiresProvider((await teams()).error),
		states,
		members: once(async () => {
			const [{ member }, read] = await Promise.all([
				reach(),
				api().GET("/workspaces/{workspaceId}/members", {
					params: { path: await path(), query: { limit: sharedMemberLimit } },
				}),
			]);
			const data = held(read);
			const listed = data?.members ?? [];

			if (!data || listed.some((joined) => joined.accountId === member.id)) return listed;

			const own = await api().GET("/workspaces/{workspaceId}/members/{accountId}", {
				params: { path: { ...(await path()), accountId: member.id } },
			});

			return own.data ? [...listed, own.data] : listed;
		}),
		projects: once(async () => {
			const read = await api().GET("/workspaces/{workspaceId}/projects", {
				params: { path: await path(), query: { mine: true } },
			});

			return held(read) ?? [];
		}),
		views: once(async () => {
			const read = await api().GET("/workspaces/{workspaceId}/saved-views", {
				params: { path: await path() },
			});

			return held(read) ?? null;
		}),
		labels: once(async () => {
			const read = await api().GET("/workspaces/{workspaceId}/labels", {
				params: { path: await path() },
			});

			return held(read) ?? [];
		}),
		cycles: once(async () => {
			const read = await api().GET("/workspaces/{workspaceId}/cycles/current", {
				params: { path: await path() },
			});

			return held(read) ?? [];
		}),
	};
}

// SvelteKit runs a load again only when something the load itself read has changed, and it cannot see
// what is read from the request held here. Reading the workspace and the account slot through the
// load's own arguments is what makes switching either of them load everything again.
export function workspaceScope(event: RequestEvent): WorkspaceScope {
	const reader = readerOf(event);

	return ({ params, url }) => {
		void params.workspace;
		void url.searchParams.get(sessionParam);

		return reader;
	};
}
