import { expect, test } from "@playwright/test";
import { at, fixture, statePath } from "./fixture";

const verification = (url: URL) =>
	url.pathname === "/sign-in/code" && url.search.startsWith("?/verify");

test.use({ storageState: { cookies: [], origins: [] } });

for (const width of [360, 1440]) {
	test(`sign-in keeps the field and submit button in place at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 844 });
		await page.goto("/sign-in");
		await expect(page.getByRole("button", { name: "Pause animation" })).toBeVisible();
		const email = page.getByLabel("Email", { exact: true });
		const submit = page.getByRole("button", { name: "Continue" });
		await expect(email).toBeFocused();
		await expect(page.locator('[data-slot="auth-thread"]')).toBeVisible();
		await page.evaluate(() => document.fonts.ready);
		const field = await email.boundingBox();
		const button = await submit.boundingBox();

		await email.fill(fixture().email);
		await email.press("Enter");
		const password = page.getByLabel("Password", { exact: true });
		await expect(password).toBeFocused();
		expect(await password.boundingBox()).toEqual(field);
		expect(await page.getByRole("button", { name: "Sign in" }).boundingBox()).toEqual(button);

		await page.getByRole("link", { name: "Not you?" }).click();
		await expect(email).toBeFocused();
		expect(await email.boundingBox()).toEqual(field);
	});

	test(`registration keeps the paused scene and stable controls at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 844 });
		await page.goto("/sign-in?add=1&return=%2Finbox");
		await page.getByRole("button", { name: "Pause animation" }).click();
		await page.getByRole("link", { name: "Create an account" }).click();
		await expect(page.getByRole("heading", { name: "Create your account" })).toBeVisible();
		await expect(page.getByRole("button", { name: "Play animation" })).toBeVisible();
		const thread = page.locator('[data-slot="auth-thread"]');
		await expect(thread).toBeVisible();
		await expect(page.getByLabel("Your name", { exact: true })).toBeFocused();
		await expect(thread).toHaveCount(0);
		await page.evaluate(() => document.fonts.ready);
		expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
		const submit = page.getByRole("button", { name: "Create account" });
		const top = await submit.evaluate((button) => button.getBoundingClientRect().top + scrollY);
		await page.getByLabel("Password", { exact: true }).fill("short");
		await page.getByLabel("Repeat password", { exact: true }).fill("different");
		await expect(page.getByText("Passwords do not match.")).toBeVisible();
		await expect(submit).toBeDisabled();
		expect(await submit.evaluate((button) => button.getBoundingClientRect().top + scrollY)).toBe(top);
		await expect(thread).toHaveCount(0);

		await page.emulateMedia({ reducedMotion: "reduce" });
		await page.getByRole("link", { name: "Sign in", exact: true }).click();
		await expect(page).toHaveURL("/sign-in?add=1&return=%2Finbox");
		await expect(page.getByLabel("Email", { exact: true })).toBeFocused();
		await expect(thread).toHaveCount(0);
	});
}

test("recovery stays in the sign-in scene and works on direct load", async ({ page }) => {
	await page.goto("/sign-in");
	await expect(page.getByRole("button", { name: "Pause animation" })).toBeVisible();
	const email = page.getByLabel("Email", { exact: true });
	await email.fill(fixture().email);
	await email.press("Enter");
	await page.getByRole("link", { name: "Forgot password?" }).click();
	await expect(page.getByRole("heading", { name: "Reset your password" })).toBeVisible();
	await expect(page.locator('[data-slot="auth-thread"]')).toBeVisible();
	await expect(email).toBeFocused();
	const response = await page.reload();
	expect(response?.status()).toBe(200);
	await expect(email).toBeFocused();
	await expect(page.locator('[data-slot="auth-thread"]')).toBeVisible();
	await expect(page.getByRole("button", { name: "Send reset link" })).toBeVisible();
	await page.getByRole("link", { name: "Back to sign in" }).click();
	await expect(page).toHaveURL("/sign-in");
	await expect(email).toBeFocused();
});

