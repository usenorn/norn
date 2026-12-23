import { describe, expect, it } from "vitest";
import { agentTab } from "./agent-tabs";

const at = (query: string) => agentTab(new URLSearchParams(query));

describe("the tab an agent opens on", () => {
	it("is the one the address names", () => {
		expect(at("tab=activity")).toBe("activity");
	});

	it("is the overview when the address names none, or one that does not exist", () => {
		expect(at("")).toBe("overview");
		expect(at("tab=billing")).toBe("overview");
	});

	it("is where the answer belongs after a sign-in or a submitted form", () => {
		expect(at("connection=refused")).toBe("capabilities");
		expect(at("/connect=")).toBe("capabilities");
		expect(at("/telegram=")).toBe("telegram");
	});
});
