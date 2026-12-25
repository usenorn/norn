import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";

async function choose(page: Page, property: string, option: string) {
	await page.locator(`button[data-property="${property}"]`).first().click();
	await page.getByRole("option", { name: option }).first().click();
}

const patches = (page: Page, answer: (sent: number) => Promise<void> | void) => {
	const versions: number[] = [];

	return page
		.route("**/v1/workspaces/*/issues/*", async (route) => {
			if (route.request().method() !== "PATCH") return route.continue();

			versions.push((route.request().postDataJSON() as { expectedVersion: number }).expectedVersion);
			await answer(versions.length);
			await route.continue();
		})
		.then(() => versions);
};

test("a property on an open issue changes before the server answers, and a second one waits its turn", async ({
	page,
}) => {
	let release = () => {};
	const held = new Promise<void>((settle) => (release = settle));
	const versions = await patches(page, (sent) => (sent === 1 ? held : undefined));
	let saved = 0;

	page.on("response", (response) => {
		if (response.request().method() === "PATCH" && response.ok()) saved += 1;
	});

	await page.goto(at(`/issues/${fixture().issues[3].reference}`));

	const priority = page.locator('button[data-property="Priority"]').first();

	await choose(page, "Priority", "Low");
	await expect(priority).toHaveAccessibleName("Priority: Low");

	await choose(page, "Priority", "Medium");
	await expect(priority).toHaveAccessibleName("Priority: Medium");
	expect(versions).toHaveLength(1);

	release();

	await expect.poll(() => versions.length).toBe(2);
	expect(versions[1]).toBe(versions[0] + 1);
	await expect.poll(() => saved).toBe(2);

	await page.reload();
	await expect(priority).toHaveAccessibleName("Priority: Medium");
	await expect(page.getByText("Someone got there first")).toHaveCount(0);
});

test("a refused property goes back, and the reason is brought into view", async ({ page }) => {
	await page.goto(at(`/issues/${fixture().issues[4].reference}`));

	const priority = page.locator('button[data-property="Priority"]').first();

	await expect(priority).toHaveAccessibleName(/^Priority: /);

	const before = (await priority.getAttribute("aria-label")) ?? "";
	const other = before === "Priority: Urgent" ? "Low" : "Urgent";

	await page.route("**/v1/workspaces/*/issues/*", async (route) => {
		if (route.request().method() !== "PATCH") return route.continue();

		await route.fulfill({
			status: 403,
			contentType: "application/problem+json",
			body: JSON.stringify({ code: "issue_forbidden", title: "Forbidden", status: 403 }),
		});
	});

	await choose(page, "Priority", other);

	await expect(page.getByText("You do not have permission to change this issue.")).toBeInViewport();
	await expect(priority).toHaveAccessibleName(before);
});
