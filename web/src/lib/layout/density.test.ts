import { beforeEach, describe, expect, it } from "vitest";
import { densityCookie, readDensity, toggleDensity, withDensity } from "./density";

const page = '<!doctype html>\n<html lang="en">\n<head></head>';

function remembered(): string | undefined {
	return document.cookie
		.split("; ")
		.find((entry) => entry.startsWith(`${densityCookie}=`))
		?.split("=")[1];
}

describe("density", () => {
	beforeEach(() => {
		delete document.documentElement.dataset.density;
	});

	it("is in the document the server sends when compact was chosen", () => {
		expect(withDensity(page, "compact")).toContain('<html data-density="compact" lang="en">');
		expect(withDensity(page, "comfortable")).toBe(page);
	});

	it("reads anything it does not know as comfortable", () => {
		expect(readDensity(undefined)).toBe("comfortable");
		expect(readDensity("tiny")).toBe("comfortable");
		expect(readDensity("compact")).toBe("compact");
	});

	it("remembers each toggle where the server can read it", () => {
		expect(toggleDensity()).toBe("compact");
		expect(document.documentElement.dataset.density).toBe("compact");
		expect(readDensity(remembered())).toBe("compact");

		expect(toggleDensity()).toBe("comfortable");
		expect(document.documentElement.dataset.density).toBeUndefined();
		expect(readDensity(remembered())).toBe("comfortable");
	});
});
