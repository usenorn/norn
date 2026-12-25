import { redirect } from "@sveltejs/kit";
import * as env from "$app/env/public";
import type { Handle, HandleServerError, ResolveOptions } from "@sveltejs/kit/hooks";
import { actingSlot, signedInAccounts } from "#lib/api/acting.server.js";
import captureEarlyKeys from "#lib/shortcuts/capture-early-keys.js?raw";
import { densityCookie, readDensity, withDensity } from "#lib/layout/density.js";
import { apiForEvent, correlationHeader } from "#lib/api/server.js";
import { isPublicRoadmapRoute, onRoadmapHost } from "#lib/roadmap/host.js";
import { workspacePath } from "#lib/workspace/navigation.js";
import { workspaceScope } from "#lib/workspace/scope.server.js";

const publicRoadmapHeaders = { "cache-control": "no-store", "x-robots-tag": "noindex" };

const preloadedFont = /\/commissioner-latin\./;

const preload: ResolveOptions["preload"] = ({ type, path }) =>
	type === "js" || type === "css" || (type === "font" && preloadedFont.test(path));

export const handle: Handle = async ({ event, resolve }) => {
	event.locals.correlationId =
		event.request.headers.get(correlationHeader) ?? crypto.randomUUID();

	if (
		onRoadmapHost(event.url.hostname, env.PUBLIC_ROADMAPS_DOMAIN) ||
		isPublicRoadmapRoute(event.route.id)
	) {
		event.locals.signedIn = Promise.resolve([]);
		event.locals.acting = Promise.resolve(null);
		event.locals.api = apiForEvent(event, event.locals.acting, "omit");
		event.locals.apiAs = () => event.locals.api;
		event.locals.scope = workspaceScope(event);

		const response = await resolve(event, { preload });

		for (const [name, value] of Object.entries(publicRoadmapHeaders)) {
			response.headers.set(name, value);
		}

		return response;
	}

	if (event.route.id === "/[workspace]/(dashboard)" && event.params.workspace) {
		redirect(307, workspacePath(event.params.workspace, "/my-tasks") + event.url.search);
	}

	event.locals.signedIn = signedInAccounts(event);
	event.locals.acting = actingSlot(event);
	event.locals.api = apiForEvent(event, event.locals.acting);
	event.locals.apiAs = (slot: string) => apiForEvent(event, Promise.resolve(slot));
	event.locals.scope = workspaceScope(event);

	const density = readDensity(event.cookies.get(densityCookie));

	return resolve(event, {
		preload,
		transformPageChunk: ({ html }) =>
			event.route.id?.startsWith("/[workspace]")
				? withDensity(html, density).replace(
						"</head>",
						() => `<script>${captureEarlyKeys}</script></head>`
					)
				: html,
	});
};

export const handleError: HandleServerError = (caught) => {
	if (caught.kind === "framework" && caught.error.status === 404) return { code: "not_found" };
	if (caught.kind !== "unknown") return;

	const { error, event } = caught;

	console.error({
		correlationId: event.locals.correlationId,
		route: event.route.id,
		error,
	});

	return {
		message: "Something went wrong on our side.",
		code: "unexpected",
		reference: event.locals.correlationId,
	};
};
