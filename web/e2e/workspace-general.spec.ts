import { deflateSync } from "node:zlib";
import { expect, test, type Page } from "@playwright/test";
import { hold, refuse } from "./queues";

const origin = `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`;
const headers = { origin, referer: `${origin}/` };

async function ownWorkspace(page: Page): Promise<{ id: string; slug: string; name: string }> {
	const stamp = Date.now().toString(36);
	const answer = await page.request.post("/v1/workspaces", {
		headers,
		data: { name: `General ${stamp}`, slug: `general-${stamp}`, timezone: "UTC" },
	});

	expect(answer.ok(), await answer.text()).toBe(true);

	return (await answer.json()) as { id: string; slug: string; name: string };
}

function crc(bytes: Buffer): number {
	let sum = 0xffffffff;

	for (const byte of bytes) {
		sum ^= byte;
		for (let bit = 0; bit < 8; bit += 1) sum = sum & 1 ? (sum >>> 1) ^ 0xedb88320 : sum >>> 1;
	}

	return (sum ^ 0xffffffff) >>> 0;
}

function chunk(kind: string, body: Buffer): Buffer {
	const named = Buffer.concat([Buffer.from(kind), body]);
	const length = Buffer.alloc(4);
	const sum = Buffer.alloc(4);

	length.writeUInt32BE(body.length);
	sum.writeUInt32BE(crc(named));

	return Buffer.concat([length, named, sum]);
}

function square(side: number): Buffer {
	const header = Buffer.alloc(13);

	header.writeUInt32BE(side, 0);
	header.writeUInt32BE(side, 4);
	header.set([8, 2, 0, 0, 0], 8);

	return Buffer.concat([
		Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
		chunk("IHDR", header),
		chunk("IDAT", deflateSync(Buffer.alloc((side * 3 + 1) * side))),
		chunk("IEND", Buffer.alloc(0)),
	]);
}

function saveButton(page: Page) {
	return page.getByRole("button", { name: "Save changes" });
}

test("a new workspace name reaches the sidebar without reloading the whole app", async ({ page }) => {
	const { slug, name } = await ownWorkspace(page);

	await page.goto(`/${slug}/settings?section=identity`);
	await page.getByRole("textbox", { name: "Name", exact: true }).fill(`${name} renamed`);
	await saveButton(page).click();

	await expect(page.getByText(`Saved. Renamed to ${name} renamed`)).toBeVisible();
	await expect(saveButton(page)).toBeHidden();

	await page.goto(`/${slug}/my-tasks`);
	await expect(page.getByText(`${name} renamed`).first()).toBeVisible();
});

test("changing the identifier moves to the new address and stays on the section", async ({ page }) => {
	const { slug } = await ownWorkspace(page);

	await page.goto(`/${slug}/settings?section=identity`);
	await page.getByRole("textbox", { name: "Identifier" }).fill(`${slug}-moved`);
	await saveButton(page).click();

	await expect(page).toHaveURL(new RegExp(`/${slug}-moved/settings\\?.*section=identity`));
	await expect(page.getByRole("textbox", { name: "Identifier" })).toHaveValue(`${slug}-moved`);
	await expect(saveButton(page)).toBeHidden();
});

test("a save that never arrives keeps what was typed and says so", async ({ page }) => {
	const { slug, name } = await ownWorkspace(page);
	const field = page.getByRole("textbox", { name: "Name", exact: true });

	await page.goto(`/${slug}/settings?section=identity`);
	await page.route(/settings\?\/save/, (route) => route.abort());
	await field.fill(`${name} lost`);
	await saveButton(page).click();

	await expect(page.getByRole("main").getByText(/^Couldn’t save\./)).toBeVisible();
	await expect(field).toHaveValue(`${name} lost`);

	await page.unroute(/settings\?\/save/);
	await saveButton(page).click();
	await expect(page.getByText(`Saved. Renamed to ${name} lost`)).toBeVisible();
	await expect(page.getByRole("main").getByText(/^Couldn’t save\./)).toHaveCount(0);
});

