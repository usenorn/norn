import { readFileSync } from "node:fs";
import { expect, test, type Page } from "@playwright/test";
import { at, fixture, ordinaryStatePath, statePath } from "./fixture";

const mail = process.env.NORN_E2E_MAILPIT ?? "http://localhost:8025";
const password = "Sequoia-Winter-2026";
const signedOut = { cookies: [], origins: [] };

type Message = { ID: string; Subject: string; To: { Address: string }[] };

async function newestCode(page: Page, email: string, not?: string): Promise<string> {
	let found = "";

	await expect
		.poll(
			async () => {
				const box = await page.request.get(`${mail}/api/v1/search?query=to:${email}&limit=5`);
				const { messages } = (await box.json()) as { messages: Message[] };

				for (const { ID } of messages) {
					const body = await page.request.get(`${mail}/api/v1/message/${ID}`);
					const { Text } = (await body.json()) as { Text: string };
					const code = /\b(\d{6})\b/.exec(Text)?.[1];

					if (code) {
						found = code;
						break;
					}
				}

				return found !== "" && found !== not;
			},
			{ timeout: 20_000 }
		)
		.toBe(true);

	return found;
}

async function enterEmail(page: Page, email: string) {
	await page.goto("/sign-in");
	await expect(page.getByRole("button", { name: "Pause animation" })).toBeVisible();
	await page.getByLabel("Email", { exact: true }).fill(email);
	await page.getByRole("button", { name: "Continue" }).click();
	await expect(page.getByLabel("Password", { exact: true })).toBeFocused();
}

test.describe("signing in", () => {
	test.use({ storageState: signedOut });

	test("a second code replaces the first, opens the workspace, and signing out ends there", async ({
		page,
	}) => {
		test.setTimeout(120_000);

		const { email } = fixture().outsider;

		await enterEmail(page, email);
		await page.getByLabel("Password", { exact: true }).fill(password);
		await page.getByRole("button", { name: "Sign in" }).click();
		await expect(page.getByLabel("Six-digit sign-in code")).toBeFocused();

		const first = await newestCode(page, email);

		await page.getByRole("button", { name: "No email?" }).click();
		await expect(page.getByText(/ask for another code in 00:/)).toBeVisible();

		await page.getByRole("button", { name: "send another code" }).click({ timeout: 40_000 });
		await expect(page.getByText("A new code is on its way.", { exact: false })).toBeVisible();

		const second = await newestCode(page, email, first);

		await page.getByLabel("Six-digit sign-in code").fill(first);
		await expect(page.getByText(/Wrong code/)).toBeVisible();
		await page.getByLabel("Six-digit sign-in code").fill(second);
		await expect(page.getByRole("heading", { name: "My tasks" })).toBeVisible();
		await expect(page).toHaveURL(new RegExp(`${at("/my-tasks")}(\\?|$)`));

		await page.getByRole("button", { name: "Your account" }).first().click();
		await page.getByRole("menuitem", { name: "Sign out", exact: true }).click();
		await expect(page).toHaveURL(/\/sign-in/);
		await page.goto(at("/issues?state=open"));
		await expect(page).toHaveURL(
			`/sign-in?return=${encodeURIComponent(at("/issues?state=open"))}`
		);
	});

	test("a refused password keeps the step, and Not you? goes back to the address", async ({ page }) => {
		await enterEmail(page, fixture().email);
		const field = page.getByLabel("Password", { exact: true });

		await field.fill("not-the-password-2026");
		await page.getByRole("button", { name: "Sign in" }).click();
		await expect(page.getByRole("alert").first()).toBeVisible();
		await expect(field).toBeVisible();

		await page.getByRole("link", { name: "Not you?" }).click();
		await expect(page.getByLabel("Email", { exact: true })).toBeFocused();
		await expect(field).toHaveCount(0);
	});

	test("a dropped connection is said and loses nothing", async ({ page }) => {
		await page.goto("/sign-in");
		await expect(page.getByRole("button", { name: "Pause animation" })).toBeVisible();
		const email = page.getByLabel("Email", { exact: true });
		const identify = (url: URL) => url.search.startsWith("?/identify");

		await page.route(identify, (route) => route.abort("internetdisconnected"));
		await email.fill(fixture().email);
		await page.getByRole("button", { name: "Continue" }).click();
		await expect(page.getByText("Couldn’t reach the server")).toBeVisible();
		await expect(email).toHaveValue(fixture().email);

		await page.unroute(identify);
		await page.getByRole("button", { name: "Continue" }).click();
		await expect(page.getByLabel("Password", { exact: true })).toBeVisible();
		await expect(page.getByText("Couldn’t reach the server")).toHaveCount(0);
	});
});

