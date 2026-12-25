import { expect, test, type Page } from "@playwright/test";
import { at } from "./fixture";
import { hold, refuse, writeAs } from "./queues";

async function teamAt(page: Page, key: string, section: string): Promise<string> {
	const team = await writeAs<{ id: string }>(page, "post", "/teams", { key, name: `Team ${key}` });

	await page.goto(at(`/settings/teams/${key}/${section}`));

	return team.id;
}

test("a triage rule changes at once, and a refusal puts it back beside the rule", async ({ page }) => {
	await teamAt(page, "TRGA", "triage");
	await page.getByRole("button", { name: "Hold incoming issues for review" }).click();

	const agents = page.getByRole("checkbox", { name: "Filed by an agent" });
	const people = page.getByRole("checkbox", { name: "Filed by someone not on this team" });

	await expect(agents).toBeChecked();

	const release = await hold(page, /\/triage$/);

	await people.click();
	await expect(people).toBeChecked();
	await agents.click();
	await expect(agents).not.toBeChecked();

	const saved = page.waitForResponse(
		(answer) =>
			answer.url().endsWith("/triage") && answer.request().postData()?.includes('"routeAgents":false') === true
	);

	await release();
	await saved;
	await page.reload();

	await expect(people).toBeChecked();
	await expect(agents).not.toBeChecked();

	await refuse(page, /\/triage$/, 403);
	await agents.click();

	await expect(page.getByRole("alert")).toHaveText("You cannot decide about issues on this team.");
	await expect(agents).not.toBeChecked();
	await expect(people).toBeChecked();
});

test("triage that was turned off comes back with the same rules from the toast", async ({ page }) => {
	await teamAt(page, "TRGB", "triage");
	await page.getByRole("button", { name: "Hold incoming issues for review" }).click();
	await page.getByRole("checkbox", { name: "Filed by someone not on this team" }).click();
	await page.getByRole("button", { name: "Stop holding anything" }).click();

	await expect(page.getByRole("button", { name: "Hold incoming issues for review" })).toBeVisible();
	await page.getByRole("button", { name: "Undo" }).click();

	await expect(
		page.getByRole("checkbox", { name: "Filed by someone not on this team" })
	).toBeChecked();
});

test("a cycle length shows at once, and stopping cycles asks first", async ({ page }) => {
	await teamAt(page, "CYCA", "cycles");
	await page.getByRole("button", { name: "Use cycles for this team" }).click();

	const length = page.getByRole("button", { name: "Length" });

	await expect(length).toHaveText("2 weeks");

	const release = await hold(page, /\/cycle-cadence$/);

	await length.click();
	await page.getByRole("option", { name: "3 weeks" }).click();
	await expect(length).toHaveText("3 weeks");

	const saved = page.waitForResponse(/\/cycle-cadence$/);

	await release();
	await saved;

	await page.getByRole("button", { name: "Stop using cycles" }).click();

	const asked = page.getByRole("alertdialog");

	await asked.getByRole("button", { name: "Cancel" }).click();
	await expect(asked).toHaveCount(0);
	await expect(length).toBeVisible();

	await page.getByRole("button", { name: "Stop using cycles" }).click();
	await asked.getByRole("button", { name: "Stop using cycles" }).click();

	await expect(page.getByRole("button", { name: "Use cycles for this team" })).toBeVisible();
});

