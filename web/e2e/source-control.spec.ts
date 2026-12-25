import { createServer, type Server } from "node:http";
import type { AddressInfo } from "node:net";
import { expect, test, type Page } from "@playwright/test";
import { at } from "./fixture";
import { hold, refuse, undo } from "./queues";

test.describe.configure({ mode: "serial" });

const hidden = "acme/hidden";
const label = `Forge ${Date.now().toString(36)}`;

let forge: Server;
let address: string;
let working = true;

test.beforeAll(async () => {
	forge = createServer((request, response) => {
		const path = decodeURIComponent(request.url ?? "");

		request.resume();
		request.on("end", () => {
			const status = !working || request.headers["private-token"] !== "good-token" ? 401 : 200;
			const answer = (code: number, body: unknown) =>
				response.writeHead(code, { "content-type": "application/json" }).end(JSON.stringify(body));

			if (status === 401) return answer(401, {});
			if (path === "/api/v4/user") return answer(200, { username: "norn-bot" });
			if (path.includes(hidden)) return answer(404, {});
			if (path.endsWith("/hooks")) return answer(201, { id: 7 });

			const name = path.replace("/api/v4/projects/", "").split("?")[0];

			return answer(200, {
				id: [...name].reduce((sum, letter) => sum * 31 + letter.charCodeAt(0), 7) % 1_000_000_007,
				path_with_namespace: name,
				web_url: `${address}/${name}`,
				default_branch: "main",
			});
		});
	});

	await new Promise<void>((ready) => forge.listen(0, "127.0.0.1", ready));
	address = `http://127.0.0.1:${(forge.address() as AddressInfo).port}`;
});

test.beforeEach(() => {
	working = true;
});

test.afterAll(() => new Promise((closed) => forge.close(closed)));

const button = (page: Page, name: string) => page.getByRole("button", { name, exact: true });
const row = (page: Page, text: string) => page.getByRole("main").getByRole("listitem").filter({ hasText: text });

async function openConnection(page: Page) {
	await page.goto(at("/settings/source-control"));
	await row(page, label).getByRole("link", { name: "Manage" }).click();
	await expect(page.getByRole("heading", { level: 1 })).toContainText(label);
}

async function openRepository(page: Page) {
	await page.goto(at("/settings/source-control"));
	await row(page, "acme/api").getByRole("link", { name: "Manage" }).click();
	await expect(page.getByRole("heading", { level: 1 })).toHaveText("acme/api");
}

test("a refused token keeps what was typed, and a good one lands in the list", async ({ page }) => {
	await page.goto(at("/settings/source-control"));
	await page.waitForLoadState("networkidle");
	await page.locator("summary", { hasText: "Connect without the application" }).click();
	await page.getByLabel("Platform").selectOption("gitlab");
	await page.getByLabel("Address").fill(address);
	await page.getByLabel("Name", { exact: true }).fill(label);

	const token = page.getByLabel("Personal access token");

	await token.fill("wrong-token");
	await button(page, "Hold it").click();
	await expect(token).toHaveAttribute("aria-invalid", "true");
	await expect(token).toHaveValue("wrong-token");
	await expect(page.getByLabel("Address")).toHaveValue(address);

	await token.fill("good-token");

	const release = await hold(page, /source-control\?\/connect/);

	await button(page, "Hold it").click();
	await expect(page.getByRole("button", { name: "Checking the token" })).toBeDisabled();
	await expect(token).toBeDisabled();
	release();
	await expect(row(page, label)).toContainText("Working");
	await expect(page.getByText(`${label} is connected`)).toBeVisible();
	await expect(token).toBeHidden();
});

test("connecting several names keeps only the refused one to try again", async ({ page }) => {
	await openConnection(page);
	await page.getByRole("link", { name: "Connect a repository" }).click();

	const typed = page.getByLabel("Or name one yourself");

	await expect(typed).toBeVisible();
	await page.waitForLoadState("networkidle");
	await typed.fill("not a name");
	await button(page, "Add it").click();
	await expect(page.getByRole("alert")).toContainText("Write it as owner/name");

	for (const name of ["acme/api", "acme/web", "acme/typo", hidden]) {
		await typed.fill(name);
		await typed.press("Enter");
		await expect(button(page, `Remove ${name}`)).toBeVisible();
	}

	await button(page, "Remove acme/typo").click();
	await expect(button(page, "Remove acme/typo")).toHaveCount(0);

	const release = await hold(page, /repositories\/connect/);

	await button(page, "Connect them").click();
	await expect(page.getByRole("button", { name: "Connecting 3 repositories" })).toBeDisabled();
	release();

	const notice = page.getByRole("alert").filter({ hasText: "Some repositories were not connected" });

	await expect(notice).toContainText(hidden);
	await expect(notice).toContainText("2 repositories connected");
	await expect(button(page, `Remove ${hidden}`)).toBeVisible();
	await expect(button(page, "Remove acme/api")).toHaveCount(0);
	await expect(page.getByText(/Already connected: .*acme\/api/)).toBeVisible();

	await button(page, `Remove ${hidden}`).click();
	await typed.fill("acme/docs");
	await typed.press("Enter");
	await button(page, "Connect them").click();
	await page.waitForURL(/settings\/source-control$/);
	await expect(page.getByText("Connected 1 repository")).toBeVisible();
	await expect(row(page, "acme/docs")).toBeVisible();
});

