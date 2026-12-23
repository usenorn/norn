import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold, refuse } from "./queues";

const origin = `http://localhost:${process.env.NORN_PREVIEW_PORT ?? 4173}`;
const headers = { origin, referer: `${origin}/` };

test.describe.configure({ mode: "serial" });

function role(page: Page) {
	return page.getByRole("button", { name: `Role for ${fixture().ordinary.displayName}` });
}

async function choose(page: Page, name: string) {
	await role(page).click();
	await page.getByRole("option", { name, exact: true }).click();
}

test("a new role shows at once and is still there after a reload", async ({ page }) => {
	await page.goto(at(`/settings/members?section=${fixture().ordinary.accountId}`));
	await expect(role(page)).toContainText("Member");

	const release = await hold(page, /\/members\/[^/]+$/);

	await choose(page, "Viewer");
	await expect(role(page)).toContainText("Viewer");
	release();
	await expect(page.getByText(`${fixture().ordinary.displayName} is now Viewer`)).toBeVisible();
	await page.reload();
	await expect(role(page)).toContainText("Viewer");

	await choose(page, "Member");
	await expect(page.getByText(`${fixture().ordinary.displayName} is now Member`)).toBeVisible();
	await page.reload();
	await expect(role(page)).toContainText("Member");
});

test("a refused role goes back and says why beside it", async ({ page }) => {
	await refuse(page, /\/members\/[^/]+$/, 403);
	await page.goto(at(`/settings/members?section=${fixture().ordinary.accountId}`));
	await choose(page, "Admin");

	await expect(page.getByRole("alert")).toContainText("Only admins can manage members");
	await expect(role(page)).toContainText("Member");
});

test("a refused audit switch goes back", async ({ page }) => {
	await refuse(page, /\/audit-access$/, 403);
	await page.goto(at(`/settings/members?section=${fixture().ordinary.accountId}`));

	const access = page.getByRole("switch", { name: /^Audit log access/ });

	await expect(access).not.toBeChecked();
	await access.click();
	await expect(page.getByRole("alert")).toContainText("audit log access did not change");
	await expect(access).not.toBeChecked();
});

test("searching keeps the list on screen and shows that it is looking", async ({ page }) => {
	await page.goto(at("/settings/members"));

	const release = await hold(page, /__data\.json/, { reads: true });

	await page.getByRole("searchbox", { name: "Search people" }).fill(fixture().ordinary.displayName);
	await expect(page.getByLabel("Searching", { exact: true })).toBeVisible();
	await expect(page.getByRole("main").getByRole("link", { name: new RegExp(fixture().displayName) }).first()).toBeVisible();
	release();
	await expect(page.getByLabel("Searching", { exact: true })).toHaveCount(0);
	await expect(page.getByRole("main").getByRole("link", { name: new RegExp(fixture().ordinary.displayName) })).toBeVisible();
	await expect(page.getByText(/That’s everything matching/)).toBeVisible();
});

test("a removal opens from a link, says what stays, and a refusal keeps it open", async ({ page }) => {
	await refuse(page, /\/members\/[^/?]+$/, 403);
	await page.goto(at(`/settings/members?remove=${fixture().ordinary.accountId}`));

	const panel = page.getByRole("group", { name: "Remove a member" });

	await expect(panel).toContainText("stay assigned to them");
	await panel.getByRole("button", { name: "Remove from workspace" }).click();
	await expect(panel.getByRole("alert")).toContainText("Only admins can manage members");
	await panel.getByRole("button", { name: "Cancel" }).click();
	await expect(panel).toHaveCount(0);
});

test("someone who is not a member is not shown as the whole list", async ({ page }) => {
	await page.goto(at("/settings/members?section=00000000-0000-4000-8000-0000000000ff"));
	await expect(page.getByText("That person is not here")).toBeVisible();
	await page.goto(at("/settings/members?remove=00000000-0000-4000-8000-0000000000ff"));
	await expect(page.getByText(/is not a member of .* any more/)).toBeVisible();
});

test("revoking a token asks, says when it fails, and then takes it away", async ({ page }) => {
	const name = `Token ${Date.now().toString(36)}`;
	const answer = await page.request.post("/v1/tokens", {
		headers,
		data: { name, scopes: ["issue:read"], grants: [{ workspaceId: fixture().workspaceId, allTeams: true }] },
	});

	expect(answer.ok(), await answer.text()).toBe(true);
	await page.goto(at("/settings/members"));

	const revoke = page.getByRole("button", { name: `Revoke ${name}` });

	await refuse(page, /\/tokens\/[^/]+$/, 403);
	await revoke.click();

	const dialog = page.getByRole("alertdialog");

	await dialog.getByRole("button", { name: "Revoke token" }).click();
	await expect(dialog.getByText("Only administrators can revoke")).toBeVisible();
	await page.unroute(/\/tokens\/[^/]+$/);
	await dialog.getByRole("button", { name: "Revoke token" }).click();
	await expect(dialog).toHaveCount(0);
	await expect(revoke).toHaveCount(0);
	await page.reload();
	await expect(revoke).toHaveCount(0);
});
