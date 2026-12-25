import { expect, test } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold, writeAs, type Filed } from "./queues";

const lists = /\/_app\/remote\/.*openProjects/;

test("the project list is asked for on opening the picker, and a pick is kept", async ({ page }) => {
	const stamp = Date.now();
	const name = `Harbour ${stamp}`;
	const issue = await writeAs<Filed>(page, "post", "/issues", {
		teamId: fixture().teamId,
		title: `Needs a project ${stamp}`,
	});
	await writeAs(page, "post", "/projects", { slug: `harbour-${stamp}`, name });

	const asked: string[] = [];
	page.on("request", (request) => {
		if (lists.test(request.url())) asked.push(request.url());
	});

	const release = await hold(page, lists, { reads: true });

	await page.goto(at(`/issues/${issue.reference}`));
	const field = page.getByRole("button", { name: "Project: No project" });
	await expect(field).toBeVisible();
	await page.waitForLoadState("networkidle").catch(() => {});
	expect(asked).toHaveLength(0);

	await field.click();
	await expect(page.getByRole("option", { name: "Loading…" })).toBeDisabled();
	release();
	await page.getByPlaceholder("Move to project…").fill(name);

	const saved = page.waitForResponse((answer) => answer.request().method() === "PATCH" && answer.ok());
	await page.getByRole("option", { name }).click();
	await expect(page.getByRole("button", { name: `Project: ${name}` })).toBeVisible();
	await saved;

	await page.reload();
	await expect(page.getByRole("button", { name: `Project: ${name}` })).toBeVisible();
});

test("a project list that fails says so, and opening it again tries again", async ({ page }) => {
	const issue = fixture().issues[0];

	await page.route(lists, (route) => route.abort());
	await page.goto(at(`/issues/${issue.reference}`));

	const field = page.getByRole("button", { name: /^Project: / });

	await expect(async () => {
		await field.click();
		await expect(page.getByPlaceholder("Move to project…")).toBeVisible({ timeout: 1_000 });
	}).toPass();
	await expect(page.getByRole("option", { name: "The list could not be loaded" })).toBeVisible();
	await page.keyboard.press("Escape");

	await page.unroute(lists);
	await field.click();
	await expect(page.getByRole("option", { name: "The list could not be loaded" })).toHaveCount(0);
	await expect(page.getByRole("option", { name: "Loading…" })).toHaveCount(0);
});
