import { getRequestEvent, query } from "$app/server";
import { reachWorkspaceSignIn } from "#lib/auth/workspace-sign-in.js";
import { createWorkspaceSchema } from "./create-workspace-schema";

export const addressTaken = query(
	createWorkspaceSchema.shape.slug,
	async (slug) => (await reachWorkspaceSignIn(getRequestEvent().locals.api, slug)).kind === "ready"
);
