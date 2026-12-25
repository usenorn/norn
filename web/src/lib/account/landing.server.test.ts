import { describe, expect, it, vi } from "vitest";
import type { SignedInAccount } from "./accounts";
import { arrivalOf, landing } from "./landing.server";

function account(...slugs: string[]): SignedInAccount {
	return {
		account: { id: "rae" },
		defaultSlot: "rae-slot",
		workspaces: slugs.map((slug) => ({ workspace: { slug }, slot: `${slug}-slot` })),
	} as unknown as SignedInAccount;
}

const remembering = (slug?: string) => ({ get: () => slug });

function arriving(signedIn: SignedInAccount[], requested: string | null) {
	const accounts = vi.fn().mockResolvedValue(signedIn);

	return { accounts, target: arrivalOf(accounts, "rae-slot", remembering(), requested) };
}

describe("where a signed-in person lands", () => {
	it("is the screen itself, not the address that redirects to it", () => {
		expect(landing(account("northwind"), "rae-slot", remembering())).toBe(
			"/northwind/my-tasks?s=northwind-slot"
		);
	});

	it("is the workspace they were last in while they can still reach it", () => {
		expect(landing(account("northwind", "labs"), "rae-slot", remembering("labs"))).toContain("/labs/");
		expect(landing(account("northwind"), "rae-slot", remembering("labs"))).toContain("/northwind/");
	});

	it("is workspace creation for somebody who belongs to none", () => {
		expect(landing(account(), "rae-slot", remembering())).toBe("/create-workspace?s=rae-slot");
	});
});

describe("arriving after signing in", () => {
	it("goes where the person was heading without looking anything up", async () => {
		const { accounts, target } = arriving([account("northwind")], "/northwind/inbox?tab=all");

		expect(await target).toBe("/northwind/inbox?tab=all&s=rae-slot");
		expect(accounts).not.toHaveBeenCalled();
	});

	it("finds the landing screen when nothing was asked for", async () => {
		expect(await arriving([account("northwind")], null).target).toBe(
			"/northwind/my-tasks?s=northwind-slot"
		);
	});

	it("leaves it to the entry page when the workspaces cannot be read", async () => {
		expect(await arriving([], null).target).toBe("/?s=rae-slot");
	});
});
