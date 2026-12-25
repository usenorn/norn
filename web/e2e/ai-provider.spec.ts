import { createServer, type Server } from "node:http";
import type { AddressInfo } from "node:net";
import { expect, test } from "@playwright/test";
import { at } from "./fixture";
import { hold, refuse } from "./queues";

let provider: Server;
let address = "";
let answering: "well" | "rejecting" = "well";

test.describe.configure({ mode: "serial" });

test.beforeAll(async () => {
	provider = createServer((request, response) => {
		request.resume();
		response.setHeader("content-type", "application/json");

		if (answering === "rejecting") {
			response.statusCode = 401;
			response.end(JSON.stringify({ error: { message: "Bad key", code: "invalid_api_key" } }));

			return;
		}

		response.end(
			JSON.stringify(
				request.url?.endsWith("/models")
					? { object: "list", data: [{ id: "gpt-6-luna", object: "model" }] }
					: {
							id: "resp_1",
							object: "response",
							status: "completed",
							model: "gpt-6-luna",
							output: [
								{
									type: "message",
									role: "assistant",
									content: [{ type: "output_text", text: "ok" }],
								},
							],
						}
			)
		);
	});
	await new Promise<void>((ready) => provider.listen(0, "127.0.0.1", ready));
	address = `http://127.0.0.1:${(provider.address() as AddressInfo).port}/v1`;
});

test.afterAll(() => {
	provider.close();
});

test("a key is saved, tested and removed without losing what is being typed", async ({ page }) => {
	await page.goto(at("/settings/ai-provider"));
	await expect(page.getByRole("heading", { name: "Connect a provider" })).toBeVisible();

	const endpoint = page.getByLabel("Endpoint", { exact: true });
	const key = page.getByLabel("API key", { exact: true });
	const allow = page.getByLabel("Allow an address on a private network");

	await endpoint.fill(address);
	await key.fill("sk-first");
	if (await allow.isVisible()) await allow.check();
	await page.getByRole("button", { name: "Save key" }).click();
	await expect(page.getByText("Saved", { exact: true })).toBeVisible();
	await expect(key).toHaveValue("");

	const model = page.getByLabel("Default model", { exact: true });

	await model.click();
	await page.getByRole("option", { name: "gpt-6-luna" }).click();
	await page.getByRole("button", { name: "Save changes" }).click();
	await expect(page.getByText("Test the connection to confirm")).toBeVisible();

	const testing = page.getByRole("button", { name: /Test connection|Sending a test/ });

	await key.fill("sk-half-typed");
	answering = "rejecting";
	await testing.click();
	await expect(page.getByText("OpenAI rejected this key", { exact: true })).toBeVisible();
	await expect(page.getByText(/OpenAI rejected this key\./)).toBeVisible();
	await expect(key).toHaveValue("sk-half-typed");

	answering = "well";

	const release = await hold(page, /__data\.json/, { reads: true });

	await testing.click();
	await expect(page.getByText("The connection works")).toBeVisible();
	await expect(page.getByText(/Working\.\s+Last tested/)).toBeVisible();
	await expect(key).toHaveValue("sk-half-typed");
	release();

	const removal = /\/ai-provider$/;
	const dialog = page.getByRole("alertdialog");

	await refuse(page, removal);
	await page.getByRole("button", { name: "Remove key" }).click();
	await dialog.getByRole("button", { name: "Remove key" }).click();
	await expect(dialog.getByText("That did not go through")).toBeVisible();
	await page.unroute(removal);
	await dialog.getByRole("button", { name: "Remove key" }).click();
	await expect(page.getByText("Key removed")).toBeVisible();
	await expect(page.getByRole("heading", { name: "Connect a provider" })).toBeVisible();
	await expect(endpoint).toHaveValue("");
});
