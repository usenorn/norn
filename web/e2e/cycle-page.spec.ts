import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold, refuse, writeAs } from "./queues";

type Started = { teamId: string; key: string; cycle: { id: string; number: number; name: string } };

async function runTeam(page: Page): Promise<Started> {
	const key = `C${Math.random().toString(36).replace(/[^a-z]/g, "").slice(0, 3).toUpperCase()}`;
	const team = await writeAs<{ id: string }>(page, "post", "/teams", { key, name: `Team ${key}` });

	await writeAs(page, "put", `/teams/${team.id}/cycle-cadence`, { lengthWeeks: 2, startsOn: 1 });

	const { workspaceId } = fixture();
	const answer = await page.request.get(`/v1/workspaces/${workspaceId}/cycles?teamId=${team.id}`);
	const cycles = (await answer.json()) as (Started["cycle"] & { phase: string })[];
	const cycle = cycles.find((held) => held.phase === "current") ?? cycles[0];

	return { teamId: team.id, key, cycle };
}

async function open(page: Page, { key, cycle }: Started) {
	await page.goto(at(`/cycles/${key}/${cycle.number}`));
	await page.waitForLoadState("networkidle");
}

test("an empty cycle takes an existing issue without leaving the page", async ({ page }) => {
	const started = await runTeam(page);
	const title = `Waiting for a cycle ${started.key}`;

	await writeAs(page, "post", "/issues", { teamId: started.teamId, title });
	await open(page, started);

	await page.getByRole("button", { name: "Add issues from the list" }).click();
	await expect(page.getByRole("option")).toHaveCount(1);
	await page.getByRole("option", { name: new RegExp(title) }).click();

	await expect(page.locator("[data-issue]").filter({ hasText: title }).or(page.getByRole("link", { name: new RegExp(title) })).first()).toBeVisible();
	await expect(page).toHaveURL(new RegExp(`/cycles/${started.key}/`));
});

test("a status key moves the issue before the server answers, and two quick ones both land", async ({
	page,
}) => {
	const started = await runTeam(page);
	const title = `Moves in a cycle ${started.key}`;
	const issue = await writeAs<{ id: string; reference: string }>(page, "post", "/issues", {
		teamId: started.teamId,
		title,
		cycleId: started.cycle.id,
	});

	await open(page, started);

	const change = new RegExp(`/issues/${issue.id}$`);
	const answers: number[] = [];

	page.on("response", (response) => {
		if (change.test(new URL(response.url()).pathname) && response.request().method() === "PATCH") {
			answers.push(response.status());
		}
	});

	const release = await hold(page, change);

	await page.keyboard.press("j");
	await page.keyboard.press("4");
	await page.keyboard.press("3");
	release();

	await expect.poll(() => answers).toEqual([200, 200]);
});

test("a refused owner goes back and says why beside the choice", async ({ page }) => {
	const started = await runTeam(page);

	await writeAs(page, "post", `/teams/${started.teamId}/members`, {
		accountId: fixture().accountId,
	});
	await open(page, started);
	await refuse(page, /\/owner$/, 403);

	const owner = page.getByRole("button", { name: "owner" });
	const before = await owner.textContent();

	await owner.click();
	await page.getByRole("option", { name: "Rae Okafor" }).click();
	await expect(page.getByRole("alert").filter({ hasText: "permission" })).toBeVisible();
	await expect(owner).toHaveText(before ?? "");

	await page.unroute(/\/owner$/);

	const release = await hold(page, /\/owner$/);

	await owner.click();
	await page.getByRole("option", { name: "Rae Okafor" }).click();
	await expect(owner).toHaveText("Rae Okafor");

	const saved = page.waitForResponse((answer) => answer.url().endsWith("/owner"));

	release();
	expect((await saved).ok()).toBe(true);
	await page.reload();
	await expect(owner).toHaveText("Rae Okafor");
});
