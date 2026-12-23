import { describe, expect, it } from "vitest";
import { offeredMatching, refusalLine, repositoryCount } from "./source-control";

const offered = ["acme/api", "acme/Web", "other/api"].map((fullName, index) => ({
	externalId: String(index),
	fullName,
	private: false,
	defaultBranch: "main",
}));

const names = (connected: string[], text: string) =>
	offeredMatching(offered, connected, text).map((one) => one.fullName);

describe("what a credential offers", () => {
	it("leaves out what is already connected", () => {
		expect(names(["acme/api"], "")).toEqual(["acme/Web", "other/api"]);
	});

	it("finds a name whatever its case and the spaces around the search", () => {
		expect(names([], " WEB ")).toEqual(["acme/Web"]);
		expect(names([], "nothing")).toEqual([]);
	});

	it("counts repositories in words", () => {
		expect([repositoryCount(1), repositoryCount(12)]).toEqual(["1 repository", "12 repositories"]);
	});
});

describe("why source control refused", () => {
	it("says what the server said, and has an answer when it said nothing", () => {
		expect(refusalLine({ status: 422, detail: "The token was refused." })).toBe("The token was refused.");
		expect(refusalLine({ status: 429 })).toContain("rate limiting");
		expect(refusalLine(undefined)).toBe("Source control could not be reached.");
	});
});