test("a template keeps what was typed when its name is taken, and is removed only once confirmed", async ({
	page,
}) => {
	await teamAt(page, "TPLA", "templates");
	await expect(page.getByText("Team TPLA keeps no templates yet.")).toBeVisible();

	const dialog = page.getByRole("dialog");
	const add = page.getByRole("button", { name: "Add a template" });

	await add.click();
	await dialog.getByRole("button", { name: "Save template" }).click();
	await expect(dialog.getByText("Give the template a name.")).toBeVisible();

	await dialog.getByLabel("Name", { exact: true }).fill("Bug report");
	await dialog.getByRole("checkbox", { name: "Assignee" }).click();
	await dialog.getByRole("button", { name: "Save template" }).click();
	await expect(dialog).toHaveCount(0);
	await expect(page.getByText("Insists on assignee")).toBeVisible();

	await add.click();
	await dialog.getByLabel("Name", { exact: true }).fill("Bug report");
	await dialog.getByLabel("What it is for").fill("A second one");
	await dialog.getByRole("button", { name: "Save template" }).click();
	await expect(dialog.getByText("A template with that name is already kept here.")).toBeVisible();
	await expect(dialog.getByLabel("What it is for")).toHaveValue("A second one");

	await page.keyboard.press("Escape");
	await expect(dialog).toHaveCount(0);
	await add.click();
	await expect(dialog.getByLabel("What it is for")).toHaveValue("A second one");
	await dialog.getByRole("button", { name: "Cancel" }).click();

	await page.getByRole("button", { name: "Remove" }).click();
	await page.getByRole("alertdialog").getByRole("button", { name: "Remove template" }).click();
	await expect(page.getByText("Team TPLA keeps no templates yet.")).toBeVisible();
});

test("changing a template in settings leaves its other starting values alone", async ({ page }) => {
	const teamId = await teamAt(page, "TPLB", "templates");

	await writeAs(page, "put", "/issue-templates", { teamId, name: "Outage", priority: "urgent", estimate: 3 });
	await page.reload();
	await page.getByRole("button", { name: "Edit" }).click();

	const saved = page.waitForResponse(
		(answer) => answer.url().endsWith("/issue-templates") && answer.request().method() === "PUT"
	);

	await page.getByRole("dialog").getByLabel("The title it starts with").fill("Outage in ");
	await page.getByRole("button", { name: "Save template" }).click();

	expect(await (await saved).json()).toMatchObject({ priority: "urgent", estimate: 3 });
});

test("states reorder at once, and a refused move goes back with the reason on its row", async ({
	page,
}) => {
	await teamAt(page, "STAA", "states");

	const rows = page.locator("ol > li");
	const names = () => rows.locator("span.truncate").allTextContents();
	const before = await names();
	const swapped = [before[1], before[0], ...before.slice(2)];
	const release = await hold(page, /\/states\/order$/);

	await page.getByRole("button", { name: `Actions for ${before[0]}` }).click();
	await page.getByRole("menuitem", { name: "Move down" }).click();
	await expect.poll(names).toEqual(swapped);

	const saved = page.waitForResponse(/\/states\/order$/);

	await release();
	await saved;
	await page.reload();
	await expect.poll(names).toEqual(swapped);

	await refuse(page, /\/states\/order$/, 403);
	await page.getByRole("button", { name: `Actions for ${before[0]}` }).click();
	await page.getByRole("menuitem", { name: "Move up" }).click();

	await expect(rows.nth(1).getByRole("alert")).toHaveText("Only workspace admins can change a team's states.");
	expect(await names()).toEqual(swapped);
});

test("unsaved team changes are not lost by navigating away", async ({ page }) => {
	await teamAt(page, "GENA", "general");

	const name = page.getByLabel("Team name");

	await expect(name).toHaveValue("Team GENA");
	await name.fill("Renamed");
	await page.getByRole("link", { name: "Teams", exact: true }).first().click();

	const asked = page.getByRole("alertdialog", { name: "Leave without saving?" });

	await asked.getByRole("button", { name: "Cancel" }).click();
	await expect(name).toHaveValue("Renamed");

	await page.getByRole("button", { name: "Save changes" }).click();
	await expect(page.getByText("Saved Renamed")).toBeVisible();
	await expect(page.getByRole("button", { name: "Save changes" })).toHaveCount(0);

	await name.fill("Never saved");
	await page.getByRole("link", { name: "Teams", exact: true }).first().click();
	await asked.getByRole("button", { name: "Leave without saving" }).click();
	await expect(page).toHaveURL(/\/settings\/teams$/);
	await expect(page.getByText("Renamed", { exact: true })).toBeVisible();
});

