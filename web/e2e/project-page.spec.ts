import { expect, test, type Page } from "@playwright/test";
import { at, fixture } from "./fixture";
import { hold, refuse, undo, writeAs } from "./queues";

type Held = { id: string; slug: string; name: string };

async function start(page: Page, name: string): Promise<Held> {
	const slug = `p-${Date.now()}-${Math.floor(Math.random() * 1000)}`;
	const project = await writeAs<Held>(page, "post", "/projects", { name, slug });

	await page.goto(at(`/projects/${project.slug}`));
	await page.waitForLoadState("networkidle");

	return project;
}

function notices(page: Page) {
	return page.getByRole("region", { name: /Notifications/ });
}

test("a new project opens from the keyboard and is findable straight away", async ({ page }) => {
	const name = `Started ${Date.now()}`;

	await page.goto(at("/projects?new"));
	await page.waitForLoadState("networkidle");
	await page.getByRole("textbox", { name: "Name" }).fill(name);
	await page.getByRole("textbox", { name: "Name" }).press("Enter");

	await expect(page.getByRole("heading", { level: 1 })).toHaveText(name);

	await page.keyboard.press("ControlOrMeta+k");
	await page.getByRole("dialog").getByRole("combobox").fill(name);
	await expect(page.getByRole("dialog").getByRole("option", { name }).first()).toBeVisible();
});

test("an address already taken is said beside the address", async ({ page }) => {
	await page.goto(at("/projects?new"));
	await page.waitForLoadState("networkidle");
	await page.getByRole("textbox", { name: "Name" }).fill("Another one");
	await page.getByRole("textbox", { name: "Address" }).fill("billing");
	await page.getByRole("button", { name: "Start project" }).click();

	await expect(page.getByRole("textbox", { name: "Address" })).toHaveAttribute("aria-invalid", "true");
	await expect(page.getByRole("textbox", { name: "Name" })).toHaveValue("Another one");
});

test("a project's state changes at once and can be put back", async ({ page }) => {
	const project = await start(page, "Stateful");
	const release = await hold(page, new RegExp(`/projects/${project.id}$`));
	const state = page.getByRole("button", { name: "State", exact: true });

	await state.click();
	await page.getByRole("option", { name: "Paused" }).click();
	await expect(state).toHaveText("Paused");

	release();

	await undo(page);
	await expect(state).toHaveText("Planned");
	await page.reload();
	await expect(state).toHaveText("Planned");
});

test("a refused state goes back and says why beside the control", async ({ page }) => {
	const project = await start(page, "Refused state");

	await refuse(page, new RegExp(`/projects/${project.id}$`), 403);

	const state = page.getByRole("button", { name: "State", exact: true });

	await state.click();
	await page.getByRole("option", { name: "Paused" }).click();
	await expect(page.getByRole("alert").filter({ hasText: "Only the project lead" })).toBeVisible();
	await expect(state).toHaveText("Planned");
});

test("a link that fails to pin keeps what was typed", async ({ page }) => {
	const project = await start(page, "Links");

	await refuse(page, new RegExp(`/projects/${project.id}/links$`), 503);
	await page.getByRole("button", { name: "Pin a link" }).click();
	await page.getByRole("textbox", { name: "What it is" }).fill("Runbook");
	await page.getByRole("textbox", { name: "Address" }).fill("https://example.com/runbook");
	await page.getByRole("button", { name: "Pin it" }).click();

	await expect(page.getByRole("alert").filter({ hasText: "could not tell" })).toBeVisible();
	await expect(page.getByRole("textbox", { name: "What it is" })).toHaveValue("Runbook");

	await page.unroute(new RegExp(`/projects/${project.id}/links$`));
	await page.getByRole("button", { name: "Pin it" }).click();
	await expect(page.getByRole("link", { name: "Runbook" })).toBeVisible();

	await page.getByRole("button", { name: "Remove Runbook" }).click();
	await expect(page.getByRole("link", { name: "Runbook" })).toHaveCount(0);
	await notices(page).getByRole("button", { name: "Undo" }).click();
	await expect(page.getByRole("link", { name: "Runbook" })).toBeVisible();
});

