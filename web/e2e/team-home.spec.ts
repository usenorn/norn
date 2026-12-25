import { expect, test, type Page } from "@playwright/test";
import { at, fixture, ordinaryStatePath } from "./fixture";
import { hold, refuse, writeAs } from "./queues";

test("a team's home carries an overview whose description can be written on the spot", async ({
	page,
}) => {
	const said = `Looks after billing ${Date.now()}`;

	await page.goto(at(`/teams/${fixture().teamKey}`));

	await expect(page.getByRole("heading", { name: "Billing", exact: true }).first()).toBeVisible();

	await page.getByRole("button", { name: "Edit" }).click();
	await page.getByLabel("Description").fill(said);
	await page.getByRole("button", { name: "Save" }).click();

	await expect(page.getByText(said)).toBeVisible();
	await expect(page.getByRole("button", { name: "Edit" })).toBeVisible();

	await page.reload();

	await expect(page.getByText(said)).toBeVisible();
});

test("the members tab has its own address and lists who is on the team", async ({ page }) => {
	await page.goto(at(`/teams/${fixture().teamKey}`));

	await page.getByRole("link", { name: "Members" }).click();

	await expect(page).toHaveURL(new RegExp(`/teams/${fixture().teamKey}\\?tab=members$`));
	await expect(page.getByText(fixture().email)).toBeVisible();
	await expect(
		page.getByRole("button", { name: `Remove ${fixture().displayName} from Billing` })
	).toBeVisible();

	await page.getByRole("link", { name: "Overview" }).click();

	await expect(page).toHaveURL(new RegExp(`/teams/${fixture().teamKey}$`));
});

test("somebody joins a team at once, and a refused removal puts them back", async ({ page }) => {
	const key = `M${Math.random().toString(36).replace(/[^a-z]/g, "").slice(0, 3).toUpperCase()}`;

	await writeAs(page, "post", "/teams", { key, name: `Team ${key}` });
	await page.goto(at(`/teams/${key}?tab=members`));
	await page.waitForLoadState("networkidle");

	const removal = page.getByRole("button", { name: `Remove Rae Okafor from Team ${key}` });

	if ((await removal.count()) > 0) {
		await removal.click();
		await expect(removal).toHaveCount(0);
	}

	const release = await hold(page, /\/members$/);

	await page.getByRole("button", { name: "Add someone" }).click();
	await page.getByRole("dialog").getByRole("searchbox").fill("rae");

	const candidate = page.getByRole("dialog").getByRole("button", { name: /Rae Okafor/ });

	await candidate.click();
	await expect(candidate).toHaveCount(0);
	release();
	await page.getByRole("button", { name: "Done" }).click();
	await expect(removal).toBeVisible();
	await expect(page.getByText(`Added Rae Okafor to Team ${key}`)).toBeVisible();

	await refuse(page, /\/members\/[^/]+$/, 403);
	await removal.click();
	await expect(page.getByText("Only workspace admins can change who is on a team.")).toBeVisible();
	await expect(removal).toBeVisible();
});

test("a renamed team is renamed in the sidebar too, without a reload", async ({ page }) => {
	const key = `N${Math.random().toString(36).replace(/[^a-z]/g, "").slice(0, 3).toUpperCase()}`;
	const name = `Renamed ${key}`;

	await writeAs(page, "post", "/teams", { key, name: `Team ${key}` });
	await page.goto(at(`/teams/${key}`));
	await page.waitForLoadState("networkidle");
	await page.getByRole("button", { name: "Edit" }).click();
	await page.getByLabel("Team name").fill(name);
	await page.getByRole("button", { name: "Save" }).click();

	await expect(page.getByRole("heading", { level: 1 })).toHaveText(name);
	await expect(page.getByRole("navigation").getByText(name).first()).toBeVisible();
});

test.describe("somebody who is on the team but does not run the workspace", () => {
	test.use({ storageState: ordinaryStatePath });

	test("is not offered what the server would refuse", async ({ page }) => {
		await page.goto(at(`/teams/${fixture().teamKey}`));

		await expect(page.getByRole("heading", { name: "Billing", exact: true }).first()).toBeVisible();
		await expect(page.getByRole("button", { name: "Edit" })).toHaveCount(0);

		await page.getByRole("link", { name: "Members" }).click();

		await expect(page.getByText(fixture().email)).toBeVisible();
		await expect(page.getByRole("button", { name: /^Remove / })).toHaveCount(0);
		await expect(page.getByRole("button", { name: "Add someone" })).toHaveCount(0);
	});
});

