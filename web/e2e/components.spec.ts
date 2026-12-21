import { expect, test, type Locator } from "@playwright/test";
import { expectBoardLive } from "./board";
import { at, fixture } from "./fixture";

async function bounds(control: Locator) {
	await expect(control).toBeVisible();
	return control.evaluate(async (element) => {
		await document.fonts.ready;
		const { x, y, width, height } = element.getBoundingClientRect();
		return { x, y, width, height };
	});
}

test("selecting a row exchanges the shortcut and bulk bars without moving the list", async ({ page }) => {
	await page.goto(at("/issues"));
	const row = page.locator("[data-issue]").first();
	const title = row.locator("[data-row-anchor]");
	const before = await bounds(row);
	const anchor = await bounds(title);
	expect(before.height).toBe(36);

	await row.hover();
	await row.getByRole("checkbox").click();
	await expect(page.getByRole("region", { name: "Bulk actions" })).toBeVisible();
	expect(await bounds(row)).toEqual(before);
	expect(await bounds(title)).toEqual(anchor);

	await page.keyboard.press("Escape");
	await expect(page.getByRole("region", { name: "Bulk actions" })).toBeHidden();
	expect(await bounds(row)).toEqual(before);
});

for (const layout of ["list", "board"]) {
	test(`${layout} distinguishes the keyboard cursor from selection without moving the issue`, async ({ page }) => {
		await page.goto(at(`/issues?layout=${layout}`));
		const row = page.locator('[data-issue][data-cursor="true"]').first();
		const before = await bounds(row);
		const cursor = await row.evaluate((element) => getComputedStyle(element).backgroundColor);
		await expect(row).toHaveCSS("box-shadow", "none");
		await row.hover();
		await expect(row).toHaveCSS("background-color", cursor);
		const check = row.getByRole("checkbox");
		await check.click();
		await expect(check).toBeChecked();
		await expect(row).not.toHaveCSS("background-color", cursor);
		await expect(row).toHaveCSS("box-shadow", "none");
		await expect(row).toHaveCSS("outline-width", "2px");
		expect(await bounds(row)).toEqual(before);
		await page.keyboard.press("Escape");
		await expect(check).not.toBeChecked();
		await expect(row).toHaveCSS("background-color", cursor);
	});
}

test("board checkboxes stay centered beside the issue ID through selection", async ({ page }) => {
	await page.goto(at("/issues?layout=board"));
	await expectBoardLive(page);
	const [first, second] = fixture().issues;
	const card = page.locator(`[data-issue="${first.id}"]`);
	await card.scrollIntoViewIfNeeded();
	const reference = card.getByText(first.reference, { exact: true });
	const check = card.getByRole("checkbox", { name: `Select ${first.reference}` });
	const other = page.getByRole("checkbox", { name: `Select ${second.reference}` });
	const idle = await bounds(reference);
	const title = await bounds(card.locator("[data-row-anchor]"));

	await card.hover();
	const box = await bounds(check);
	expect(box.x - idle.x - idle.width).toBe(8);
	expect(box.y + box.height / 2).toBe(idle.y + idle.height / 2);
	expect(await bounds(reference)).toEqual(idle);
	await check.click();
	await expect(check).toBeChecked();
	expect(await other.evaluate((node) => node.checkVisibility({ opacityProperty: true }))).toBe(true);
	expect(await bounds(check)).toEqual(box);
	expect(await bounds(reference)).toEqual(idle);
	expect(await bounds(card.locator("[data-row-anchor]"))).toEqual(title);
});

test("the issue header leaves space around 44px touch targets at 360px", async ({ page }) => {
	await page.setViewportSize({ width: 360, height: 800 });
	await page.goto(at("/issues/" + fixture().issues[0].reference));
	const header = await bounds(page.locator('[data-slot="page-bar"]'));
	const back = await bounds(page.getByRole("link", { name: "Back to the list" }));
	const menu = await bounds(page.getByRole("button", { name: "More on this issue" }));
	expect(back.height).toBe(44);
	expect(menu.height).toBe(back.height);
	expect(menu.y).toBe(back.y);
	expect(back.y).toBeGreaterThan(header.y);
	expect(back.y + back.height).toBeLessThan(header.y + header.height);
	expect(menu.x + menu.width).toBeLessThan(header.x + header.width);
});

