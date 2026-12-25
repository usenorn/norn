import { expect, type Browser, type Page } from "@playwright/test";
import { fixture, ordinaryStatePath, statePath } from "./fixture";

const origin = `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`;
const headers = { origin, referer: `${origin}/` };

export type Filed = { id: string; reference: string; title: string; version: number };

export function freshKey(initial: string): string {
	const letters = [...String(Date.now()).slice(-4)].map((digit) => String.fromCharCode(65 + Number(digit)));

	return `${initial}${letters.join("")}`;
}

export async function writeAs<T>(
	page: Page,
	method: "post" | "put",
	path: string,
	data: object
): Promise<T> {
	const answer = await page.request[method](`/v1/workspaces/${fixture().workspaceId}${path}`, {
		headers,
		data,
	});

	expect(answer.ok(), await answer.text()).toBe(true);

	return (await answer.json()) as T;
}

export async function filedByAnother(
	browser: Browser,
	key: string,
	titles: string[],
	asked: { triaged: boolean; assigned: boolean; labelled?: boolean }
): Promise<{ teamId: string; issues: Filed[] }> {
	const owner = await browser.newContext({ storageState: statePath, baseURL: origin });
	const other = await browser.newContext({ storageState: ordinaryStatePath, baseURL: origin });
	const ownerPage = await owner.newPage();
	const otherPage = await other.newPage();

	const team = await writeAs<{ id: string }>(ownerPage, "post", "/teams", { key, name: `Team ${key}` });

	if (asked.triaged) {
		await writeAs(ownerPage, "put", `/teams/${team.id}/triage`, {
			routeAgents: true,
			routeIntegrations: true,
			routeNonMembers: true,
		});
	}

	const label = asked.labelled
		? await writeAs<{ id: string }>(ownerPage, "post", "/labels", {
				name: `Only ${key}`,
				color: "magenta",
				teamId: team.id,
			})
		: undefined;

	const issues: Filed[] = [];

	for (const title of titles) {
		const issue = await writeAs<Filed>(otherPage, "post", "/issues", {
			teamId: team.id,
			title,
			...(asked.assigned ? { assigneeId: fixture().accountId } : {}),
			...(label ? { labelIds: [label.id] } : {}),
		});

		issues.push({ id: issue.id, reference: issue.reference, title, version: issue.version });
	}

	await owner.close();
	await other.close();

	return { teamId: team.id, issues };
}

export async function raised(page: Page, title: string): Promise<Filed> {
	return writeAs<Filed>(page, "post", "/issues", { teamId: fixture().teamId, title });
}

export async function clearTriage(browser: Browser) {
	const owner = await browser.newContext({ storageState: statePath, baseURL: origin });
	const page = await owner.newPage();
	const queue = await page.request.get(`/v1/workspaces/${fixture().workspaceId}/triage?limit=200`);

	expect(queue.ok(), await queue.text()).toBe(true);

	for (const { id } of ((await queue.json()) as { issues: { id: string }[] }).issues) {
		await writeAs(page, "post", `/triage/${id}/decline`, { reason: "out_of_scope" });
	}

	await owner.close();
}

export async function refuse(page: Page, pattern: RegExp, status = 500) {
	await page.route(pattern, async (route) => {
		if (route.request().method() === "GET") return route.fallback();

		await route.fulfill({
			status,
			contentType: "application/problem+json",
			body: JSON.stringify({ title: "Refused", status }),
		});
	});
}

export async function hold(
	page: Page,
	pattern: RegExp,
	{ reads = false }: { reads?: boolean } = {}
): Promise<() => void> {
	let release = () => {};
	const held = new Promise<void>((settle) => (release = settle));

	await page.route(pattern, async (route) => {
		if (!reads && route.request().method() === "GET") return route.fallback();

		await held;
		await route.fallback().catch(() => {});
	});

	return release;
}

export async function undo(page: Page) {
	const button = page.getByRole("region", { name: /Notifications/ }).getByRole("button", { name: "Undo" });

	await expect(button).toBeVisible();

	const saved = page.waitForResponse(
		(answer) => answer.request().method() !== "GET" && new URL(answer.url()).pathname.startsWith("/v1/")
	);

	await button.click();
	await saved;
}

export async function followLink(page: Page, path: string) {
	await page.evaluate((to) => {
		document.getElementById("followed")?.remove();

		const link = document.createElement("a");

		link.id = "followed";
		link.href = to;
		link.textContent = "Elsewhere";
		document.body.append(link);
		link.click();
	}, path);
}