async function openedTeams(page: Page): Promise<{ first: string; second: string }> {
	const stamp = Math.random().toString(36).replace(/[^a-z]/g, "").slice(0, 3).toUpperCase();
	const [first, second] = [`Q${stamp}`, `W${stamp}`];

	for (const key of [first, second]) {
		await writeAs(page, "post", "/teams", { key, name: `Team ${key}`, description: `About ${key}` });
	}

	return { first, second };
}

test("what was typed about one team never reaches the team opened next", async ({ page }) => {
	const { first, second } = await openedTeams(page);

	await page.goto(at(`/teams/${second}`));
	await page.goto(at(`/teams/${first}`));
	await page.waitForLoadState("networkidle");
	await page.getByRole("button", { name: "Edit" }).click();
	await page.getByLabel("Team name").fill("Only for the first");

	await page.evaluate((to) => {
		const link = document.createElement("a");

		link.href = to;
		link.textContent = "Open the other team";
		document.body.append(link);
	}, at(`/teams/${second}`));
	await page.getByRole("link", { name: "Open the other team" }).click();

	const leaving = page.getByRole("alertdialog");

	await expect(leaving).toContainText("Leave without saving?");
	await leaving.getByRole("button", { name: "Cancel" }).click();
	await expect(page.getByLabel("Team name")).toHaveValue("Only for the first");

	await page.getByRole("link", { name: "Open the other team" }).click();
	await leaving.getByRole("button", { name: "Leave without saving" }).click();
	await expect(page.getByRole("heading", { level: 1 })).toHaveText(`Team ${second}`);
	await expect(page.getByLabel("Team name")).toHaveCount(0);

	await page.getByRole("button", { name: "Edit" }).click();
	await expect(page.getByLabel("Team name")).toHaveValue(`Team ${second}`);
	await page.getByLabel("Description").fill("Said about the second");
	await page.getByRole("button", { name: "Save" }).click();
	await expect(page.getByText("Said about the second")).toBeVisible();
	await expect(page.getByRole("heading", { level: 1 })).toHaveText(`Team ${second}`);

	await page.goto(at(`/teams/${first}`));
	await expect(page.getByRole("heading", { level: 1 })).toHaveText(`Team ${first}`);
	await expect(page.getByText(`About ${first}`)).toBeVisible();
});

test("a refused save still asks before the typing is thrown away", async ({ page }) => {
	const { first } = await openedTeams(page);

	await page.goto(at(`/teams/${first}`));
	await page.waitForLoadState("networkidle");
	await refuse(page, /\/teams\/[^/]+$/, 403);
	await page.getByRole("button", { name: "Edit" }).click();
	await page.getByLabel("Description").fill("Refused words");
	await page.getByRole("button", { name: "Save" }).click();
	await expect(page.getByText("Only workspace admins can change a team.")).toBeVisible();
	await page.getByRole("button", { name: "Cancel" }).click();

	const discard = page.getByRole("alertdialog");

	await expect(discard).toContainText("Discard your changes?");
	await discard.getByRole("button", { name: "Cancel" }).click();
	await expect(page.getByLabel("Description")).toHaveValue("Refused words");
});

test("an undo that is refused after leaving the team is said out loud", async ({ page }) => {
	const { first } = await openedTeams(page);

	await page.goto(at(`/teams/${first}?tab=members`));
	await page.waitForLoadState("networkidle");

	const removal = page.getByRole("button", { name: `Remove Rae Okafor from Team ${first}` });

	if ((await removal.count()) === 0) {
		await page.getByRole("button", { name: "Add someone" }).click();
		await page.getByRole("dialog").getByRole("searchbox").fill("rae");
		await page.getByRole("dialog").getByRole("button", { name: /Rae Okafor/ }).click();
		await page.getByRole("button", { name: "Done" }).click();
	}

	await removal.focus();
	await page.keyboard.press("Enter");
	await expect(removal).toHaveCount(0);
	expect(await page.evaluate(() => document.activeElement === document.body)).toBe(false);

	const notices = page.getByRole("region", { name: /Notifications/ });

	await expect(notices.getByRole("button", { name: "Undo" })).toBeVisible();
	await refuse(page, /\/members$/, 403);
	await page.getByRole("link", { name: "Overview" }).click();
	await notices.getByRole("button", { name: "Undo" }).click();
	await expect(notices.getByText(`Rae Okafor is not on Team ${first}.`)).toBeVisible();
});
