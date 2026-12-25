import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";

const priorityOf = (page: Page, reference: string) =>
	page.locator(`button[aria-label="Change priority on ${reference}"] svg`).first();

async function setPriority(page: Page, reference: string, name: string) {
	await page.locator(`button[aria-label="Change priority on ${reference}"]`).click();
	await page.getByRole("option", { name: `${name} ${name}` }).click();
}

test.describe("an optimistic change", () => {
	test("goes back when the server refuses it, and says why", async ({ page }) => {
		const target = fixture().issues[0].reference;

		await page.goto(at(`/teams/${fixture().teamKey}/issues`));
		await expect(priorityOf(page, target)).toHaveAttribute("aria-label", "Urgent");

		await page.route("**/v1/workspaces/*/issues/*", async (route) => {
			if (route.request().method() !== "PATCH") return route.continue();

			await route.fulfill({
				status: 409,
				contentType: "application/problem+json",
				body: JSON.stringify({ code: "issue_stale", title: "Stale", status: 409 }),
			});
		});

		await setPriority(page, target, "Low");

		await expect(page.getByText(/changed something while you were editing/)).toBeVisible();
		await expect(priorityOf(page, target)).toHaveAttribute("aria-label", "Urgent");
	});

	test("reports an outcome nobody can know rather than claiming nothing changed", async ({
		page,
	}) => {
		const target = fixture().issues[1].reference;

		await page.goto(at(`/teams/${fixture().teamKey}/issues`));

		await page.route("**/v1/workspaces/*/issues/*", async (route) => {
			if (route.request().method() !== "PATCH") return route.continue();

			await route.fulfill({
				status: 500,
				contentType: "application/problem+json",
				body: JSON.stringify({ title: "Internal", status: 500 }),
			});
		});

		await setPriority(page, target, "Low");

		await expect(page.getByText(/could not tell whether that went through/)).toBeVisible();
	});

	test("undo says so when it is refused, and leaves the change standing", async ({ page }) => {
		const target = fixture().issues[2].reference;

		await page.goto(at(`/teams/${fixture().teamKey}/issues`));
		await setPriority(page, target, "Low");

		await expect(priorityOf(page, target)).toHaveAttribute("aria-label", "Low");

		await page.route("**/v1/workspaces/*/issues/*", async (route) => {
			if (route.request().method() !== "PATCH") return route.continue();

			await route.fulfill({
				status: 403,
				contentType: "application/problem+json",
				body: JSON.stringify({ code: "issue_forbidden", title: "Forbidden", status: 403 }),
			});
		});

		await page.getByRole("button", { name: "Undo" }).click();

		await expect(page.getByText(/do not have permission/)).toBeVisible();
		await expect(priorityOf(page, target)).toHaveAttribute("aria-label", "Low");
	});

	test("a second change to the same issue waits its turn instead of being dropped", async ({
		page,
	}) => {
		const target = fixture().issues[2].reference;
		const sent: string[] = [];

		await page.goto(at(`/teams/${fixture().teamKey}/issues`));

		await page.route("**/v1/workspaces/*/issues/*", async (route) => {
			if (route.request().method() !== "PATCH") return route.continue();

			sent.push(route.request().postDataJSON().priority);
			await new Promise((settle) => setTimeout(settle, 700));
			await route.continue();
		});

		await setPriority(page, target, "Medium");
		await expect(priorityOf(page, target)).toHaveAttribute("aria-label", "Medium", { timeout: 400 });

		await setPriority(page, target, "High");
		await expect(priorityOf(page, target)).toHaveAttribute("aria-label", "High", { timeout: 400 });

		await expect.poll(() => sent).toEqual(["medium", "high"]);
		await page.waitForLoadState("networkidle");
		await expect(priorityOf(page, target)).toHaveAttribute("aria-label", "High");

		await page.unrouteAll({ behavior: "wait" });
		await page.reload();
		await expect(priorityOf(page, target)).toHaveAttribute("aria-label", "High");
	});
});

test("deleting a selection asks first, and a refusal stays in the dialog", async ({ page }) => {
	const target = fixture().issues[1].reference;
	const asked: unknown[] = [];

	await page.goto(at(`/teams/${fixture().teamKey}/issues`));
	await page.route("**/v1/workspaces/*/issues/bulk", async (route) => {
		asked.push(route.request().postDataJSON().change);

		await route.fulfill({
			status: 403,
			contentType: "application/problem+json",
			body: JSON.stringify({ code: "issue_forbidden", title: "Forbidden", status: 403 }),
		});
	});

	const row = page
		.locator("[data-issue]")
		.filter({ has: page.getByText(target, { exact: true }) });

	await row.hover();
	await row.getByRole("checkbox", { name: `Select ${target}` }).click();
	await page.getByRole("button", { name: "More bulk actions" }).click();
	await page.getByRole("menuitem", { name: "Delete" }).click();

	const dialog = page.getByRole("alertdialog", { name: "Delete 1 issue?" });

	await expect(dialog).toBeVisible();
	expect(asked).toEqual([]);

	await dialog.getByRole("button", { name: "Delete" }).click();
	await expect(dialog.getByText(/do not have permission/)).toBeVisible();
	expect(asked).toEqual([{ status: "pending_deletion" }]);

	await dialog.getByRole("button", { name: "Cancel" }).click();
	await expect(row).toBeVisible();
	await expect(page.getByText("1 selected")).toBeVisible();
});

test("a saved view confirms itself and links to what was saved", async ({ page }) => {
	const name = `Low first ${Date.now()}`;

	await page.goto(at(`/teams/${fixture().teamKey}/issues?priority=low`));
	await page.getByRole("button", { name: "Save as view" }).click();
	await page.getByRole("button", { name: "Save view" }).click();
	await expect(page.getByText("Name this view.")).toBeVisible();

	await page.getByLabel("Save what you are looking at, for yourself").fill(name);
	await page.getByRole("button", { name: "Save view" }).click();
	await expect(page.getByText(`Saved ${name}`)).toBeVisible();
	await expect(page.getByRole("button", { name: "Save view" })).toHaveCount(0);
});