test.describe("with two accounts signed in", () => {
	test("invitations are sent and followed as the account the page is open as", async ({ browser }) => {
		const [owner, other] = [statePath, ordinaryStatePath].map(
			(path) => JSON.parse(readFileSync(path, "utf8")) as { cookies: { name: string }[] }
		);
		const held = new Set(other.cookies.map((cookie) => cookie.name));
		const context = await browser.newContext({
			storageState: {
				cookies: [...other.cookies, ...owner.cookies.filter(({ name }) => !held.has(name))],
				origins: [],
			} as Awaited<ReturnType<Awaited<ReturnType<typeof browser.newContext>>["storageState"]>>,
		});
		const page = await context.newPage();
		const answer = await page.request.get("/v1/accounts/signed-in");
		const accounts = (await answer.json()) as { account: { id: string }; defaultSlot: string }[];

		expect(accounts).toHaveLength(2);

		const slot = accounts.find(({ account }) => account.id === fixture().accountId)?.defaultSlot;
		const invited = `guest${Date.now()}@example.test`;
		const deliveries = page.waitForResponse((response) => response.url().includes("/_app/remote/"));

		await page.goto(`/invite-teammates?workspace=${fixture().slug}&s=${slot}`);
		await page.getByLabel("Email addresses").fill(`${invited}, not-an-address`);
		await page.getByRole("button", { name: "Send 1 invitation" }).click();
		await expect(page.getByRole("link", { name: "Continue" })).toBeVisible();
		expect((await deliveries).ok()).toBe(true);
		await expect(page.getByText("sent", { exact: true })).toBeVisible({ timeout: 20_000 });

		await page.getByRole("link", { name: "Continue" }).click();
		await expect(page.getByRole("heading", { name: "My tasks" })).toBeVisible();
		await context.close();
	});
});

test.describe("on a signed-in account", () => {
	test.use({ storageState: statePath });

	test("a taken workspace address is said while it is typed", async ({ page }) => {
		await page.goto("/create-workspace");
		const address = page.getByLabel("Address", { exact: true });

		await address.fill(fixture().slug);
		await expect(page.getByText(`${fixture().slug} is taken on this instance.`)).toBeVisible();
		await address.fill(`${fixture().slug}-free`);
		await expect(page.getByText(/is taken on this instance/)).toHaveCount(0);
	});

	test("a personal token is shown once and revoked behind a question", async ({ page }) => {
		const name = `Pipeline ${Date.now()}`;

		await page.goto("/settings/tokens");
		const field = page.getByLabel("Name", { exact: true });

		if (!(await field.isVisible())) await page.getByText("Mint a token", { exact: true }).click();
		await field.fill(name);
		await page.getByLabel("Northwind", { exact: true }).click();
		await page.getByLabel(/Read issues/).click();
		await page.getByRole("button", { name: "Mint token" }).click();
		await expect(page.getByText(`Copy ${name} now`)).toBeVisible();

		const secret = page.getByRole("region", { name: `Copy ${name} now` });

		await expect(secret).toBeFocused();
		await expect(secret).toBeInViewport();

		const row = page.getByRole("listitem").filter({ hasText: name });

		await expect(row).toBeVisible();
		await row.getByRole("button", { name: "Revoke" }).click();
		const dialog = page.getByRole("alertdialog").or(page.getByRole("dialog"));

		await expect(dialog).toContainText(`Revoke ${name}?`);
		await dialog.getByRole("button", { name: "Revoke token" }).click();
		await expect(page.getByText(`${name} was revoked.`)).toBeVisible();
		await expect(row.getByRole("button", { name: "Revoke" })).toHaveCount(0);
		await expect(page.getByText(`Copy ${name} now`)).toHaveCount(0);
	});
});