test("direct registration focuses the name field with reduced motion", async ({ page }) => {
	await page.emulateMedia({ reducedMotion: "reduce" });
	await page.goto("/sign-up");
	await expect(page.getByLabel("Your name", { exact: true })).toBeFocused();
	await expect(page.locator('[data-slot="auth-thread"]')).toHaveCount(0);
});

test("the sign-in scene can pause and respects a change to reduced motion", async ({ page }) => {
	await page.goto("/sign-in");
	const thread = page.locator("svg:visible [data-thread] path").first();
	const position = () => thread.evaluate((path: SVGPathElement) =>
		path.getPointAtLength(path.getTotalLength() / 3).x
	);
	await page.getByRole("button", { name: "Pause animation" }).click();
	const still = await position();
	await page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))));
	expect(await position()).toBe(still);

	await page.getByRole("button", { name: "Play animation" }).click();
	await expect.poll(position).not.toBe(still);
	await page.emulateMedia({ reducedMotion: "reduce" });
	await expect(page.getByRole("button", { name: "Pause animation" })).toHaveCount(0);
	await expect(thread).toBeVisible();
	await expect(thread.locator("animate")).toHaveCount(0);
});

for (const width of [360, 1440]) {
	test(`sign-in keys keep their position through validation and help at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 844 });
		await page.goto("/sign-in/code?challenge=layout&add=1&return=%2Finbox");
		const code = page.getByLabel("Six-digit sign-in code");
		const keys = page.locator('[data-slot="input-otp-slot"]');
		const submit = page.getByRole("button", { name: "Sign in", exact: true });
		await expect(keys).toHaveCount(6);
		await expect(code).toBeFocused();
		const thread = page.locator('[data-slot="auth-thread"]');
		await expect(thread).toBeVisible();
		await expect(thread).toHaveCount(0);
		await page.evaluate(() => document.fonts.ready);
		const bounds = await keys.first().boundingBox();
		const button = await submit.boundingBox();
		const logo = await page.getByRole("link", { name: "Norn", exact: true }).boundingBox();
		const centre = (box: typeof button) => (box?.x ?? 0) + (box?.width ?? 0) / 2;

		expect(Math.abs(centre(button) - centre(logo))).toBeLessThan(2);
		await code.fill("123");
		await code.press("Enter");
		await expect(page.getByText("The code is six digits.")).toBeVisible();
		await expect(page.locator('[data-slot="stitch"]')).toHaveCount(0);
		expect(await keys.first().boundingBox()).toEqual(bounds);
		expect(await submit.boundingBox()).toEqual(button);
		await page.getByRole("button", { name: "No email?" }).click();
		await expect(page.getByText(/Check spam/)).toBeVisible();
		expect(await submit.boundingBox()).toEqual(button);

		await expect(page.getByRole("link", { name: "Back to sign in" })).toHaveAttribute(
			"href", "/sign-in?add=1&return=%2Finbox"
		);
	});
}

for (const method of ["typing", "paste", "autofill"]) {
	test(`a complete code submits once after ${method}`, async ({ page }) => {
		await page.goto("/sign-in/code?challenge=layout");
		const code = page.getByLabel("Six-digit sign-in code");
		await expect(code).toBeFocused();
		const release = Promise.withResolvers<void>();
		const submissions: string[] = [];
		await page.route(verification, async (route) => {
			const body = new URLSearchParams(route.request().postData() ?? "");
			submissions.push(body.get("code") ?? "");
			await release.promise;
			await route.abort("aborted");
		});
		try {
			if (method === "typing") {
				await code.pressSequentially("48261");
				await expect(code).toBeEnabled();
				expect(submissions).toEqual([]);
				await code.press("9");
			} else if (method === "paste") {
				await code.fill("123");
				await code.evaluate((field) => {
					const clipboardData = new DataTransfer();
					clipboardData.setData("text/plain", "482-619");
					field.dispatchEvent(new ClipboardEvent("paste", { bubbles: true, cancelable: true, clipboardData }));
				});
			} else {
				await code.fill("482619");
			}
			await expect(code).toHaveValue("482619");
			await expect(code).toBeDisabled();
			await page.keyboard.press("Enter");
			await expect.poll(() => submissions).toEqual(["482619"]);
		} finally {
			release.resolve();
		}
	});
}

test.describe("opening a workspace", () => {
	test.use({ storageState: statePath });

	test.beforeEach(async ({ page }) => {
		await page.goto("/sign-in/code?challenge=layout&add=1");
		await expect(page.getByLabel("Six-digit sign-in code")).toBeFocused();
		await page.route(verification, (route) => route.fulfill({
			json: { type: "redirect", status: 303, location: at("/my-tasks") },
		}));
	});

	test("a paused confirmation cannot hold the workspace redirect", async ({ page }) => {
		await page.addStyleTag({ content: "main * { animation-play-state: paused !important }" });
		await page.getByLabel("Six-digit sign-in code").fill("482619");
		const arrival = page.locator('[data-slot="workspace-loader"]');
		await expect(arrival.getByText("You’re signed in")).toBeVisible();
		await expect(page.getByRole("heading", { name: "My tasks" })).toBeVisible();
		await expect(arrival).toHaveCount(0);
		await expect(page.getByRole("button", { name: "New issue" })).toBeEnabled();
	});

	test("a delayed workspace fills the viewport until the destination renders", async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 844 });
		const release = Promise.withResolvers<void>();
		await page.route("**/my-tasks/__data.json*", async (route) => {
			await release.promise;
			await route.continue();
		});
		const arrival = page.locator('[data-slot="workspace-loader"]');
		try {
			await page.getByLabel("Six-digit sign-in code").fill("482619");
			await expect(arrival.getByText("Opening workspace")).toBeVisible();
			await expect(arrival.locator('[data-slot="spinner"]')).toBeVisible();
			expect(await arrival.boundingBox()).toEqual({ x: 0, y: 0, width: 390, height: 844 });
			await page.emulateMedia({ reducedMotion: "reduce" });
		} finally {
			release.resolve();
		}
		await expect(page).toHaveURL(at("/my-tasks"));
		await expect(page.getByRole("heading", { name: "My tasks" })).toBeVisible();
		await expect(arrival).toHaveCount(0);
	});
});

test("checking an address keeps the button still and honours reduced motion", async ({ page }) => {
	const request = Promise.withResolvers<void>();
	await page.route("**/sign-in?/identify", async (route) => {
		await request.promise;
		await route.continue();
	});
	await page.goto("/sign-in");
	await expect(page.getByRole("button", { name: "Pause animation" })).toBeVisible();
	const email = page.getByLabel("Email", { exact: true });
	await email.fill(fixture().email);
	await page.evaluate(() => document.fonts.ready);
	const button = page.locator('button[type="submit"]');
	const bounds = await button.boundingBox();
	await email.press("Enter");
	try {
		const tide = button.locator('[data-slot="spinner"] path').last();
		await expect(tide).toBeVisible();
		await expect(button).toBeDisabled();
		await expect(button).toHaveAttribute("aria-busy", "true");
		expect(await button.boundingBox()).toEqual(bounds);
		const phase = () => tide.getAttribute("stroke-dashoffset");
		const initial = await phase();
		await expect.poll(phase).not.toBe(initial);
		await page.emulateMedia({ reducedMotion: "reduce" });
		await expect(page.getByRole("button", { name: "Pause animation" })).toHaveCount(0);
		const still = await phase();
		await page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))));
		expect(await phase()).toEqual(still);
	} finally {
		request.resolve();
	}
	await expect(page.getByLabel("Password", { exact: true })).toBeVisible();
	await expect(button).toBeEnabled();
	await expect(button.locator('[data-slot="spinner"]')).toHaveCount(0);
});
