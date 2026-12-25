import { expect, test, type Page } from "@playwright/test";
import { at } from "./fixture";
import { refuse, writeAs } from "./queues";

type Recorded = { id: string; version: number };

const about = (statement: string) => ({ kind: "decision", statement, basis: "observation" });

async function record(page: Page, statement: string): Promise<Recorded> {
	const { memory } = await writeAs<{ memory: Recorded }>(page, "post", "/memories", {
		...about(statement),
		audience: { visibility: "workspace" },
	});

	return memory;
}

async function ready(page: Page) {
	await page.locator("#svelte-announcer").waitFor({ state: "attached" });
}

test("a correction overtaken by somebody else keeps what was typed and can still be saved", async ({ page }) => {
	const stamp = Date.now();
	const memory = await record(page, `Exports run at two ${stamp}`);
	const said = page.getByRole("textbox", { name: "What holds" });

	await page.goto(at(`/memories/${memory.id}/edit`));
	await ready(page);
	await said.fill(`Exports run at four ${stamp}`);
	await writeAs(page, "put", `/memories/${memory.id}`, {
		...about(`Exports run at three ${stamp}`),
		expectedVersion: memory.version,
	});
	await page.getByRole("button", { name: "Save the correction" }).click();

	await expect(page.getByText(`Exports run at three ${stamp}`)).toBeVisible();
	await expect(said).toHaveValue(`Exports run at four ${stamp}`);
	await page.getByRole("button", { name: "Save mine over it" }).click();
	await expect(page).toHaveURL(new RegExp(`/memories/${memory.id}$`));
	await expect(page.getByRole("heading", { name: `Exports run at four ${stamp}`, level: 2 })).toBeVisible();
});

test("a refused withdrawal says so in the question that asked for it", async ({ page }) => {
	const memory = await record(page, `Backups are kept for a month ${Date.now()}`);
	const asked = page.getByRole("alertdialog");

	await page.goto(at(`/memories/${memory.id}`));
	await ready(page);
	await refuse(page, /\/withdraw$/);
	await page.getByRole("button", { name: "Withdraw" }).click();
	await asked.getByRole("button", { name: "Withdraw" }).click();
	await expect(asked.getByText("That did not go through")).toBeVisible();

	await page.unroute(/\/withdraw$/);
	await asked.getByRole("button", { name: "Withdraw" }).click();
	await expect(asked).toBeHidden();
	await expect(page.getByText("This memory is withdrawn")).toBeVisible();

	await page.goto(at(`/memories/${memory.id}/history`));
	await ready(page);
	await expect(page.getByText("Version 2", { exact: true })).toBeVisible();
	await page.getByRole("list", { name: "Changes" }).getByRole("link").last().click();
	await expect(page.getByText("Version 1", { exact: true })).toBeVisible();
});

test("a correction whose submission never lands gives its words back", async ({ page }) => {
	const memory = await record(page, `Deploys freeze on Fridays ${Date.now()}`);
	const said = page.getByRole("textbox", { name: "What holds" });
	const editing = new RegExp(`/memories/${memory.id}/edit`);

	await page.goto(at(`/memories/${memory.id}/edit`));
	await ready(page);
	await said.fill("Deploys freeze on Thursdays");
	await page.route(editing, (route) =>
		route.request().method() === "POST" ? route.abort("connectionfailed") : route.fallback()
	);
	await page.getByRole("button", { name: "Save the correction" }).click();
	await expect(page.getByText("Couldn’t reach the server")).toBeVisible();
	await expect(said).toBeEnabled();
	await expect(said).toHaveValue("Deploys freeze on Thursdays");

	await page.unroute(editing);
	await page.getByRole("button", { name: "Save the correction" }).click();
	await expect(page).toHaveURL(new RegExp(`/memories/${memory.id}$`));
});
