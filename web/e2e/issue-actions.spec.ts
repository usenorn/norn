import { expect, test, type Page } from "@playwright/test";
import { at, fixture, ordinaryStatePath } from "./fixture";
import { hold, refuse, writeAs, type Filed } from "./queues";

const origin = `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`;

function raise(page: Page, title: string, more: object = {}): Promise<Filed> {
	return writeAs<Filed>(page, "post", "/issues", { teamId: fixture().teamId, title, ...more });
}

const toast = (page: Page) => page.getByRole("region", { name: /Notifications/ });

test("evidence is filed and taken back in place, and a refusal keeps what was typed", async ({ page }) => {
	const issue = await raise(page, `Criteria ${Date.now()}`, {
		descriptionDoc: {
			type: "doc",
			content: [
				{
					type: "taskList",
					content: [
						{
							type: "taskItem",
							attrs: { id: "export-writes", checked: false },
							content: [
								{ type: "paragraph", content: [{ type: "text", text: "The export writes a file" }] },
							],
						},
					],
				},
			],
		},
	});

	await page.goto(at(`/issues/${issue.reference}`));
	await page.getByRole("button", { name: "Add evidence" }).click();
	await page.getByRole("button", { name: "File it" }).click();
	await expect(page.getByText("Say what the evidence is.")).toBeVisible();

	const label = page.getByRole("textbox", { name: "What it is" });

	await label.fill("TestExportWritesAFile");
	await page.getByRole("textbox", { name: "Where the run can be read" }).fill("https://ci.example/1");

	await refuse(page, /\/criteria$/, 403);
	await page.getByRole("button", { name: "File it" }).click();
	await expect(page.getByText("You may not change the evidence on this issue.")).toBeVisible();
	await expect(label).toHaveValue("TestExportWritesAFile");
	await page.unroute(/\/criteria$/);

	await page.getByRole("button", { name: "File it" }).click();
	await expect(page.getByText("1 of 1 proven")).toBeVisible();

	await page.getByRole("button", { name: "Take back TestExportWritesAFile" }).click();
	await page.getByRole("alertdialog").getByRole("button", { name: "Take it back" }).click();
	await expect(page.getByText("0 of 1 proven")).toBeVisible();
	await page.reload();
	await expect(page.getByText("0 of 1 proven")).toBeVisible();
});

test("a sub-issue is raised under its parent in one request and appears without a reload", async ({ page }) => {
	const parent = await raise(page, `Parent ${Date.now()}`);
	const title = `Child ${Date.now()}`;
	const sent: string[] = [];

	await page.goto(at(`/issues/${parent.reference}`));
	page.on("request", (request) => {
		const { pathname } = new URL(request.url());

		if (request.method() === "POST" && /\/(issues|parent)$/.test(pathname)) sent.push(pathname);
	});

	await page.getByRole("button", { name: "Sub-issue" }).click();

	const dialog = page.getByRole("dialog");

	await dialog.getByRole("textbox", { name: "Title" }).fill(title);
	await dialog.getByRole("button", { name: /create/i }).click();
	await expect(page.getByRole("link", { name: new RegExp(title) }).first()).toBeVisible();
	expect(sent).toHaveLength(1);

	await page.reload();
	await expect(page.getByRole("link", { name: new RegExp(title) }).first()).toBeVisible();
});

test("paused git automation shows at once and is still paused after a reload", async ({ page }) => {
	const issue = await raise(page, `Automation ${Date.now()}`);
	const menu = page.getByRole("button", { name: "More on this issue" });

	await page.goto(at(`/issues/${issue.reference}`));
	await menu.click();
	await page.getByRole("menuitem", { name: "Pause git automation" }).click();
	await expect(toast(page).getByText(/Git automation is paused/)).toBeVisible();

	await page.reload();
	await menu.click();
	await expect(page.getByRole("menuitem", { name: "Resume git automation" })).toBeVisible();
});