test("an update appears as soon as it is posted", async ({ page }) => {
	await start(page, "Updates");
	await page.getByRole("link", { name: "Post an update" }).click();
	await page.getByRole("textbox", { name: "What changed" }).fill("The migration slipped a week.");
	await page.getByRole("button", { name: "Post update" }).click();

	await expect(page.getByRole("textbox", { name: "What changed" })).toHaveCount(0);
	await expect(page.getByText("The migration slipped a week.")).toBeVisible();
});

test("somebody taken off can be added back, and the search stays in use", async ({ page }) => {
	const project = await start(page, "Members");
	const search = page.getByRole("search").getByRole("searchbox");
	const taking = page.getByRole("button", { name: "Take Rae Okafor off Members" });

	await taking.click();
	await expect(taking).toHaveCount(0);
	await expect(notices(page).getByRole("button", { name: "Undo" })).toBeVisible();

	await search.fill("rae");

	const candidate = page.getByRole("search").getByRole("button", { name: /Rae Okafor/ });

	await expect(candidate).toBeVisible();

	const release = await hold(page, new RegExp(`/projects/${project.id}/members$`));

	await candidate.click();
	await expect(taking).toBeVisible();
	await expect(search).toBeEnabled();
	await expect(candidate).toHaveCount(0);

	const added = page.waitForResponse(
		(answer) => answer.request().method() === "POST" && answer.url().endsWith("/members")
	);

	release();
	expect((await added).ok()).toBe(true);
	await page.reload();
	await expect(taking).toBeVisible();
});

test("saving details shows the new name and survives a reload", async ({ page }) => {
	await start(page, "Before");
	await page.getByRole("button", { name: "Edit", exact: true }).click();
	await page.getByRole("textbox", { name: "Name", exact: true }).fill("After");
	await page.getByRole("button", { name: "Cancel" }).click();

	const discard = page.getByRole("alertdialog");

	await expect(discard).toContainText("Discard your changes?");
	await discard.getByRole("button", { name: "Cancel" }).click();
	await expect(page.getByRole("textbox", { name: "Name", exact: true })).toHaveValue("After");

	await page.getByRole("button", { name: "Save changes" }).click();
	await expect(page.getByRole("heading", { level: 1 })).toHaveText("After");
	await expect(page.getByRole("button", { name: "Save changes" })).toHaveCount(0);
	await page.reload();
	await expect(page.getByRole("heading", { level: 1 })).toHaveText("After");
});

test("deleting asks first and never flashes an unavailable page", async ({ page }) => {
	const project = await start(page, "Doomed");
	const seen: string[] = [];

	await page.exposeFunction("sawText", (text: string) => seen.push(text));
	await page.evaluate(() => {
		new MutationObserver(() => {
			if (document.body.innerText.includes("Project unavailable")) {
				void (window as unknown as { sawText: (text: string) => void }).sawText("unavailable");
			}
		}).observe(document.body, { childList: true, subtree: true });
	});

	await expect(page.getByRole("button", { name: "Archive project" })).toBeDisabled();
	await page.getByRole("button", { name: "Delete project" }).click();
	await page.getByRole("alertdialog").getByRole("button", { name: "Delete project" }).click();

	await expect(page).toHaveURL(new RegExp(`/${fixture().slug}/projects$`));
	await expect(page.getByRole("link", { name: project.name })).toHaveCount(0);
	expect(seen).toEqual([]);
});

async function openByLink(page: Page, project: Held) {
	await page.evaluate(
		([to, name]) => {
			document.getElementById("handover")?.remove();

			const link = document.createElement("a");

			link.id = "handover";
			link.href = to;
			link.textContent = `Over to ${name}`;
			document.body.append(link);
		},
		[at(`/projects/${project.slug}`), project.name] as const
	);
	await page.getByRole("link", { name: `Over to ${project.name}` }).click();
}

