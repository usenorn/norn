import { fail } from "@sveltejs/kit";
import { message, setError, superValidate } from "sveltekit-superforms";
import { zod4 } from "sveltekit-superforms/adapters";
import { keys } from "#lib/api/keys.js";
import { mapIdentitySchema, type MapIdentityInput } from "#lib/source-control/source-control-schema.js";
import {
	refusalLine,
	sourceControlFailure,
	type SCMIdentity,
	type SourceControlOutcome,
} from "#lib/source-control/source-control.js";
import { memberName } from "#lib/workspace/members.js";
import type { KnownPerson } from "#lib/workspace/person-select.svelte";
import type { Actions, PageServerLoad } from "./$types";

export type SCMIdentityView =
	| { kind: "loading" }
	| { kind: "ready"; identities: SCMIdentity[] }
	| { kind: "forbidden" }
	| { kind: "unavailable" };

const mapFormId = "map-scm-identity";

const mapForm = () =>
	superValidate<MapIdentityInput, SourceControlOutcome<SCMIdentity>>(zod4(mapIdentitySchema), {
		id: mapFormId,
	});

export type SCMIdentityPageData = {
	view: SCMIdentityView;
	members: KnownPerson[];
	form: Awaited<ReturnType<typeof mapForm>>;
};

export const load: PageServerLoad = async ({
	depends,
	route,
	locals,
	params,
	url,
}): Promise<SCMIdentityPageData> => {
	const scope = locals.scope({ params, url });

	depends(keys.page(route.id));

	const { workspace } = await scope.reach();

	const [identities, members, form] = await Promise.all([
		locals.api.GET("/workspaces/{workspaceId}/source-control/identities", {
			params: { path: { workspaceId: workspace.id } },
		}),
		scope.members(),
		mapForm(),
	]);

	const known = members
		.filter((member) => member.kind !== "integration" && !member.deactivatedAt)
		.map((member) => ({ id: member.accountId, name: memberName(member), detail: member.email }));

	if (identities.error) {
		const kind = identities.response.status === 403 ? "forbidden" : "unavailable";

		return { view: { kind }, members: known, form };
	}

	return { view: { kind: "ready", identities: identities.data ?? [] }, members: known, form };
};

export const actions: Actions = {
	map: async ({ locals, request, params, url }) => {
		const scope = locals.scope({ params, url });

		const form = await superValidate<MapIdentityInput, SourceControlOutcome<SCMIdentity>>(
			request,
			zod4(mapIdentitySchema),
			{ id: mapFormId }
		);

		if (!form.valid) return fail(400, { form });

		const { workspace } = await scope.reach();
		const { data, error, response } = await locals.api.POST(
			"/workspaces/{workspaceId}/source-control/identities",
			{ params: { path: { workspaceId: workspace.id } }, body: form.data }
		);

		if (data) return message(form, { kind: "done", value: data });

		const line = refusalLine(error);

		if (sourceControlFailure(error).kind === "identity_mapped") return setError(form, "login", line);

		return message(form, { kind: "failed", line }, { status: response.status >= 500 ? 500 : 400 });
	},
};
