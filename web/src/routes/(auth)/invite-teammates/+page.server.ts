import { fail, redirect } from "@sveltejs/kit";
import { message, superValidate, type Infer, type SuperValidated } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { keys } from "#lib/api/keys.js";
import { signInFor } from "#lib/auth/return-to.js";
import { reachOfSlug, withSlot } from "#lib/account/accounts.js";
import type { Team } from "#lib/team/teams.js";
import { chosenFor, inviteSchema } from "#lib/workspace/invite-schema.js";
import { inviteFromResult, parseAddresses, type InviteBatch } from "#lib/workspace/invites.js";
import { invitePreviewStates } from "./preview";
import type { Actions, PageServerLoad } from "./$types";

type InviteForm = Infer<typeof inviteSchema>;

const memberScanLimit = 200;

export type InviteTarget = { id: string; slug: string; name: string; defaultTeamId: string | null };

export type InviteData = {
	form: SuperValidated<InviteForm, InviteBatch>;
	target: InviteTarget;
	teams: Team[];
	members: string[];
};

const emptyForm = () => superValidate<InviteForm, InviteBatch>(zod4(inviteSchema));

export const load: PageServerLoad = async ({ depends, route, locals, parent, url }): Promise<InviteData> => {
	depends(keys.page(route.id));

	if (import.meta.env.DEV && invitePreviewStates[url.searchParams.get("state") ?? ""]) {
		return {
			form: await emptyForm(),
			target: {
				id: "00000000-0000-4000-8000-000000000000",
				slug: "northwind",
				name: "Northwind",
				defaultTeamId: "00000000-0000-4000-8000-000000000101",
			},
			teams: [
				{
					id: "00000000-0000-4000-8000-000000000101",
					workspaceId: "00000000-0000-4000-8000-000000000000",
					key: "MOB",
					name: "Mobile",
					description: "",
					icon: "",
					iconColor: "neutral",
					estimation: "none",
					visibility: "public",
					status: "active",
					createdAt: "2026-01-04T09:00:00Z",
				},
				{
					id: "00000000-0000-4000-8000-000000000102",
					workspaceId: "00000000-0000-4000-8000-000000000000",
					key: "PLT",
					name: "Data Platform",
					description: "",
					icon: "",
					iconColor: "neutral",
					estimation: "none",
					visibility: "private",
					status: "active",
					createdAt: "2026-02-11T09:00:00Z",
				},
			],
			members: ["jun@northwind.co"],
		};
	}

	const { accounts, acting } = await parent();

	if (!acting) redirect(307, signInFor(url));

	const signedIn = accounts.find((candidate) => candidate.account.id === acting.accountId);
	const slug = url.searchParams.get("workspace");
	const reach =
		(slug ? reachOfSlug(accounts, slug, acting.slot) : undefined)?.workspace ??
		signedIn?.workspaces[0];

	if (!reach) redirect(307, withSlot("/create-workspace", acting.slot));

	const target = reach.workspace;

	if (reach.slot !== acting.slot) {
		const named = new URLSearchParams(url.searchParams);
		named.set("workspace", target.slug);

		redirect(307, withSlot(`${url.pathname}?${named}`, reach.slot));
	}

	const [teams, members] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/teams", {
			params: { path: { workspaceId: target.id }, query: { status: "active" } },
		}),
		locals.api.GET("/workspaces/{workspaceId}/members", {
			params: { path: { workspaceId: target.id }, query: { limit: memberScanLimit } },
		}),
	]);

	return {
		form: await emptyForm(),
		target: {
			id: target.id,
			slug: target.slug,
			name: target.name,
			defaultTeamId: target.defaultTeamId ?? null,
		},
		teams: teams.data ?? [],
		members: (members.data?.members ?? [])
			.map((member) => member.email?.toLowerCase())
			.filter((email): email is string => Boolean(email)),
	};
};

export const actions: Actions = {
	default: async ({ locals, request }) => {
		const body = await request.formData();
		const form = await superValidate<InviteForm, InviteBatch>(body, zod4(inviteSchema));

		if (!form.valid) return fail(400, { form });

		const chosen = chosenFor(form.data.choices);
		const defaultTeamId = String(body.get("defaultTeamId") ?? "");
		const invitations = parseAddresses(form.data.addresses).map((email) => ({
			email,
			role: chosen[email]?.role ?? ("member" as const),
			teamIds: chosen[email]?.teamIds ?? (defaultTeamId ? [defaultTeamId] : []),
		}));

		const { data, response } = await locals.api.POST("/workspaces/{workspaceId}/invitations", {
			params: { path: { workspaceId: String(body.get("workspaceId") ?? "") } },
			body: { invitations },
		});

		if (!data) {
			return response.status === 403
				? message(form, { kind: "forbidden" }, { status: 403 })
				: message(form, { kind: "unavailable" }, { status: 500 });
		}

		return message(form, {
			kind: "results",
			rows: data.results.map((result, index) =>
				inviteFromResult(result, invitations[index].role, invitations[index].teamIds)
			),
		});
	},
};
