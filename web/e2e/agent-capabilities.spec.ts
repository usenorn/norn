import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold, refuse } from "./queues";

const origin = `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`;
const headers = { origin, referer: `${origin}/` };

test.describe.configure({ mode: "serial" });

const skillText = (name: string) =>
	`---\nname: ${name}\ndescription: Writes release notes.\n---\n\nRead the merged pull requests.`;

async function openCapabilities(page: Page): Promise<void> {
	const answer = await page.request.post(`/v1/workspaces/${fixture().workspaceId}/agents`, {
		headers,
		data: { name: `cap-${Date.now().toString(36)}`, scopes: ["issue:read"], allTeams: true },
	});

	expect(answer.ok(), await answer.text()).toBe(true);

	const { agent } = (await answer.json()) as { agent: { id: string } };

	await page.goto(at(`/settings/agents/${agent.id}?tab=capabilities`));
}

async function act(page: Page, name: string, item: string) {
	await page.getByRole("button", { name: `Actions for ${name}` }).click();
	await page.getByRole("menuitem", { name: item, exact: true }).click();
}

test("a skill joins the list before anything reloads, and a refused delete keeps it", async ({
	page,
}) => {
	const name = `notes-${Date.now().toString(36)}`;

	await openCapabilities(page);
	await page.getByRole("button", { name: "Add skill" }).click();

	const dialog = page.getByRole("dialog");

	await dialog.getByRole("tab", { name: "Write or upload" }).click();
	await dialog.getByLabel("SKILL.md", { exact: true }).fill(skillText(name));
	await dialog.getByRole("button", { name: "Cancel" }).click();
	await expect(dialog).toHaveCount(0);
	await page.getByRole("button", { name: "Add skill" }).click();
	await expect(dialog.getByLabel("SKILL.md", { exact: true })).toHaveValue(skillText(name));

	const release = await hold(page, /__data\.json/, { reads: true });

	await dialog.getByRole("button", { name: "Add skill" }).click();
	await expect(dialog).toHaveCount(0);

	const row = page.getByRole("button", { name: `Actions for ${name}` });

	await expect(row).toBeVisible();
	release();

	const removal = /\/agent-skills\/[^/]+$/;
	const confirm = page.getByRole("alertdialog");

	await refuse(page, removal, 403);
	await act(page, name, "Delete");
	await confirm.getByRole("button", { name: "Delete" }).click();
	await expect(confirm).toContainText("You may not change this.");
	await page.unroute(removal);
	await confirm.getByRole("button", { name: "Delete" }).click();
	await expect(row).toHaveCount(0);
	await page.reload();
	await expect(page.getByText("This agent has no skills yet.")).toBeVisible();
});

test("a server that needs a sign-in offers it as soon as it is added", async ({ page }) => {
	const name = `srv-${Date.now().toString(36)}`;

	await openCapabilities(page);
	await page.getByRole("button", { name: "Add MCP server" }).click();

	const dialog = page.getByRole("dialog");

	await dialog.getByRole("tab", { name: "Configure" }).click();
	await dialog.getByLabel("Name", { exact: true }).fill(name);
	await dialog.getByLabel("Server address").fill("https://mcp.example.test/mcp");
	await dialog.getByRole("radio", { name: /^OAuth/ }).click();
	await dialog.getByRole("button", { name: "Add server" }).click();
	await expect(dialog).toHaveCount(0);
	await expect(page.getByText("Needs sign-in")).toBeVisible();

	const release = await hold(page, /\?\/connect/);

	await page.getByRole("region", { name: /Notifications/ }).getByRole("button", { name: "Sign in" }).click();
	await expect(page.getByRole("main").getByRole("button", { name: "Sign in", exact: true })).toHaveAttribute("aria-busy", "true");
	release();
	await expect(page.getByText("The sign-in could not start")).toBeVisible();
});

test("the answer to a sign-in is told once", async ({ page }) => {
	await page.goto(at("/settings/agent-library?connection=refused"));
	await expect(page.getByText("The sign-in was cancelled")).toBeVisible();
	await expect(page).not.toHaveURL(/connection=/);
	await expect(page.getByText("The sign-in was cancelled")).toBeVisible();
	await page.reload();
	await expect(page.getByRole("heading", { name: "Agent library" })).toBeVisible();
	await expect(page.getByText("The sign-in was cancelled")).toHaveCount(0);
});

test("a library skill can be used by an agent and let go again", async ({ page }) => {
	const name = `shared-${Date.now().toString(36)}`;
	const made = await page.request.post(
		`/v1/workspaces/${fixture().workspaceId}/agent-library/skills`,
		{ headers, data: { kind: "manual", instructions: skillText(name) } }
	);

	expect(made.ok(), await made.text()).toBe(true);
	await openCapabilities(page);
	await page.getByRole("button", { name: "From library" }).first().click();

	const dialog = page.getByRole("dialog");

	await dialog.getByRole("listitem").filter({ hasText: name }).getByRole("button", { name: "Use" }).click();
	await expect(dialog).toHaveCount(0);
	await expect(page.getByText(`${name} is now in use.`)).toBeVisible();
	await act(page, name, "Stop using");
	await page.getByRole("alertdialog").getByRole("button", { name: "Stop using" }).click();
	await expect(page.getByRole("button", { name: `Actions for ${name}` })).toHaveCount(0);
	await page.reload();
	await expect(page.getByText("This agent has no skills yet.")).toBeVisible();
});
