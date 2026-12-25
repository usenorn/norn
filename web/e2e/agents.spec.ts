import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold, refuse } from "./queues";

const origin = `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`;
const headers = { origin, referer: `${origin}/` };

async function register(page: Page, name: string): Promise<string> {
	const answer = await page.request.post(`/v1/workspaces/${fixture().workspaceId}/agents`, {
		headers,
		data: { name, scopes: ["issue:read"], allTeams: true },
	});

	expect(answer.ok(), await answer.text()).toBe(true);

	return ((await answer.json()) as { agent: { id: string } }).agent.id;
}

async function choose(page: Page, name: string, item: string) {
	await page.getByRole("button", { name: `Actions for ${name}` }).click();
	await page.getByRole("menuitem", { name: item }).click();
}

function row(page: Page, name: string) {
	return page.getByRole("region", { name: "Agent roster" }).getByRole("listitem").filter({ hasText: name });
}

test("disabling an agent explains a refusal in the dialog, then changes the row before anything reloads", async ({
	page,
}) => {
	const name = `off-${Date.now().toString(36)}`;

	await register(page, name);
	await page.goto(at("/settings/agents"));

	const mutation = /\/agents\/[^/]+$/;

	await refuse(page, mutation, 403);
	await choose(page, name, "Disable agent");

	const dialog = page.getByRole("alertdialog");

	await dialog.getByRole("button", { name: "Disable agent" }).click();
	await expect(dialog).toContainText("You may not manage this agent.");
	await page.unroute(mutation);

	const release = await hold(page, /__data\.json/, { reads: true });

	await dialog.getByRole("button", { name: "Disable agent" }).click();
	await expect(dialog).toHaveCount(0);
	await expect(row(page, name)).toContainText("Disabled");
	await expect(page.getByText(`${name} is disabled.`)).toBeVisible();
	release();
	await page.reload();
	await expect(row(page, name)).toContainText("Disabled");
});

test("a new credential stays on screen until it is said to be copied", async ({ page }) => {
	const name = `keep-${Date.now().toString(36)}`;

	await register(page, name);
	await page.goto(at("/settings/agents"));
	await choose(page, name, "Rotate credential");
	await page.getByRole("alertdialog").getByRole("button", { name: "Issue credential" }).click();

	const credential = page.getByTestId("agent-credential");

	await expect(credential).toBeVisible();
	await page.keyboard.press("Escape");
	await page.mouse.click(5, 5);
	await expect(credential).toBeVisible();
	await page.getByRole("button", { name: "I have copied it" }).click();
	await expect(credential).toHaveCount(0);
});

test("a registration that was closed keeps what was typed, and the new agent joins the list", async ({
	page,
}) => {
	const name = `new-${Date.now().toString(36)}`;

	await page.goto(at("/settings/agents"));

	const open = page.getByRole("main").getByRole("link", { name: "Register", exact: true });
	const dialog = page.getByRole("dialog");

	await open.click();
	await dialog.getByLabel("Name", { exact: true }).fill(name);
	await dialog.getByRole("button", { name: "Cancel" }).click();
	await expect(dialog).toHaveCount(0);
	await open.click();
	await expect(dialog.getByLabel("Name", { exact: true })).toHaveValue(name);
	await dialog.getByRole("checkbox", { name: "Read issues and memory" }).click();
	await dialog.getByRole("button", { name: "Register agent" }).click();
	await expect(page.getByTestId("agent-credential")).toBeVisible();
	await page.getByRole("button", { name: "I have copied it" }).click();
	await expect(row(page, name)).toBeVisible();
	await open.click();
	await expect(dialog.getByLabel("Name", { exact: true })).toHaveValue("");
});

test("an agent registered on the page itself shows its credential and joins the list", async ({
	page,
}) => {
	const name = `inline-${Date.now().toString(36)}`;

	await page.goto(at("/settings/agents?register=1"));
	await page.getByLabel("Name", { exact: true }).fill(name);
	await page.getByLabel("Read issues and memory").click();
	await page.getByRole("button", { name: "Register agent" }).click();

	const credential = page.getByTestId("agent-credential");

	await expect(credential).toBeVisible();
	await expect(page.getByRole("region", { name: `Copy ${name}'s credential now` })).toBeFocused();
	await page.getByRole("link", { name: "I have copied it" }).click();
	await expect(row(page, name)).toBeVisible();
});
