import { describe, expect, it } from "vitest";
import { headsTo } from "./heading.js";

const to = (path: string) => new URL(path, "https://norn.test");

describe("headsTo", () => {
	it("marks only the link whose page is being opened", () => {
		expect(headsTo(to("/acme/inbox"), "/acme/inbox")).toBe(true);
		expect(headsTo(to("/acme/inbox"), "/acme/my-tasks")).toBe(false);
		expect(headsTo(to("/acme/teams/BIL/issues"), "/acme/teams/BIL")).toBe(false);
	});

	it("tells apart two links to one page by their query", () => {
		expect(headsTo(to("/acme/issues?view=late&layout=board"), "/acme/issues?view=late")).toBe(true);
		expect(headsTo(to("/acme/issues?view=mine"), "/acme/issues?view=late")).toBe(false);
	});

	it("marks nothing while no page is being opened", () => {
		expect(headsTo(null, "/acme/inbox")).toBe(false);
	});
});