test("what was typed about one project never reaches the project opened next", async ({ page }) => {
	const second = await start(page, "Second project");
	const first = await start(page, "First project");
	const name = page.getByRole("textbox", { name: "Name", exact: true });
	const leaving = page.getByRole("alertdialog");

	await page.getByRole("button", { name: "Edit", exact: true }).click();
	await name.fill("Only for the first");
	await openByLink(page, second);
	await expect(leaving).toContainText("Leave without saving?");
	await leaving.getByRole("button", { name: "Cancel" }).click();
	await expect(name).toHaveValue("Only for the first");

	await openByLink(page, second);
	await leaving.getByRole("button", { name: "Leave without saving" }).click();
	await expect(page.getByRole("heading", { level: 1 })).toHaveText("Second project");
	await expect(name).toHaveCount(0);

	await page.getByRole("button", { name: "Edit", exact: true }).click();
	await expect(name).toHaveValue("Second project");
	await name.fill("Second renamed");
	await page.getByRole("button", { name: "Save changes" }).click();
	await expect(page.getByRole("heading", { level: 1 })).toHaveText("Second renamed");
	await page.goto(at(`/projects/${first.slug}`));
	await expect(page.getByRole("heading", { level: 1 })).toHaveText("First project");
});

test("Undo after opening another project changes the project it was about", async ({ page }) => {
	const second = await start(page, "Bystander");
	const first = await start(page, "Moved");
	const state = page.getByRole("button", { name: "State", exact: true });

	await state.click();
	await page.getByRole("option", { name: "Paused" }).click();
	await expect(notices(page).getByRole("button", { name: "Undo" })).toBeVisible();
	await openByLink(page, second);
	await expect(page.getByRole("heading", { level: 1 })).toHaveText("Bystander");

	const sent = page.waitForRequest((request) => request.method() === "PATCH");

	await undo(page);
	expect((await sent).url()).toContain(first.id);
	await expect(state).toHaveText("Planned");
	await page.reload();
	await expect(state).toHaveText("Planned");
	await page.goto(at(`/projects/${first.slug}`));
	await expect(state).toHaveText("Planned");
});

test("an update being written is not thrown away without asking", async ({ page }) => {
	await start(page, "Drafted");
	await page.getByRole("link", { name: "Post an update" }).click();

	const said = page.getByRole("textbox", { name: "What changed" });

	await said.fill("Half a thought");
	await page.getByRole("link", { name: "Projects", exact: true }).first().click();
	await expect(page.getByRole("alertdialog")).toContainText("Leave without saving?");
	await page.getByRole("alertdialog").getByRole("button", { name: "Cancel" }).click();
	await expect(said).toHaveValue("Half a thought");

	await page.getByRole("button", { name: "Cancel" }).click();
	await page.getByRole("alertdialog").getByRole("button", { name: "Discard update" }).click();
	await expect(said).toHaveCount(0);
});

test("bringing a project back says why it was refused beside the button", async ({ page }) => {
	const project = await start(page, "Shelved");

	await page.getByRole("button", { name: "State", exact: true }).click();
	await page.getByRole("option", { name: "Completed" }).click();
	await page.getByRole("button", { name: "Archive project" }).click();

	const notice = page.getByRole("alert").filter({ hasText: "This project is archived" });

	await expect(notice).toBeVisible();
	await refuse(page, new RegExp(`/projects/${project.id}/unarchive$`), 403);
	await notice.getByRole("button", { name: "Bring it back" }).click();
	await expect(notice.getByText("Only the project lead")).toBeVisible();
});

test("focus stays by the members and the links when a row removes itself", async ({ page }) => {
	const project = await start(page, "Focused");

	await writeAs(page, "post", `/projects/${project.id}/links`, {
		label: "Runbook",
		url: "https://example.com/runbook",
	});
	await page.reload();
	await page.waitForLoadState("networkidle");
	await page.getByRole("button", { name: "Remove Runbook" }).focus();
	await page.keyboard.press("Enter");
	await expect(page.getByRole("link", { name: "Runbook" })).toHaveCount(0);
	await expect(page.getByRole("button", { name: "Pin a link" })).toBeFocused();

	await page.getByRole("button", { name: "Take Rae Okafor off Focused" }).focus();
	await page.keyboard.press("Enter");
	await expect(page.getByRole("button", { name: "Take Rae Okafor off Focused" })).toHaveCount(0);
	await expect(page.getByRole("search").getByRole("searchbox")).toBeFocused();
});
