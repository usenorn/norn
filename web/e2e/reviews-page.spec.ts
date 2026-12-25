import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold, refuse, writeAs } from "./queues";

async function ask(page: Page, question: string) {
	const { issues } = fixture();

	await writeAs(page, "post", `/issues/${issues[4].id}/questions`, {
		question,
		default: "Carry on",
	});
}

function row(page: Page, question: string) {
	return page.getByRole("listitem").filter({ hasText: question });
}

test("answering one question leaves the others usable and then takes it off the queue", async ({
	page,
}) => {
	const stamp = Date.now();
	const first = `Which region first ${stamp}?`;
	const second = `Which region second ${stamp}?`;

	await ask(page, first);
	await ask(page, second);
	await page.goto(at("/reviews"));
	await page.waitForLoadState("networkidle");

	const release = await hold(page, /\/answer$/);
	const send = row(page, first).getByRole("button", { name: "Answer", exact: true });

	await row(page, first).getByRole("button", { name: "Answer this" }).click();
	await row(page, first).getByRole("textbox", { name: "Your answer" }).fill("Europe");
	await send.click();
	await expect(send).toHaveAttribute("aria-busy", "true");
	await expect(row(page, second).getByRole("button", { name: "Answer this" })).toBeEnabled();
	release();

	await expect(row(page, first)).toHaveCount(0);
	await expect(row(page, second)).toBeVisible();
	await expect
		.poll(() => page.evaluate(() => document.activeElement?.closest("li") !== null))
		.toBe(true);
});

test("answering a second question keeps what was written for the first", async ({ page }) => {
	const stamp = Date.now();
	const first = `Which currency first ${stamp}?`;
	const second = `Which currency second ${stamp}?`;

	await ask(page, first);
	await ask(page, second);
	await page.goto(at(`/issues/${fixture().issues[4].reference}`));
	await page.waitForLoadState("networkidle");

	await row(page, first).getByRole("button", { name: "Answer this" }).click();

	const written = row(page, first).getByRole("textbox", { name: "Your answer" });

	await expect(written).toBeFocused();
	await written.fill("Euros, and only euros");
	await row(page, second).getByRole("button", { name: "Answer this" }).click();
	await expect(row(page, second).getByRole("textbox", { name: "Your answer" })).toBeFocused();
	await expect(written).toHaveValue("Euros, and only euros");
});

test("a refused answer says so in its own row, and dismissing asks first", async ({ page }) => {
	const question = `Keep the old ledger ${Date.now()}?`;

	await ask(page, question);
	await page.goto(at("/reviews"));
	await page.waitForLoadState("networkidle");
	await refuse(page, /\/answer$/);

	await row(page, question).getByRole("button", { name: "Answer this" }).click();

	const answer = row(page, question).getByRole("textbox", { name: "Your answer" });

	await answer.fill("Only until spring");
	await row(page, question).getByRole("button", { name: "Answer", exact: true }).click();
	await expect(row(page, question).getByRole("alert")).toContainText("Couldn’t save your answer");
	await expect(answer).toHaveValue("Only until spring");
	await row(page, question).getByRole("button", { name: "Cancel" }).click();

	await row(page, question).getByRole("button", { name: "Dismiss" }).click();

	const confirm = page.getByRole("alertdialog");

	await expect(confirm).toContainText("Dismiss this question?");
	await confirm.getByRole("button", { name: "Dismiss question" }).click();
	await expect(row(page, question)).toHaveCount(0);
});