test("a timezone is found by typing its city", async ({ page }) => {
	const { slug } = await ownWorkspace(page);

	await page.goto(`/${slug}/settings?section=defaults`);

	const zone = page.getByRole("button", { name: "Timezone" });

	await zone.click();
	await page.getByPlaceholder("Search timezones").fill("new york");
	await page.keyboard.press("Enter");
	await expect(zone).toContainText("America/New York");

	await saveButton(page).click();
	await expect(page.getByText("Saved.")).toBeVisible();
	await page.reload();
	await expect(zone).toContainText("America/New York");
});

test("a logo shows while it uploads and leaves an unsaved name alone", async ({ page }) => {
	const { slug, name } = await ownWorkspace(page);
	const main = page.getByRole("main");
	const field = page.getByRole("textbox", { name: "Name", exact: true });
	const chooser = main.locator('input[type="file"]');
	const release = await hold(page, /\/logo$/);

	await page.goto(`/${slug}/settings?section=identity`);
	await field.fill(`${name} draft`);
	await chooser.setInputFiles({ name: "mark.png", mimeType: "image/png", buffer: square(128) });

	await expect(main.locator('img[src^="blob:"]')).toBeVisible();
	await expect(main.getByRole("button", { name: "Uploading" })).toBeDisabled();
	release();

	await expect(main.locator('img:not([src^="blob:"])')).toBeVisible();
	await expect(main.getByRole("button", { name: "Remove" })).toBeEnabled();
	await expect(field).toHaveValue(`${name} draft`);

	await main.getByRole("button", { name: "Remove" }).click();
	await page
		.getByRole("alertdialog", { name: "Remove the logo?" })
		.getByRole("button", { name: "Remove logo" })
		.click();
	await expect(main.locator("img")).toHaveCount(0);
	await expect(main.getByRole("button", { name: "Remove" })).toBeDisabled();
	await expect(field).toHaveValue(`${name} draft`);
});

test("a file that cannot be a logo is turned away before it is sent", async ({ page }) => {
	const { slug } = await ownWorkspace(page);
	let sent = 0;

	await page.route(/\/logo$/, (route) => {
		sent += 1;

		return route.continue();
	});
	await page.goto(`/${slug}/settings?section=identity`);
	await page
		.locator('main input[type="file"]')
		.setInputFiles({ name: "notes.txt", mimeType: "text/plain", buffer: Buffer.from("no") });

	await expect(page.getByRole("alert")).toHaveText("Use a PNG, JPEG or WebP image.");
	expect(sent).toBe(0);
});

test("a refused logo brings the old one back and says why", async ({ page }) => {
	const { slug } = await ownWorkspace(page);

	await refuse(page, /\/logo$/, 403);
	await page.goto(`/${slug}/settings?section=identity`);
	await page
		.locator('main input[type="file"]')
		.setInputFiles({ name: "mark.png", mimeType: "image/png", buffer: square(128) });

	await expect(page.getByRole("alert")).toHaveText("Only administrators can change the logo.");
	await expect(page.getByRole("main").locator("img")).toHaveCount(0);
});

test("a failed deletion is explained in the dialog, and a done one can be restored", async ({ page }) => {
	const { slug, name } = await ownWorkspace(page);

	await page.goto(`/${slug}/settings?section=lifecycle`);
	await page.route(/settings\?.*\/delete/, (route) => route.abort());
	await page.getByRole("main").getByRole("button", { name: "Delete workspace" }).click();

	const dialog = page.getByRole("alertdialog");

	await dialog.getByRole("textbox").fill(slug);
	await dialog.getByRole("button", { name: "Delete workspace" }).click();
	await expect(dialog.getByText("That did not go through")).toBeVisible();
	await expect(dialog.getByRole("textbox")).toHaveValue(slug);

	await page.unroute(/settings\?.*\/delete/);
	await dialog.getByRole("button", { name: "Delete workspace" }).click();
	await expect(dialog).toHaveCount(0);
	await expect(page.getByText("This workspace is scheduled for deletion")).toBeVisible();

	await page.getByRole("button", { name: "Restore this workspace" }).click();
	await expect(page.getByText(`${name} is back.`)).toBeVisible();
	await expect(page.getByText("This workspace is scheduled for deletion")).toHaveCount(0);
});
