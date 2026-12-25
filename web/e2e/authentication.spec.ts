import { createServer, type Server } from "node:http";
import type { AddressInfo } from "node:net";
import { expect, test } from "@playwright/test";
import { at } from "./fixture";
import { hold, refuse } from "./queues";

let provider: Server;
let issuer = "";
let answering = true;

test.describe.configure({ mode: "serial" });

test.beforeAll(async () => {
	provider = createServer((request, response) => {
		response.setHeader("content-type", "application/json");

		if (!answering) {
			response.statusCode = 503;
			response.end("{}");

			return;
		}

		response.end(
			JSON.stringify(
				request.url?.endsWith("/jwks")
					? { keys: [] }
					: {
							issuer,
							authorization_endpoint: `${issuer}/authorize`,
							token_endpoint: `${issuer}/token`,
							jwks_uri: `${issuer}/jwks`,
							response_types_supported: ["code"],
							subject_types_supported: ["public"],
							id_token_signing_alg_values_supported: ["RS256"],
						}
			)
		);
	});
	await new Promise<void>((ready) => provider.listen(0, "127.0.0.1", ready));
	issuer = `http://127.0.0.1:${(provider.address() as AddressInfo).port}`;
});

test.afterAll(() => {
	provider.close();
});

test("discovery answers beside the issuer, and the saved provider can be tested", async ({ page }) => {
	await page.goto(at("/settings/authentication"));

	const address = page.getByLabel("Issuer URL");
	const discover = page.getByRole("button", { name: "Discover" });

	await address.fill(issuer);
	answering = false;
	await discover.click();
	await expect(page.getByText(/Norn could not read/).first()).toBeVisible();
	await expect(address).toHaveValue(issuer);
	answering = true;
	await discover.click();
	await expect(page.getByText(`Found the endpoints of ${issuer}.`)).toBeVisible();
	await expect(page.getByText(`${issuer}/authorize`)).toBeVisible();

	await page.getByLabel("Client ID").fill("norn");
	await page.getByLabel("Client secret").fill("a-secret");
	await page.getByRole("button", { name: "Save provider" }).click();
	await expect(page.getByText("Provider saved")).toBeVisible();
	await expect(page.getByText("Not tested yet.")).toBeVisible();

	await page.reload();
	await page.getByText("Provider configuration", { exact: true }).click();
	await expect(address).toHaveValue(issuer);

	const testing = page.getByRole("button", { name: "Test connection" });

	await page.getByLabel("Client ID").fill("norn-2");
	await expect(testing).toBeDisabled();
	await expect(page.getByText("Save your changes before testing.")).toBeVisible();
	await page.getByRole("button", { name: "Save changes" }).click();
	await expect(page.getByText("Provider saved")).toBeVisible();
	await expect(testing).toBeEnabled();
});

test("requiring sign-on too early explains itself without locking the page", async ({ page }) => {
	await page.goto(at("/settings/authentication"));

	const require = page.getByRole("button", { name: "Require single sign-on" });
	const release = await hold(page, /\/auth-policy$/);

	await require.click();

	const dialog = page.getByRole("alertdialog", { name: "Require single sign-on?" });
	const confirm = dialog.getByRole("button", { name: "Require single sign-on" });

	await confirm.click();
	await expect(confirm).toHaveAttribute("aria-busy", "true");
	release();
	await expect(dialog).toHaveCount(0);
	await expect(page.getByText(/Test the connection first/)).toBeVisible();
	await expect(require).toBeEnabled();
});

test("a pasted SAML draft survives a look at the other protocol", async ({ page }) => {
	await page.goto(at("/settings/authentication"));
	await page.getByText("Provider configuration", { exact: true }).click();
	await page.getByRole("button", { name: "SAML 2.0" }).click();

	const draft = page.getByLabel(/^(Metadata address|Provider metadata)$/).first();

	await draft.fill("https://login.example.com/metadata");
	await page.getByRole("button", { name: "OpenID Connect" }).click();
	await expect(draft).toBeHidden();
	await page.getByRole("button", { name: "SAML 2.0" }).click();
	await expect(draft).toHaveValue("https://login.example.com/metadata");
});

test("a domain joins the list at once and is removed after asking", async ({ page }) => {
	const name = `d${Date.now().toString(36)}.example.com`;

	await page.goto(at("/settings/authentication"));

	const box = page.getByLabel("Domain", { exact: true });
	const add = page.getByRole("button", { name: "Add domain" });

	await box.fill("gmail.com");
	await add.click();
	await expect(page.getByText("Personal mail domains like gmail.com can't be claimed.")).toBeVisible();
	await expect(box).toHaveValue("gmail.com");

	const release = await hold(page, /__data\.json/, { reads: true });

	await box.fill(name);
	await add.click();

	const row = page.getByRole("listitem").filter({ hasText: name });

	await expect(row).toBeVisible();
	await expect(box).toHaveValue("");
	release();

	await row.getByRole("button", { name: "Verify" }).click();
	await expect(row.getByText(/Record not found, checked|DNS couldn't be read/)).toBeVisible({
		timeout: 20_000,
	});

	const removal = /\/sso\/domains\/[^/]+$/;
	const dialog = page.getByRole("alertdialog");

	await refuse(page, removal, 403);
	await row.getByRole("button", { name: "Remove" }).click();
	await dialog.getByRole("button", { name: "Remove domain" }).click();
	await expect(dialog).toContainText("Only an administrator can remove a domain.");
	await page.unroute(removal);
	await dialog.getByRole("button", { name: "Remove domain" }).click();
	await expect(row).toHaveCount(0);
});

test("the result of a test is told once, and removing the provider empties the form", async ({
	page,
}) => {
	await page.goto(at("/settings/authentication?tested=1"));
	await expect(page.getByText("The connection works")).toBeVisible();
	await expect(page).not.toHaveURL(/tested/);
	await page.getByRole("button", { name: "Remove provider" }).click();
	await page
		.getByRole("alertdialog")
		.getByRole("button", { name: "Remove provider" })
		.click();
	await expect(page.getByText("Provider removed")).toBeVisible();
	await expect(page.getByLabel("Issuer URL")).toHaveValue("");
	await page.reload();
	await expect(page.getByRole("button", { name: "Save provider" })).toBeVisible();
});
