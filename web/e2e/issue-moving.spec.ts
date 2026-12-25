import { expect, test, type Page } from "@playwright/test";
import { editDescription } from "./description";
import { at, fixture, statePath } from "./fixture";
import { refuse, undo, writeAs, type Filed } from "./queues";

const oneIssue = /\/v1\/workspaces\/[^/]+\/issues\/[^/]+$/;

type Written = { path: string; body: Record<string, unknown> | null };

const teamKey = "MOV";

let teamId = "";

test.beforeAll(async ({ browser }) => {
	const context = await browser.newContext({
		storageState: statePath,
		baseURL: `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`,
	});
	const page = await context.newPage();
	const listed = await page.request.get(`/v1/workspaces/${fixture().workspaceId}/teams`);
	const teams = (await listed.json()) as { id: string; key: string }[];

	teamId =
		teams.find((team) => team.key === teamKey)?.id ??
		(await writeAs<{ id: string }>(page, "post", "/teams", { key: teamKey, name: "Moving" })).id;

	await context.close();
});

function raise(page: Page, title: string, more: object = {}): Promise<Filed> {
	return writeAs<Filed>(page, "post", "/issues", { teamId, title, ...more });
}

async function pair(page: Page): Promise<{ first: Filed; second: Filed }> {
	const stamp = Date.now();

	return {
		first: await raise(page, `First ${stamp}`),
		second: await raise(page, `Second ${stamp}`),
	};
}

async function read(page: Page, issue: Filed) {
	const answer = await page.request.get(
		`/v1/workspaces/${fixture().workspaceId}/issues/${issue.id}`
	);

	expect(answer.ok(), await answer.text()).toBe(true);

	return (await answer.json()) as {
		title: string;
		status: string;
		description?: string;
		state: { category: string };
	};
}

function writes(page: Page): Written[] {
	const seen: Written[] = [];

	page.on("request", (request) => {
		const { pathname } = new URL(request.url());

		if (request.method() !== "GET" && /\/v1\/.*\/issues\//.test(pathname)) {
			seen.push({ path: pathname, body: request.postDataJSON() as Written["body"] });
		}
	});

	return seen;
}

async function shows(page: Page, reference: string) {
	await expect(page).toHaveTitle(new RegExp(`^${reference} `));
}

async function fromTheList(page: Page, issue: Filed) {
	await page.goto(at(`/teams/${teamKey}/issues`));
	await page.getByRole("link", { name: issue.title, exact: true }).first().click();
	await shows(page, issue.reference);
	await expect(page.getByRole("button", { name: "More on this issue" })).toBeVisible();
	await expect(page.getByRole("textbox", { name: "Write a comment" })).toBeVisible();
}

async function step(page: Page, from: Filed): Promise<"j" | "k"> {
	const next = page.getByRole("link", { name: "Next issue" });
	const forward = (await next.getAttribute("href").catch(() => null)) !== null;

	await page.keyboard.press(forward ? "j" : "k");
	await expect(page).not.toHaveTitle(new RegExp(`^${from.reference} `));
	await expect(page.getByRole("textbox", { name: "Write a comment" })).toBeVisible();

	return forward ? "k" : "j";
}

test("a description left before it saved is saved to the issue it was written on", async ({ page }) => {
	const { first, second } = await pair(page);

	await page.goto(at(`/issues/${second.reference}`));
	await shows(page, second.reference);
	await page.locator("#svelte-announcer").waitFor({ state: "attached" });
	await page.evaluate((href) => {
		const link = Object.assign(document.createElement("a"), { href, textContent: "Over there" });

		document.querySelector("main")?.prepend(link);
	}, at(`/issues/${first.reference}`));
	await page.getByRole("link", { name: "Over there" }).click();
	await shows(page, first.reference);

	const sent = writes(page);

	const description = await editDescription(page);

	await description.click();
	await page.keyboard.type("Only about the first");
	await expect(description).toHaveText("Only about the first");
	await page.goBack();
	await shows(page, second.reference);
	await expect(page.getByRole("textbox", { name: "Description" })).toHaveCount(0);

	await expect.poll(async () => (await read(page, first)).description).toContain("Only about the first");
	await page.waitForTimeout(1500);
	expect((await read(page, second)).description ?? "").toBe("");
	expect(sent.every((write) => write.path.includes(first.id))).toBe(true);
});