test("disabled issue actions keep their shortcut legible in the dark theme", async ({ page }) => {
	await page.emulateMedia({ colorScheme: "dark" });
	await page.goto(at("/issues?layout=board"));
	await page.getByRole("button", { name: "New issue", exact: true }).first().click();
	const submit = page.getByRole("dialog").getByRole("button", { name: "Create issue" });
	await expect(submit).toBeDisabled();
	await expect(submit).toHaveCSS("opacity", "1");
	const ink = await submit.evaluate((element) => getComputedStyle(element).color);
	await expect(submit.locator("kbd")).toHaveCSS("color", ink);
});

test("all issue properties fit above the composer actions at 360px", async ({ page }) => {
	await page.setViewportSize({ width: 360, height: 800 });
	await page.goto(at("/issues?layout=list"));
	await page.getByRole("button", { name: "New issue", exact: true }).first().click();
	const dialog = page.getByRole("dialog");
	const date = dialog.getByRole("button", { name: "Due date", exact: true });
	const submit = dialog.getByRole("button", { name: "Create issue" });
	await expect(date).toBeInViewport({ ratio: 1 });
	await expect(submit).toBeInViewport({ ratio: 1 });
	const property = await bounds(date);
	const action = await bounds(submit);
	expect(property.y + property.height).toBeLessThan(action.y);
});

test("opening an issue and dragging a file keep the comment actions in place", async ({ page }) => {
	const chunks = Promise.withResolvers<void>();
	await page.route("**/_app/immutable/nodes/*.js", async (route) => {
		await chunks.promise;
		await route.continue();
	});
	await page.setViewportSize({ width: 1366, height: 900 });
	await page.goto(at(`/issues/${fixture().issues[0].reference}`), { waitUntil: "commit" });
	const comment = page.getByRole("button", { name: "Comment", exact: true });
	const before = await bounds(comment).finally(chunks.resolve);
	const editor = page.getByRole("textbox", { name: "Write a comment" });
	await expect(editor).toBeVisible();
	await expect.poll(() => bounds(comment)).toEqual(before);
	await editor.dispatchEvent("dragover");
	expect(await bounds(comment)).toEqual(before);
	await editor.dispatchEvent("dragleave");
	expect(await bounds(comment)).toEqual(before);
});

test("command results scroll inside a fixed surface with reduced motion", async ({ page }) => {
	await page.emulateMedia({ reducedMotion: "reduce" });
	await page.goto(at("/issues"));
	await page.getByRole("button", { name: /^Search/ }).first().click();
	const dialog = page.getByRole("dialog");
	const query = dialog.getByRole("combobox");
	const frame = await bounds(dialog);
	const field = await bounds(query);
	await expect(dialog).toHaveCSS("animation-name", "none");
	await query.fill("unmatched-query-for-geometry-check");
	await expect(dialog.getByText(/Nothing matches/)).toBeVisible();
	expect(await bounds(dialog)).toEqual(frame);
	expect(await bounds(query)).toEqual(field);
	await page.keyboard.press("Escape");
	await expect(dialog).toBeHidden();
});

test("settings keep the same column across forms, lists, team details and account pages", async ({ page }) => {
	await page.setViewportSize({ width: 1440, height: 780 });
	await page.goto(at("/settings"));
	const navigation = page.getByRole("navigation", { name: "Settings", exact: true });
	const heading = page.getByRole("heading", { level: 1 });
	const header = page.locator("main .settings-heading");
	const content = page.locator("main .settings-content");
	const { x, width } = await bounds(content);
	const title = await bounds(heading);
	expect(width).toBe(864);
	expect(await bounds(header)).toMatchObject({ x, width });

	for (const name of ["Members", "Audit log", "Labels"]) {
		await navigation.getByRole("link", { name, exact: true }).click();
		await expect(heading).toHaveText(name);
		expect(await bounds(heading)).toMatchObject({ x: title.x, y: title.y });
		expect(await bounds(header)).toMatchObject({ x, width });
		expect(await bounds(content)).toMatchObject({ x, width });
		if (name === "Members") {
			expect(await bounds(page.getByRole("tablist"))).toMatchObject({ x, width });
		}
	}

	await page.goto(at(`/settings/teams/${fixture().teamKey}/general`));
	expect(await bounds(page.getByRole("navigation", { name: "Breadcrumb" }))).toMatchObject({ x, width });
	expect(await bounds(content)).toMatchObject({ x, width });
	await page.goto("/settings/tokens");
	expect(await bounds(content)).toMatchObject({ x, width });
});