test("duplicating says so while it runs, then opens the copy", async ({ page }) => {
	const issue = await raise(page, `Original ${Date.now()}`);

	await page.goto(at(`/issues/${issue.reference}`));

	const release = await hold(page, /\/issues$/);

	await page.getByRole("button", { name: "More on this issue" }).click();
	await page.getByRole("menuitem", { name: "Duplicate issue" }).click();
	await expect(toast(page).getByText(`Duplicating ${issue.reference}…`)).toBeVisible();
	release();
	await expect(page.getByText(`${issue.title} (copy)`).first()).toBeVisible();
	await expect(page).not.toHaveURL(new RegExp(`${issue.reference}$`));
});

test("converting to a sub-issue reveals the parent field on a phone", async ({ page }) => {
	const issue = await raise(page, `Narrow ${Date.now()}`);

	await page.setViewportSize({ width: 360, height: 740 });
	await page.goto(at(`/issues/${issue.reference}`));
	await page.getByRole("button", { name: "More on this issue" }).click();
	await page.getByRole("menuitem", { name: "Convert to sub-issue" }).click();
	await expect(page.locator('[data-property="Parent"]:visible')).toBeVisible();
	await expect(page.getByPlaceholder(/search|issue/i).last()).toBeVisible();
});

test("description history can be asked for again, and an old version is put back in place", async ({ page, browser }) => {
	const other = await browser.newContext({ storageState: ordinaryStatePath, baseURL: origin });
	const issue = await raise(await other.newPage(), `History ${Date.now()}`, {
		description: "First wording",
	});

	await other.close();

	const answer = await page.request.patch(
		`/v1/workspaces/${fixture().workspaceId}/issues/${issue.id}`,
		{
			headers: { origin },
			data: { expectedVersion: 1, description: "Second wording" },
		}
	);

	expect(answer.ok(), await answer.text()).toBe(true);
	await page.goto(at(`/issues/${issue.reference}`));
	await page.route(/description\/revisions$/, (route) => route.abort());
	await page.getByRole("button", { name: "More on this issue" }).click();
	await page.getByRole("menuitem", { name: "Description history" }).click();

	const dialog = page.getByRole("dialog");

	await expect(dialog.getByText("Couldn’t load the history of this description")).toBeVisible();
	await page.unroute(/description\/revisions$/);
	await dialog.getByRole("button", { name: "Try again" }).click();
	await dialog.getByRole("list", { name: "Versions" }).getByRole("button").last().click();
	await expect(dialog.getByText("First wording")).toBeVisible();
	await dialog.getByRole("button", { name: "Put this back" }).click();
	await expect(dialog).toBeHidden();
	await expect(page.getByText("First wording")).toBeVisible();
});

test("a hidden properties panel comes back when one of its fields is asked for", async ({ page }) => {
	const issue = await raise(page, `Hidden panel ${Date.now()}`);

	await page.setViewportSize({ width: 1440, height: 900 });
	await page.goto(at(`/issues/${issue.reference}`));
	await page.getByRole("button", { name: "More on this issue" }).click();
	await page.keyboard.press("Escape");

	const panel = page.getByRole("complementary", { name: "Issue properties" });
	const handle = page.getByRole("separator", { name: "Issue properties width" });
	const grip = (await handle.boundingBox())!;

	await page.mouse.move(grip.x + grip.width / 2, grip.y + 200);
	await page.mouse.down();
	await page.mouse.move(1438, grip.y + 200, { steps: 8 });
	await page.mouse.up();
	await expect(panel).toBeHidden();

	await page.getByRole("button", { name: "More on this issue" }).click();
	await page.getByRole("menuitem", { name: "Convert to sub-issue" }).click();
	await expect(panel).toBeVisible();
	await expect(page.getByPlaceholder(/search|issue/i).last()).toBeVisible();
});

test("labels that were refused say so beside the field", async ({ page }) => {
	const issue = await raise(page, `Labelled ${Date.now()}`);

	await page.goto(at(`/issues/${issue.reference}`));
	await page.getByRole("button", { name: "More on this issue" }).click();
	await page.keyboard.press("Escape");
	await refuse(page, /\/labels$/, 403);
	await page.locator('[data-property="Labels"]:visible').first().click();
	await page.getByRole("option", { name: "Bug" }).first().click();
	await page.keyboard.press("Escape");

	await expect(
		page.getByRole("complementary", { name: "Issue properties" }).getByRole("alert")
	).toBeInViewport();
});
