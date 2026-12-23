import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";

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

	await refuse(page, "**/reactions/*", "DELETE");
	await comment.getByRole("button", { name: "Agree (1)" }).click();
	await expect(page.getByText("Couldn’t update the discussion")).toBeVisible();
	await expect(comment.getByRole("button", { name: "Agree (1)" })).toBeVisible();

	await comment.getByRole("button", { name: "Delete" }).click();
	await expect(comment).toHaveCount(1);
	await page.getByRole("button", { name: "Delete comment" }).click();
	await expect(page.getByText("This comment was deleted.")).toBeVisible();
	await expect(comment).toHaveCount(0);
});

test("an unlinked issue leaves at once and undo brings it back", async ({ page }) => {
	const other = fixture().issues[1];

	await write(page, "post", issuePath(0, "/relations"), { kind: "relates_to", issueId: other.id });
	await page.goto(at(`/issues/${fixture().issues[0].reference}`));

	const unlink = page.getByRole("button", { name: `Unlink ${other.reference}` });

	await unlink.click();
	await expect(unlink).toHaveCount(0);

	await page.getByRole("button", { name: "Undo" }).click();
	await expect(unlink).toHaveCount(1);

	await page.reload();
	await expect(unlink).toHaveCount(1);
});

test("an answer that could not be saved keeps what was written", async ({ page }) => {
	await write(page, "post", issuePath(3, "/questions"), {
		question: "Which ledger is authoritative?",
		default: "The billing one",
	});
	await refuse(page, "**/questions/*/answer", "POST");
	await page.goto(at(`/issues/${fixture().issues[3].reference}`));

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