test("settings reveal the active link on short screens and keep mobile gutters after navigation", async ({ page }) => {
	await page.setViewportSize({ width: 1152, height: 640 });
	await page.goto(at("/settings/ai-provider"));
	await expect(page.getByRole("link", { name: "AI provider" })).toBeInViewport({ ratio: 1 });

	await page.setViewportSize({ width: 360, height: 780 });
	const content = page.locator("main .settings-content");
	expect(await bounds(content)).toMatchObject({ x: 16, width: 328 });
	await page.getByRole("button", { name: "Open settings navigation" }).click();
	const sheet = page.getByRole("dialog");
	const members = sheet.getByRole("link", { name: "Members", exact: true });
	expect((await bounds(members)).height).toBe(44);
	await members.click();
	await expect(sheet).toBeHidden();
	await expect(page.getByRole("heading", { level: 1 })).toHaveText("Members");
	expect(await bounds(content)).toMatchObject({ x: 16, width: 328 });

	await page.setViewportSize({ width: 960, height: 640 });
	await expect(page.getByRole("link", { name: "Members", exact: true })).toBeInViewport({ ratio: 1 });
});

test("the settings directory keeps a draft across sections and opens a field group by keyboard", async ({ page }) => {
	await page.goto(at("/settings"));
	const main = page.getByRole("main");
	const identity = main.getByRole("link", { name: /Edit identity/ });
	await identity.click();
	const field = main.getByRole("textbox", { name: "Name", exact: true });
	const original = await field.inputValue();
	await field.fill("Unpublished workspace name");
	await expect(main.getByRole("button", { name: "Save changes" })).toBeVisible();
	await main.getByRole("link", { name: "General", exact: true }).click();
	await expect(identity).toContainText("Unpublished workspace name");
	await page.keyboard.press("/");
	const search = page.getByRole("dialog").getByRole("combobox");
	await search.fill("timezone");
	await search.press("Enter");
	await expect(main.getByRole("button", { name: "Week starts on" })).toBeVisible();
	await page.keyboard.press("Escape");
	await expect(identity).toContainText("Unpublished workspace name");
	await main.getByRole("button", { name: "Discard" }).click();
	await expect(identity).toContainText(original);
});

test("saving from another section reveals the invalid workspace field", async ({ page }) => {
	await page.goto(at("/settings?section=identity"));
	const main = page.getByRole("main");
	const name = main.getByRole("textbox", { name: "Name", exact: true });
	const original = await name.inputValue();
	await name.fill("   ");
	const save = main.getByRole("button", { name: "Save changes" });
	await expect(save).toBeEnabled();
	await main.getByRole("link", { name: "General", exact: true }).click();
	await main.getByRole("link", { name: /^Time & defaults/ }).click();
	await expect(main.getByRole("button", { name: "Week starts on" })).toBeVisible();
	await save.click();
	await expect(name).toBeVisible();
	await expect(main.getByText("Enter a workspace name.")).toBeVisible();
	await main.getByRole("button", { name: "Discard" }).click();
	await expect(name).toHaveValue(original);
});

test("settings selects keep the Console inset and curvature through keyboard interaction", async ({ page }) => {
	await page.goto(at("/settings"));
	await page.getByRole("link", { name: /^Time & defaults/ }).click();
	const trigger = page.getByRole("button", { name: "Timezone" });
	const closed = await bounds(trigger);
	const caret = await bounds(trigger.locator("svg").last());
	expect(closed.height).toBe(32);
	expect(closed.x + closed.width - caret.x - caret.width).toBe(12);
	expect(caret.y + caret.height / 2).toBe(closed.y + closed.height / 2);
	await expect(trigger).toHaveCSS("padding-right", "36px");
	await expect(trigger).toHaveCSS("corner-shape", "superellipse(2)");
	await trigger.press("ArrowDown");
	await expect(page.getByRole("listbox")).toBeVisible();
	expect(await bounds(trigger)).toEqual(closed);
	await page.keyboard.press("Escape");
	await expect(trigger).toBeFocused();
	expect(await bounds(trigger)).toEqual(closed);
});

