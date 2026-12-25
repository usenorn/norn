import { createServer, type Server } from "node:http";
import type { AddressInfo } from "node:net";
import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold, refuse, writeAs } from "./queues";

test.describe.configure({ mode: "serial" });

let receiver: Server;
let destination: string;
let answer = 200;

test.beforeAll(async () => {
	receiver = createServer((request, response) => {
		request.resume();
		request.on("end", () => response.writeHead(answer).end("received"));
	});

	await new Promise<void>((ready) => receiver.listen(0, "127.0.0.1", ready));
	destination = `http://127.0.0.1:${(receiver.address() as AddressInfo).port}/hook`;
});

test.beforeEach(() => {
	answer = 200;
});

test.afterAll(() => new Promise((closed) => receiver.close(closed)));

async function subscribed(page: Page, name: string): Promise<string> {
	const minted = await writeAs<{ webhook: { id: string } }>(page, "post", "/webhooks", {
		name,
		url: destination,
		events: ["issue.created"],
	});

	return at(`/settings/webhooks/${minted.webhook.id}`);
}

const button = (page: Page, name: string) => page.getByRole("button", { name, exact: true });

test("a new subscription lands in the list with its secret, and a refused address keeps the form", async ({
	page,
}) => {
	const name = `Relay ${Date.now().toString(36)}`;

	await page.goto(at("/settings/webhooks?section=new"));
	await page.getByLabel("Name").fill(name);
	await page.getByLabel("Destination").fill("http://10.0.0.1/hook");
	await page.getByRole("checkbox", { name: "Issues", exact: true }).click();
	await button(page, "Add subscription").click();
	await expect(page.getByText("This address points to a private network.")).toBeVisible();
	await expect(page.getByLabel("Name")).toHaveValue(name);

	await page.getByLabel("Destination").fill(destination);
	await button(page, "Add subscription").click();
	await expect(page.getByText(`Copy the signing secret for ${name} now`)).toBeVisible();
	await expect(page.getByRole("link", { name })).toBeVisible();
	await expect(page).not.toHaveURL(/section=new/);
	await button(page, "I have copied it").click();
	await expect(page.getByText(`Copy the signing secret for ${name} now`)).toHaveCount(0);
	await expect(page.getByRole("link", { name })).toBeVisible();
});

test("a test event reports how it went without reloading, and keeps a draft", async ({ page }) => {
	await page.goto(await subscribed(page, "Tested"));

	const draft = `${destination}/draft`;

	await page.getByLabel("Destination").fill(draft);
	await button(page, "Send a test event").click();
	await expect(page.getByText(/Test event · Accepted · 200/)).toBeVisible({ timeout: 20_000 });
	await expect(page.getByLabel("Destination")).toHaveValue(draft);

	const row = page.getByRole("row").filter({ hasText: "Test event" });

	await expect(row).toContainText("Delivered");
	await expect(row).toContainText("200");
	await expect(row).not.toContainText("1 Jan");

	const detail = /deliveryDetail/;

	await page.route(detail, (route) => route.abort());
	await row.getByRole("button").click();
	await expect(page.getByText("This delivery could not be loaded.")).toBeVisible();
	await page.unroute(detail);
	await button(page, "Try again").click();
	await expect(page.getByText("Payload", { exact: true })).toBeVisible();

	await button(page, "Replay").click();
	await expect(page.getByText("Replay · Delivered on attempt 1")).toBeVisible({ timeout: 20_000 });
	await expect(page.getByRole("row").filter({ hasText: "Test event" })).toHaveCount(2);
});

test("a delivery still being retried cannot be replayed", async ({ page }) => {
	answer = 500;
	await page.goto(await subscribed(page, "Retried"));
	await button(page, "Send a test event").click();
	await expect(page.getByText(/Test event · Rejected · 500/)).toBeVisible({ timeout: 20_000 });
	await page.getByRole("row").filter({ hasText: "Test event" }).getByRole("button").click();
	await expect(page.getByText("1 attempt so far, trying again")).toBeVisible();
	await expect(button(page, "Replay")).toHaveCount(0);
});

test("turning off shows at once, goes back when refused, and can be undone", async ({ page }) => {
	const url = await subscribed(page, "Switched");
	const change = new RegExp(`/v1/workspaces/${fixture().workspaceId}/webhooks/[^/]+$`);

	await page.goto(url);
	await refuse(page, change, 403);
	await button(page, "Turn off").click();
	await expect(page.getByRole("alert")).toContainText("You need to administer this workspace");
	await expect(button(page, "Turn off")).toBeVisible();
	await page.unroute(change);

	const release = await hold(page, change);

	await button(page, "Turn off").click();
	await expect(button(page, "Send a test event")).toBeDisabled();
	release();
	await page.getByRole("button", { name: "Undo" }).click();
	await expect(button(page, "Turn off")).toBeVisible();
	await expect(button(page, "Send a test event")).toBeEnabled();
});

test("a replaced secret survives a save, and removing asks first", async ({ page }) => {
	await page.goto(await subscribed(page, "Replaced"));
	await button(page, "Replace the secret").click();
	await page.getByRole("alertdialog").getByRole("button", { name: "Replace the secret" }).click();
	await expect(page.getByText("Copy the new signing secret now")).toBeVisible();

	await page.getByLabel("Destination").fill(`${destination}/moved`);
	await button(page, "Save changes").click();
	await expect(page.getByText("Subscription saved.")).toBeVisible();
	await expect(page.getByText(`${destination}/moved`)).toBeVisible();
	await expect(page.getByText("Copy the new signing secret now")).toBeVisible();

	await button(page, "Remove subscription").click();
	await page
		.getByRole("alertdialog")
		.getByRole("button", { name: "Remove subscription" })
		.click();
	await expect(page).toHaveURL(/\/settings\/webhooks$/);
	await expect(page.getByRole("link", { name: "Replaced" })).toHaveCount(0);
});

test("an undo refused after leaving the subscription is said out loud", async ({ page }) => {
	const url = await subscribed(page, "Left behind");
	const change = new RegExp(`/v1/workspaces/${fixture().workspaceId}/webhooks/[^/]+$`);

	await page.goto(url);
	await button(page, "Turn off").click();

	const undoing = page.getByRole("button", { name: "Undo" });

	await expect(undoing).toBeVisible();
	await page.getByRole("link", { name: "Webhooks", exact: true }).first().click();
	await expect(page).toHaveURL(/\/settings\/webhooks$/);
	await refuse(page, change, 403);
	await undoing.click();
	await expect(page.getByText("The subscription is still turned off.")).toBeVisible();
});
