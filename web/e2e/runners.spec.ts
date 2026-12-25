import { generateKeyPairSync } from "node:crypto";
import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold, refuse } from "./queues";

const origin = `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`;
const headers = { origin, referer: `${origin}/` };

async function registerAgent(page: Page, name: string): Promise<string> {
	const answer = await page.request.post(`/v1/workspaces/${fixture().workspaceId}/agents`, {
		headers,
		data: { name, scopes: ["issue:read"], allTeams: true },
	});

	expect(answer.ok(), await answer.text()).toBe(true);

	return ((await answer.json()) as { value: string }).value;
}

async function connectMachine(token: string, name: string) {
	const { publicKey } = generateKeyPairSync("ed25519");
	const raw = publicKey.export({ format: "der", type: "spki" }).subarray(-32);
	const answer = await fetch(`${process.env.NORN_E2E_API ?? "http://localhost:8080"}/v1/runners`, {
		method: "POST",
		headers: { authorization: `Bearer ${token}`, "content-type": "application/json" },
		body: JSON.stringify({
			name,
			publicKey: raw.toString("base64"),
			host: { hostname: name, os: "linux", arch: "arm64", version: "1.0.0" },
		}),
	});

	expect(answer.status, await answer.text()).toBe(201);
}

const machine = (page: Page, name: string) =>
	page.getByRole("listitem").filter({ has: page.getByRole("heading", { name }) });

test("a machine pauses at once, says when it could not, and is revoked after asking", async ({
	page,
}) => {
	const stamp = Date.now().toString(36);
	const name = `box-${stamp}`;

	await connectMachine(await registerAgent(page, `paused-${stamp}`), name);
	await page.goto(at("/settings/runners"));

	const row = machine(page, name);
	const pausing = /\/pause$/;

	await refuse(page, pausing, 403);
	await row.getByRole("button", { name: "Stop taking work" }).click();
	await expect(row.getByRole("alert")).toContainText("You may not change this machine.");
	await expect(row.getByRole("button", { name: "Stop taking work" })).toBeEnabled();
	await page.unroute(pausing);

	const release = await hold(page, pausing);

	await row.getByRole("button", { name: "Stop taking work" }).click();
	await expect(row.getByText("Paused", { exact: true })).toBeVisible();
	release();
	await expect(row.getByRole("button", { name: "Take work again" })).toBeEnabled();
	await expect(row.getByRole("alert")).toHaveCount(0);

	await row.getByRole("button", { name: "Revoke" }).click();
	await page.getByRole("alertdialog").getByRole("button", { name: "Revoke this machine" }).click();
	await expect(row.getByText("Revoked", { exact: true })).toBeVisible();
	await expect(row.getByRole("button")).toHaveCount(0);
});

test("the connect dialog keeps an issued token and says when the machine arrives", async ({
	page,
}) => {
	const stamp = Date.now().toString(36);
	const agent = `arrive-${stamp}`;
	const other = `other-${stamp}`;

	await registerAgent(page, agent);
	await registerAgent(page, other);
	await page.goto(at("/settings/runners"));
	await page.getByRole("button", { name: "Connect a machine" }).click();

	const dialog = page.getByRole("dialog");
	const choose = async (from: string | RegExp, name: string) => {
		await dialog.getByRole("button", { name: from }).click();
		await page.getByRole("option", { name }).click();
	};

	await choose("Choose an agent", agent);
	await expect(dialog.getByText(`Waiting for a machine to connect as ${agent}`)).toBeVisible();
	await dialog.getByRole("button", { name: "Issue a new token" }).click();
	await page.getByRole("alertdialog").getByRole("button", { name: "Issue token" }).click();
	await expect(page.getByRole("alertdialog")).toHaveCount(0);

	const command = dialog.getByText(/norn runner connect --token/);

	await expect(command).not.toContainText("api token");

	const issued = await command.innerText();

	await choose(agent, other);
	await expect(command).toContainText("api token");
	await choose(other, agent);
	await expect(command).toHaveText(issued);

	await connectMachine(issued.trim().split(" ").at(-1) ?? "", `new-${stamp}`);
	await expect(dialog.getByText(`new-${stamp} is connected`)).toBeVisible({ timeout: 10_000 });
});