test("editing workspace settings leaves the form in place when save controls appear", async ({ page }) => {
	await page.goto(at("/settings"));
	await page.getByRole("link", { name: /Edit identity/ }).click();
	const name = page.getByRole("textbox", { name: "Name", exact: true });
	const before = await bounds(name);
	const original = await name.inputValue();
	await name.fill("Northwind changed");
	await expect(page.getByRole("button", { name: "Save changes" })).toBeVisible();
	const { x, width } = await bounds(page.locator("main .settings-content"));
	expect(await bounds(page.getByRole("status").filter({ hasText: "Save changes" }))).toMatchObject({ x, width });
	expect(await bounds(name)).toEqual(before);
	await page.getByRole("button", { name: "Discard" }).click();
	await expect(page.getByRole("button", { name: "Save changes" })).toBeHidden();
	await expect(name).toHaveValue(original);
	expect(await bounds(name)).toEqual(before);
});

test("a partially selected webhook group stays visible and selectable by keyboard", async ({ page }) => {
	await page.setViewportSize({ width: 360, height: 800 });
	await page.goto(at("/settings/webhooks?section=new"));
	const group = page.getByRole("checkbox", { name: "Issues", exact: true });
	const created = page.locator('[id="event-issue.created"]');
	await group.press("Space");
	await expect(created).toBeChecked();
	const selected = await group.evaluate((node) => getComputedStyle(node).backgroundColor);
	await created.press("Space");
	await expect(group).toHaveAttribute("aria-checked", "mixed");
	await expect(group).toHaveCSS("background-color", selected);
	await expect(group.locator("svg")).toBeVisible();
	await group.press("Space");
	await expect(group).toBeChecked();
	await expect(created).toBeChecked();
});

test("webhook event counts and keyboard selection survive collapsing the group", async ({ page }) => {
	await page.setViewportSize({ width: 360, height: 800 });
	await page.goto(at("/settings/webhooks?section=new"));
	const issues = page.getByRole("checkbox", { name: "Issues", exact: true });
	const toggle = page.getByRole("button", { name: /^Issues, \d+ of \d+ selected$/ });
	const created = page.locator('[id="event-issue.created"]');
	const before = await bounds(issues);
	await created.press("Space");
	await expect(toggle).toHaveAccessibleName(/^Issues, 1 of /);
	await toggle.press("Enter");
	await expect(created).toBeHidden();
	await expect(toggle).toHaveAttribute("aria-expanded", "false");
	await expect(issues).toHaveAttribute("aria-checked", "mixed");
	await toggle.press("Enter");
	await expect(created).toBeChecked();
	expect((await bounds(issues)).height).toBe(before.height);
});

test("a direct registration link keeps icon selection available after hydration", async ({ page }) => {
	await page.setViewportSize({ width: 360, height: 800 });
	await page.goto(at("/settings/agents?register=1"));
	const main = page.getByRole("main");
	await expect(main.getByRole("heading", { name: "Register an agent" })).toBeVisible();
	const engineering = main.getByRole("radio", { name: "Engineering" });
	await engineering.check();
	await expect(engineering).toBeChecked();
	await expect(main.locator('input[name="icon"]:checked')).toHaveCount(1);
});

test("field feedback does not push the next action down at 360px", async ({ page }) => {
	await page.context().clearCookies();
	await page.setViewportSize({ width: 360, height: 800 });
	await page.goto("/sign-in");
	const email = page.getByRole("textbox", { name: "Email" });
	const submit = page.getByRole("button", { name: "Continue" });
	const field = await bounds(email);
	const action = await bounds(submit);
	await email.fill("invalid@local");
	await submit.click();
	await expect(page.getByText("Enter a valid email address.")).toBeVisible();
	expect(await bounds(email)).toEqual(field);
	expect(await bounds(submit)).toEqual(action);
});
