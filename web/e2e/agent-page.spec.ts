import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold, refuse } from "./queues";

const origin = `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`;
const headers = { origin, referer: `${origin}/` };

async function openAgent(page: Page, prefix: string, query = ""): Promise<string> {
	const answer = await page.request.post(`/v1/workspaces/${fixture().workspaceId}/agents`, {
		headers,
		data: { name: `${prefix}-${Date.now().toString(36)}`, scopes: ["issue:read"], allTeams: true },
	});

	expect(answer.ok(), await answer.text()).toBe(true);

	const { agent } = (await answer.json()) as { agent: { id: string } };

	await page.goto(at(`/settings/agents/${agent.id}${query}`));

	return agent.id;
}

const tab = (page: Page, name: string) => page.getByRole("tab", { name, exact: true });

test("a tab is chosen at once, waits for its own data, and is in the address", async ({ page }) => {
	await openAgent(page, "tabs");

	const release = await hold(page, /__data\.json/, { reads: true });

	await tab(page, "Capabilities").click();
	await expect(tab(page, "Capabilities")).toHaveAttribute("aria-selected", "true");
	release();
	await expect(page.getByText("This agent has no skills yet.")).toBeVisible();
	await expect(page).toHaveURL(/tab=capabilities/);
	await page.reload();
	await expect(page.getByText("This agent has no skills yet.")).toBeVisible();
	await tab(page, "Activity").click();
	await expect(page.getByText("This agent has not done anything yet.")).toBeVisible();
});

test("a scope that did not save says so in its form, and saves without a reload", async ({ page }) => {
	await openAgent(page, "scope", "?tab=scope");
	await refuse(page, /\/scope$/, 403);

	const save = page.getByRole("button", { name: "Save scope" });
	const form = page.locator("#agent-scope-form");

	await page.getByRole("radio", { name: /The whole workspace/ }).click();
	await save.click();
	await expect(form.getByRole("alert")).toContainText("You may not manage this agent.");
	await expect(save).toBeEnabled();
	await page.unroute(/\/scope$/);

	const release = await hold(page, /__data\.json/, { reads: true });

	await save.click();
	await expect(page.getByText("Scope saved.")).toBeVisible();
	await expect(page.getByText(/Anybody in the workspace may hand it work/)).toBeVisible();
	await expect(save).toBeDisabled();
	release();
});

test("text typed on one tab is still there after visiting another", async ({ page }) => {
	await openAgent(page, "draft", "?tab=instructions");

	const box = page.getByLabel("Instructions for this agent", { exact: true });

	await expect(page.getByRole("button", { name: "Save instructions" })).toBeDisabled();
	await box.fill("Half a thought");
	await tab(page, "Overview").click();
	await expect(box).toBeHidden();
	await tab(page, "Instructions").click();
	await expect(box).toHaveValue("Half a thought");
});

test("disabling and enabling show on the page at once", async ({ page }) => {
	await openAgent(page, "switch");

	const dialog = page.getByRole("alertdialog");
	const main = page.getByRole("main");

	await main.getByRole("button", { name: "Disable" }).click();
	await dialog.getByRole("button", { name: "Disable agent" }).click();
	await expect(main.getByRole("button", { name: "Enable agent" })).toBeVisible();
	await main.getByRole("button", { name: "Enable agent" }).click();
	await dialog.getByRole("button", { name: "Enable agent" }).click();
	await expect(page.getByTestId("agent-credential")).toBeVisible();
	await page.getByRole("button", { name: "I have copied it" }).click();
	await expect(main.getByRole("button", { name: "Disable" })).toBeVisible();
});

test("a question can be stopped and stays in the box", async ({ page }) => {
	await openAgent(page, "asked", "?tab=execution");
	await page.getByRole("radio", { name: /Norn-hosted/ }).click();
	await page.getByRole("button", { name: "Save execution" }).click();

	const question = page.getByLabel("Question", { exact: true });
	const release = await hold(page, /\/conversation$/);

	await question.fill("Who is on call?");
	await page.getByRole("button", { name: "Ask", exact: true }).click();
	await expect(page.getByText(/Working on an answer · \d+ s/)).toBeVisible({ timeout: 8000 });
	await page.getByRole("button", { name: "Stop" }).click();
	await expect(question).toHaveValue("Who is on call?");
	await expect(page.getByRole("button", { name: "Ask", exact: true })).toBeEnabled();
	release();
});
