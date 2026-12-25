import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";

const origin = `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`;

async function send<T>(page: Page, path: string, data: object): Promise<T> {
	const answer = await page.request.post(`/v1${path}`, {
		headers: { origin, referer: `${origin}/` },
		data,
	});

	expect(answer.ok(), await answer.text()).toBe(true);

	return (await answer.json()) as T;
}

test("switching workspace replaces the shell and the rows, there and back", async ({ page }) => {
	const stamp = Date.now();
	const name = `Harbour ${stamp}`;
	const title = `Only in the harbour ${stamp}`;
	const other = await send<{ id: string; slug: string }>(page, "/workspaces", {
		slug: `harbour${stamp}`,
		name,
		team: { key: "HRB", name: "Harbour crew" },
	});
	const teams = await page.request.get(`/v1/workspaces/${other.id}/teams`);
	const [team] = (await teams.json()) as { id: string }[];

	await send(page, `/workspaces/${other.id}/issues`, {
		teamId: team.id,
		title,
		assigneeId: fixture().accountId,
	});

	const live = (workspaceId: string) =>
		page.waitForRequest((request) => request.url().includes(`/workspaces/${workspaceId}/events?`));

	await page.goto(at("/my-tasks"));

	const sidebar = page.getByRole("navigation").first();

	await expect(sidebar.getByText("Billing").first()).toBeVisible();
	await expect(page.getByText(title)).toHaveCount(0);

	const listening = live(other.id);

	await page.getByRole("button", { name: "Your account" }).first().click();
	await page.getByRole("menuitem", { name }).click();
	await expect(page).toHaveURL(new RegExp(`/${other.slug}/my-tasks`));
	await expect(sidebar.getByText("Harbour crew").first()).toBeVisible();
	await expect(sidebar.getByText("Billing")).toHaveCount(0);
	await expect(page.getByText(title)).toBeVisible();
	await listening;

	const returning = live(fixture().workspaceId);

	await page.goBack();
	await expect(page).toHaveURL(new RegExp(at("/my-tasks")));
	await expect(sidebar.getByText("Billing").first()).toBeVisible();
	await expect(sidebar.getByText("Harbour crew")).toHaveCount(0);
	await expect(page.getByText(title)).toHaveCount(0);
	await returning;
});
