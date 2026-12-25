import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";

async function raiseLooseProject(page: Page, name: string, address: string) {
	await page.evaluate(
		async ([workspaceId, called, slug]) => {
			const answer = await fetch(`/v1/workspaces/${workspaceId}/projects`, {
				method: "POST",
				headers: { "content-type": "application/json" },
				body: JSON.stringify({ name: called, slug }),
			});

			if (!answer.ok) {
				throw new Error(`the project was refused: ${answer.status} ${await answer.text()}`);
			}
		},
		[fixture().workspaceId, name, address] as const
	);
}

test("a team's projects leave out the ones no team has claimed", async ({ page }) => {
	const stamp = Date.now();
	const loose = `Loose project ${stamp}`;

	await page.goto(at("/my-tasks"));
	await raiseLooseProject(page, loose, `loose-${stamp}`);

	await page.goto(at(`/teams/${fixture().teamKey}/projects`));

	await expect(page.getByRole("link", { name: /Billing/ }).first()).toBeVisible();
	await expect(page.getByText(loose)).toHaveCount(0);

	await page.goto(at("/projects"));

	await expect(page.getByRole("link", { name: /Billing/ }).first()).toBeVisible();
	await expect(page.getByText(loose)).toBeVisible();
});

test("the sidebar points a team at its own address, and marks only that entry", async ({ page }) => {
	await page.goto(at("/my-tasks"));

	const sidebar = page.getByRole("complementary");

	await sidebar.locator(`a[href$="/teams/${fixture().teamKey}/projects"]`).click();

	await expect(page).toHaveURL(new RegExp(`/teams/${fixture().teamKey}/projects$`));
	await expect(sidebar.getByRole("link", { name: "Projects" }).first()).not.toHaveAttribute(
		"aria-current",
		"page"
	);
});

test("an old link carrying a team in the query lands on that team's page", async ({ page }) => {
	await page.goto(at("/teams/" + fixture().teamKey + "/projects"));

	const teamId = await page.evaluate(
		async ([workspaceId, key]) => {
			const answer = await fetch(`/v1/workspaces/${workspaceId}/teams`);
			const teams = (await answer.json()) as { id: string; key: string }[];

			return teams.find((team) => team.key === key)?.id ?? "";
		},
		[fixture().workspaceId, fixture().teamKey] as const
	);

	await page.goto(at(`/projects?teamId=${teamId}&archived=0`));

	await expect(page).toHaveURL(
		new RegExp(`/teams/${fixture().teamKey}/projects\\?archived=0$`)
	);
});

test("project actions and titles stay visible at 360px while editing", async ({ page }) => {
	await page.setViewportSize({ width: 360, height: 780 });
	await page.goto(at(`/teams/${fixture().teamKey}/projects`));

	const bar = page.locator('[data-slot="page-bar"]');
	const title = bar.getByRole("heading", { level: 1 });
	await expect(title).toBeVisible();
	await expect(bar.getByRole("link", { name: "All projects" })).toBeInViewport({ ratio: 1 });
	await expect(bar.getByRole("link", { name: "New project" })).toBeInViewport({ ratio: 1 });
	await bar.getByRole("link", { name: "Show archived" }).click();
	await expect(bar.getByRole("link", { name: "Hide archived" })).toBeInViewport({ ratio: 1 });
	await expect(title).toBeVisible();

	await page.goto(at("/projects/billing"));
	await expect(title).toHaveText("Billing");
	const height = await bar.evaluate((node) => node.clientHeight);
	await bar.getByRole("button", { name: "Edit", exact: true }).click();
	await page.getByRole("textbox", { name: "Name", exact: true }).fill("Changed project title");
	await expect(title).toBeVisible();
	await expect(bar.getByRole("button", { name: "Save changes" })).toBeInViewport({ ratio: 1 });
	expect(await bar.evaluate((node) => node.scrollWidth - node.clientWidth)).toBe(0);
	expect(await bar.evaluate((node) => node.clientHeight)).toBe(height);
	await bar.getByRole("button", { name: "Cancel" }).click();
	await expect(title).toHaveText("Billing");
});