test("a team is archived only once confirmed, and restored from the same page", async ({ page }) => {
	await teamAt(page, "ARCA", "general");
	await page.getByRole("button", { name: "Archive team" }).click();
	await page.getByRole("alertdialog").getByRole("button", { name: "Archive team" }).click();

	await expect(page.getByText("This team is archived")).toBeVisible();
	await page.getByRole("button", { name: "Restore this team" }).click();
	await expect(page.getByText("This team is archived")).toHaveCount(0);
	await expect(page.getByLabel("Team name")).toBeEnabled();
});

test("a new team is listed as soon as it is created and its form is put away", async ({ page }) => {
	await page.goto(at("/settings/teams?new"));
	await page.getByLabel("Team name").fill("Freshly made");
	await page.getByLabel("Key").fill("FRSH");
	await page.getByRole("button", { name: "Create team" }).click();

	await expect(page.getByText("Freshly made is ready")).toBeVisible();
	await expect(page.getByRole("link", { name: /Freshly made.*FRSH/s })).toBeVisible();
	await expect(page.getByRole("button", { name: "Create team" })).toHaveCount(0);
});

test("a code change rule and the branch name save in place and explain a refusal where it happened", async ({
	page,
}) => {
	await teamAt(page, "SCMA", "source-control");

	const merged = page.getByRole("combobox").first();
	const template = page.getByLabel("Branch name");

	await merged.selectOption({ index: 1 });

	const chosen = await merged.inputValue();

	await refuse(page, /\/source-control\/rules/, 403);
	await merged.selectOption({ index: 2 });
	await expect(page.getByRole("alert")).toHaveText("You need to be an administrator of this workspace.");
	await expect(merged).toHaveValue(chosen);

	await template.fill("no-link");
	await template.press("Enter");
	await expect(page.getByText("A template has to contain {reference}")).toBeVisible();

	const saved = page.waitForResponse(/\/source-control\/settings$/);

	await template.fill("{reference}-{title}");
	await template.press("ControlOrMeta+s");
	await saved;
	await page.reload();
	await expect(template).toHaveValue("{reference}-{title}");
	await expect(merged).toHaveValue(chosen);
});

test("a second team that is refused says so instead of repeating the first one's success", async ({
	page,
}) => {
	await page.goto(at("/settings/teams?new"));
	await page.getByLabel("Team name").fill("Taken first");
	await page.getByLabel("Key").fill("TKN");
	await page.getByRole("button", { name: "Create team" }).click();
	await expect(page.getByText("Taken first is ready")).toBeVisible();

	await page.getByRole("link", { name: "New team" }).click();
	await page.getByLabel("Team name").fill("Taken second");
	await page.getByLabel("Key").fill("TKN");
	await page.getByRole("button", { name: "Create team" }).click();
	await expect(page.getByText("TKN is already used in this workspace.")).toBeVisible();
	await expect(page.getByText("Taken first is ready")).toHaveCount(0);
	await expect(page.getByLabel("Team name")).toHaveValue("Taken second");

	await page.getByRole("link", { name: "General", exact: true }).first().click();
	await page
		.getByRole("alertdialog", { name: "Leave without saving?" })
		.getByRole("button", { name: "Cancel" })
		.click();
	await expect(page.getByLabel("Team name")).toHaveValue("Taken second");
});

test("a state dialog stays open while it saves, so a refusal is read where it was typed", async ({
	page,
}) => {
	await teamAt(page, "HELD", "states");

	const saving = /\/teams\/[^/]+\/states$/;

	await refuse(page, saving, 403);

	const release = await hold(page, saving);

	await page.getByRole("button", { name: "Add a state" }).click();

	const dialog = page.getByRole("dialog", { name: "Add a state" });

	await dialog.getByLabel("Name").fill("Refused state");
	await dialog.getByRole("button", { name: "Add state" }).click();
	await expect(dialog.getByLabel("Name")).toBeDisabled();
	await page.keyboard.press("Escape");
	await expect(dialog).toBeVisible();
	release();
	await expect(dialog.getByRole("alert")).toBeVisible();
	await expect(dialog.getByLabel("Name")).toHaveValue("Refused state");
	await page.keyboard.press("Escape");
	await expect(dialog).toHaveCount(0);
});