test("a title being renamed stays with its issue", async ({ page }) => {
	const { first, second } = await pair(page);

	await fromTheList(page, first);
	await page.locator('button[title="Click to rename"]').first().click();
	await page.locator("#issue-edit-form input").first().fill("Half a new name");

	await page.goBack();
	await page.getByRole("link", { name: second.title }).first().click();
	await shows(page, second.reference);
	await expect(page.locator("#issue-edit-form input")).toHaveCount(0);

	await page.goBack();
	await page.getByRole("link", { name: first.title, exact: true }).first().click();
	await shows(page, first.reference);
	await expect(page.locator("#issue-edit-form input").first()).toHaveValue("Half a new name");
	expect((await read(page, first)).title).toBe(first.title);
});

test("finishing anyway is only ever offered on the issue that was asked about", async ({ page }) => {
	const { first } = await pair(page);

	await raise(page, `Still open ${Date.now()}`, { parentId: first.id });
	await fromTheList(page, first);
	await page.locator('button[data-property="Status"]').first().click();
	await page.getByRole("option", { name: "Done" }).first().click();

	const anyway = page.getByRole("button", { name: "Finish it anyway" });

	await expect(anyway).toBeVisible();

	const sent = writes(page);
	const back = await step(page, first);

	await expect(anyway).toHaveCount(0);
	await page.keyboard.press(back);
	await shows(page, first.reference);
	await expect(anyway).toHaveCount(0);
	expect(sent).toEqual([]);
	expect((await read(page, first)).state.category).not.toBe("complete");
});

test("an unsent comment waits on its own issue", async ({ page }) => {
	const { first } = await pair(page);
	const composer = page.getByRole("textbox", { name: "Write a comment" });

	await fromTheList(page, first);
	await composer.click();
	await page.keyboard.type("Not finished with this");
	await composer.blur();

	const back = await step(page, first);

	await expect(composer).not.toContainText("Not finished with this");
	await page.keyboard.press(back);
	await shows(page, first.reference);
	await expect(composer).toContainText("Not finished with this");

	const posted = page.waitForRequest(
		(request) => request.method() === "POST" && request.url().endsWith("/comments")
	);

	await page.getByRole("button", { name: "Comment", exact: true }).click();
	expect((await posted).url()).toContain(first.id);
	await expect(
		page.locator("li[id^='comment-']").filter({ hasText: "Not finished with this" })
	).toHaveCount(1);
	await expect(composer).not.toContainText("Not finished with this");
});

test("a refused delegation keeps the brief", async ({ page }) => {
	const first = await raise(page, `Handed over ${Date.now()}`, { assigneeId: fixture().accountId });

	await writeAs(page, "post", "/agents", {
		name: `keeper-${Date.now()}`,
		scopes: ["issue:read"],
		allTeams: true,
		scope: "workspace",
	});
	await page.goto(at(`/issues/${first.reference}`));
	await page.getByRole("button", { name: "Hand it to an agent" }).first().click();

	const dialog = page.getByRole("dialog");
	const brief = dialog.getByRole("textbox", { name: "What it is being asked to do" });

	await dialog.getByRole("button", { name: "Agent" }).click();
	await page.getByRole("option").first().click();
	await brief.fill("Prove it with the failing test first");
	await refuse(page, /\/delegation$/, 403);
	await dialog.locator('button[type="submit"]').click();

	await expect(dialog.getByText("You may not hand this issue to an agent.")).toBeVisible();
	await expect(brief).toHaveValue("Prove it with the failing test first");
	await expect(dialog.getByText("Choose an agent")).toHaveCount(0);
});

test("undo restores the archived issue after moving to another one", async ({ page }) => {
	const { first } = await pair(page);

	await fromTheList(page, first);
	await page.getByRole("button", { name: "More on this issue" }).click();
	await page.getByRole("menuitem", { name: "Archive issue" }).click();
	await expect(page.getByText(`${first.reference} is archived.`)).toBeVisible();

	const sent = writes(page);

	await step(page, first);
	await undo(page);

	await expect.poll(async () => (await read(page, first)).status).toBe("active");
	expect(sent.every((write) => write.path.includes(first.id))).toBe(true);
	await expect(page.getByText(`${first.reference} is back.`)).toBeVisible();
});

test("a saved description shows at once, and a refused one is kept with a way to try again", async ({
	page,
}) => {
	const { first } = await pair(page);

	await page.goto(at(`/issues/${first.reference}`));
	await refuse(page, oneIssue, 500);
	const description = await editDescription(page);

	await description.click();
	await page.keyboard.type("Words worth keeping");
	await page.keyboard.press("Escape");

	await expect(page.getByText("You have unsaved changes to this description.")).toBeVisible();
	await page.unroute(oneIssue);
	await page.getByRole("button", { name: /Try again|Retry/ }).first().click();
	await expect.poll(async () => (await read(page, first)).description).toContain("Words worth keeping");
	await expect(page.getByText("You have unsaved changes to this description.")).toHaveCount(0);
	await expect(page.getByText("Words worth keeping").first()).toBeVisible();
});
