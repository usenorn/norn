import { expect, test } from "@playwright/test";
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
