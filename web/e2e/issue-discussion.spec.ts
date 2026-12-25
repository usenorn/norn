import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold, raised, undo, writeAs } from "./queues";

const origin = `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`;
const headers = { origin, referer: `${origin}/` };

function issuePath(index: number, rest: string): string {
	return `/v1/workspaces/${fixture().workspaceId}/issues/${fixture().issues[index].id}${rest}`;
}

async function write(page: Page, method: "post", path: string, data: object) {
	const answer = await page.request[method](path, { headers, data });

	expect(answer.ok(), await answer.text()).toBe(true);

	return (await answer.json()) as { id: string };
}

async function refuse(page: Page, pattern: string, method: string) {
	await page.route(pattern, async (route) => {
		if (route.request().method() !== method) return route.fallback();

		await route.fulfill({
			status: 500,
			contentType: "application/problem+json",
			body: JSON.stringify({ title: "Internal", status: 500 }),
		});
	});
}

test("a comment, a reaction to it and its removal each settle without reloading the issue", async ({
	page,
}) => {
	const said = `Checked the ledger ${Date.now()}`;

	await page.goto(at(`/issues/${fixture().issues[2].reference}`));

	const composer = page.getByRole("textbox", { name: "Write a comment" });

	await composer.click();
	await page.keyboard.type(said);
	await page.getByRole("button", { name: "Comment", exact: true }).click();

	const comment = page.locator("li[id^='comment-']").filter({ hasText: said });

	await expect(comment).toHaveCount(1);
	await expect(composer).not.toContainText(said);
	await page.waitForLoadState("networkidle");

	const reads: string[] = [];

	page.on("request", (request) => {
		if (request.url().includes("__data.json")) reads.push(request.url());
	});

	await comment.getByRole("button", { name: "React" }).click();
	await page.getByRole("menuitem", { name: /Agree/ }).click();
	await expect(comment.getByRole("button", { name: "Agree (1)" })).toHaveAttribute(
		"aria-pressed",
		"true"
	);
	expect(reads).toEqual([]);

	const id = await comment.getAttribute("id");

	await refuse(page, "**/reactions/*", "DELETE");
	await comment.getByRole("button", { name: "Agree (1)" }).click();
	await expect(comment.getByRole("alert")).toBeVisible();
	await expect(comment.getByRole("button", { name: "Agree (1)" })).toBeVisible();

	await comment.getByRole("button", { name: "Delete" }).click();
	await expect(comment).toHaveCount(1);
	await page.getByRole("button", { name: "Delete comment" }).click();
	await expect(page.locator(`#${id}`)).toContainText("This comment was deleted.");
	await expect(comment).toHaveCount(0);
});

test("a reaction taken back while it is still saving ends up off", async ({ page }) => {
	const said = `Quick ${Date.now()}`;

	await write(page, "post", issuePath(2, "/comments"), { body: said });

	await page.goto(at(`/issues/${fixture().issues[2].reference}`));

	const comment = page.locator("li[id^='comment-']").filter({ hasText: said });
	const release = await hold(page, /\/reactions\/up$/);
	const agreed = comment.getByRole("button", { name: "Agree (1)" });

	await comment.getByRole("button", { name: "React" }).click();
	await page.getByRole("menuitem", { name: /Agree/ }).click();
	await expect(agreed).toBeVisible();
	await agreed.click();
	await expect(agreed).toHaveCount(0);

	const removed = page.waitForResponse((answer) => answer.request().method() === "DELETE");

	release();
	expect((await removed).ok()).toBe(true);
	await expect(agreed).toHaveCount(0);
	await page.reload();
	await expect(comment).toBeVisible();
	await expect(agreed).toHaveCount(0);
});

test("an unlinked issue leaves at once and undo brings it back", async ({ page }) => {
	const stamp = Date.now();
	const subject = await raised(page, `Linked ${stamp}`);
	const other = await raised(page, `Counterpart ${stamp}`);

	await writeAs(page, "post", `/issues/${subject.id}/relations`, {
		kind: "relates_to",
		issueId: other.id,
	});
	await page.goto(at(`/issues/${subject.reference}`));

	const unlink = page.getByRole("button", { name: `Unlink ${other.reference}` });

	await unlink.click();
	await expect(unlink).toHaveCount(0);

	await undo(page);
	await expect(unlink).toHaveCount(1);

	await page.reload();
	await expect(unlink).toHaveCount(1);
});

test("an answer that could not be saved keeps what was written", async ({ page }) => {
	const subject = await raised(page, `Questioned ${Date.now()}`);

	await writeAs(page, "post", `/issues/${subject.id}/questions`, {
		question: "Which ledger is authoritative?",
		default: "The billing one",
	});
	await refuse(page, "**/questions/*/answer", "POST");
	await page.goto(at(`/issues/${subject.reference}`));

	await page.getByRole("button", { name: "Answer this" }).click();

	const answer = page.getByRole("textbox", { name: "Your answer" });

	await answer.fill("The finance ledger, always");
	await page.getByRole("button", { name: "Answer", exact: true }).click();

	await expect(page.getByText("Couldn’t save your answer")).toBeVisible();
	await expect(answer).toHaveValue("The finance ledger, always");

	await page.unroute("**/questions/*/answer");
	await page.getByRole("button", { name: "Answer", exact: true }).click();
	await expect(answer).toHaveCount(0);
	await expect(page.getByText("The finance ledger, always")).toBeVisible();
});

test("a file waiting on the main comment survives a reply being posted", async ({ page }) => {
	const stamp = Date.now();

	await write(page, "post", issuePath(1, "/comments"), { body: `Start of it ${stamp}` });
	await page.goto(at(`/issues/${fixture().issues[1].reference}`));

	const composer = page
		.getByRole("group")
		.filter({ has: page.getByRole("textbox", { name: "Write a comment" }) })
		.last();
	const chooser = page.waitForEvent("filechooser");

	await composer.getByRole("textbox", { name: "Write a comment" }).click();
	await composer.getByRole("button", { name: /attach/i }).click();
	await (await chooser).setFiles({
		name: `notes-${stamp}.txt`,
		mimeType: "text/plain",
		buffer: Buffer.from("the numbers"),
	});

	const waiting = composer.getByText(`notes-${stamp}.txt`);

	await expect(waiting).toBeVisible();

	const comment = page.locator("li[id^='comment-']").filter({ hasText: `Start of it ${stamp}` }).first();

	await comment.getByRole("button", { name: "Reply" }).first().click();
	await comment.getByRole("textbox").click();
	await page.keyboard.type("Answering first");
	await comment.getByRole("button", { name: "Reply", exact: true }).last().click();
	await expect(comment.getByRole("textbox")).toHaveCount(0);
	await expect(comment.getByText("Answering first")).toBeVisible();
	await expect(waiting).toBeVisible();
});

test("a comment that may have gone through is kept with a warning, not an invitation to repeat it", async ({
	page,
}) => {
	const said = `Dropped on the way ${Date.now()}`;

	await page.goto(at(`/issues/${fixture().issues[4].reference}`));

	const composer = page.getByRole("textbox", { name: "Write a comment" });

	await composer.click();
	await page.keyboard.type(said);
	await page.route("**/comments", async (route) => {
		if (route.request().method() !== "POST") return route.fallback();

		await route.fetch();
		await route.abort();
	});
	await page.getByRole("button", { name: "Comment", exact: true }).click();

	await expect(page.getByText(/We could not tell whether this was posted/)).toBeVisible();
	await expect(composer).toContainText(said);
	await expect(page.locator("li[id^='comment-']").filter({ hasText: said })).toHaveCount(1);
});
