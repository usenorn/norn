import { expect, test } from "@playwright/test";
import { at, fixture } from "./fixture";

const raised = 130;

test("a long docs tree arrives short and fills in without anybody asking", async ({ page }) => {
	const stamp = Date.now();

	await page.goto(at("/docs"));
	await page.evaluate(
		async ([workspaceId, called, count]) => {
			for (let from = 0; from < count; from += 10) {
				const answers = await Promise.all(
					Array.from({ length: 10 }, (_, index) =>
						fetch(`/v1/workspaces/${workspaceId}/docs`, {
							method: "POST",
							headers: { "content-type": "application/json" },
							body: JSON.stringify({
								title: `Zz shelf ${called} ${from + index}`,
								audience: { visibility: "workspace" },
								markdown: "Kept.",
							}),
						})
					)
				);

				if (answers.some((answer) => !answer.ok)) throw new Error("a doc was refused");
			}
		},
		[fixture().workspaceId, stamp, raised] as const
	);

	const served = await (await page.request.get(at("/docs"))).text();
	const markup = served.slice(0, served.lastIndexOf("<script"));

	expect(markup).not.toContain(`Zz shelf ${stamp} ${raised - 1}`);

	await page.goto(at("/docs"));

	const tree = page.getByRole("complementary", { name: "All docs" });
	const last = tree.getByRole("link", { name: `Zz shelf ${stamp} ${raised - 1}`, exact: true });

	await expect(tree.getByRole("link", { name: new RegExp(`^Zz shelf ${stamp} `) })).toHaveCount(raised);
	await last.focus();
	await expect(last).toBeInViewport();
	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/docs\/[0-9a-f-]+$/);
	await expect(page.getByRole("heading", { name: `Zz shelf ${stamp} ${raised - 1}` }).first()).toBeVisible();

	await page.setViewportSize({ width: 360, height: 760 });
	await page.goto(at("/docs"));
	await expect(
		page.getByRole("main").getByRole("link", { name: new RegExp(`^Zz shelf ${stamp} `) })
	).toHaveCount(raised);
});