test("repository settings answer at once and take back a refused change where it was made", async ({ page }) => {
	await openRepository(page);
	await page.waitForLoadState("networkidle");

	const announce = page.getByRole("checkbox", { name: "Carry the issue description too" });
	const direction = page.getByLabel("Direction");
	const release = await hold(page, /source-control\/repositories\/[^/]+$/);

	await announce.click();
	await expect(announce).toBeChecked();
	await expect(announce).toBeEnabled();
	await direction.selectOption("inbound");
	await expect(direction).toHaveValue("inbound");

	const directionSaved = page.waitForResponse(
		(answer) =>
			answer.request().method() === "PATCH" &&
			(answer.request().postData() ?? "").includes("syncDirection")
	);

	release();
	expect((await directionSaved).status()).toBe(200);
	await page.reload();
	await expect(announce).toBeChecked();
	await expect(direction).toHaveValue("inbound");
	await page.waitForLoadState("networkidle");

	await refuse(page, /source-control\/repositories\/[^/]+$/, 403);
	await announce.click();
	await expect(page.getByRole("alert")).toContainText("administrator");
	await expect(announce).toBeChecked();
});

test("a route is added, removed, and put back", async ({ page }) => {
	await openRepository(page);
	await page.waitForLoadState("networkidle");

	const team = page.getByLabel("Team");
	const path = page.getByRole("textbox", { name: "Path" });
	const added = button(page, "Remove the route for services/api");
	const first = await team.locator("option").nth(1).getAttribute("value");

	await team.selectOption(first);
	await path.fill("services/api");
	await button(page, "Add a route").click();
	await expect(added).toBeVisible();
	await expect(path).toHaveValue("");

	await team.selectOption(first);
	await path.fill("services/api");
	await button(page, "Add a route").click();
	await expect(path).toHaveAttribute("aria-invalid", "true");
	await expect(path).toHaveValue("services/api");

	await refuse(page, /source-control\/routes\//, 403);
	await added.click();
	await expect(row(page, "services/api").getByRole("alert")).toContainText("administrator");
	await page.unroute(/source-control\/routes\//);

	await added.click();
	await expect(added).toHaveCount(0);
	await undo(page);
	await expect(added).toBeVisible();
});

test("a member is found by name, mapped, and unmapped with a way back", async ({ page }) => {
	const login = `handle-${Date.now().toString(36)}`;

	await page.goto(at("/settings/source-control/identities"));
	await page.waitForLoadState("networkidle");

	const member = page.getByLabel("Member");

	await member.click();
	await page.getByRole("listbox").getByRole("option").first().click();
	await expect(member).not.toHaveText("Choose a member");

	const name = (await member.innerText()).trim();

	await page.getByLabel("Platform").selectOption("gitlab");
	await page.getByRole("textbox", { name: "Handle" }).fill(login);
	await button(page, "Map them").click();
	await expect(row(page, login)).toContainText(name);
	await expect(page.getByRole("textbox", { name: "Handle" })).toHaveValue("");

	await button(page, `Unmap ${login}`).click();
	await expect(row(page, login)).toHaveCount(0);
	await undo(page);
	await expect(row(page, login)).toContainText(name);
	await page.reload();
	await expect(row(page, login)).toContainText(name);
	await page.waitForLoadState("networkidle");
	await button(page, `Unmap ${login}`).click();
	await expect(row(page, login)).toHaveCount(0);
});

test("a check says what it found, and disconnecting asks first", async ({ page }) => {
	await openConnection(page);
	await page.waitForLoadState("networkidle");
	await button(page, "Check it now").click();
	await expect(page.getByText("Checked just now. It is working")).toBeVisible();

	working = false;
	await button(page, "Check it now").click();
	await expect(page.getByRole("alert").first()).toBeVisible();
	await expect(page.getByText(/Not working —/)).toBeVisible();

	working = true;

	const token = page.getByLabel("Personal access token");

	await token.fill("wrong-token");
	await button(page, "Replace it").click();
	await expect(token).toHaveAttribute("aria-invalid", "true");
	await expect(token).toHaveValue("wrong-token");
	await token.fill("good-token");
	await button(page, "Replace it").click();
	await expect(page.getByText("Working.", { exact: false }).first()).toBeVisible();
	await expect(token).toHaveValue("");

	const asking = page.getByRole("alertdialog", { name: `Disconnect ${label}?` });

	await refuse(page, /source-control\/connections\/[^/]+$/, 403);
	await button(page, "Disconnect").click();
	await asking.getByRole("button", { name: "Disconnect" }).click();
	await expect(asking.getByRole("alert")).toContainText("administrator");
	await page.unroute(/source-control\/connections\/[^/]+$/);
	await asking.getByRole("button", { name: "Disconnect" }).click();
	await page.waitForURL(/settings\/source-control$/);
	await expect(page.getByText(`${label} is disconnected`)).toBeVisible();
	await expect(row(page, label)).toHaveCount(0);
	await expect(row(page, "acme/api")).toHaveCount(0);
});

test("an installation link that ran out says so and leaves the address", async ({ page }) => {
	await page.goto(at("/settings/source-control?failed=expired"));
	await expect(page.getByText("That took too long, or it had already been used. Start again.")).toBeVisible();
	await expect(page).toHaveURL(/settings\/source-control$/);

	await page.goto(at("/settings/source-control?installations=long-gone"));
	await expect(page.getByText("That took too long, or it had already been used. Start again.")).toBeVisible();
});

test("source control fits a 360px phone", async ({ page }) => {
	await page.setViewportSize({ width: 360, height: 780 });

	for (const path of ["", "/identities", "/repositories/connect"]) {
		await page.goto(at(`/settings/source-control${path}`));
		expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
	}
});
