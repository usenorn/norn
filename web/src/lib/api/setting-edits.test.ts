import { describe, expect, it, vi } from "vitest";

const around = vi.hoisted(() => ({
	page: { url: new URL("https://norn.test/northwind/settings/webhooks") },
	raised: [] as string[],
}));

vi.mock("$app/state", () => ({ page: around.page }));
vi.mock("#lib/toast/toasts.js", () => ({
	showFailure: (line: string) => around.raised.push(line),
}));

import { unknownLine, type ApiResult } from "./attempt.js";
import { SettingEdits } from "./setting-edits.svelte.js";

type Rules = { agents: boolean; people: boolean };

const loaded: Rules = { agents: false, people: false };

function held(): { answer: (result: ApiResult<Rules>) => void; asked: Promise<ApiResult<Rules>> } {
	let answer: (result: ApiResult<Rules>) => void = () => {};
	const asked = new Promise<ApiResult<Rules>>((resolve) => (answer = resolve));

	return { answer, asked };
}

function turnOn(key: keyof Rules, run: (value: Rules) => Promise<ApiResult<Rules>>) {
	return {
		control: key,
		loaded: () => loaded,
		change: (value: Rules) => ({ ...value, [key]: true }),
		run,
		refused: () => "Not allowed.",
	};
}

describe("editing a setting one control at a time", () => {
	it("shows every change at once and sends them in order", async () => {
		const refresh = vi.fn(async () => {});
		const edits = new SettingEdits<Rules>(refresh);
		const first = held();
		const sent: Rules[] = [];

		const agents = edits.perform(turnOn("agents", () => first.asked));
		const people = edits.perform(
			turnOn("people", async (value) => {
				sent.push(value);

				return { data: value };
			})
		);

		expect(edits.over(loaded)).toEqual({ agents: true, people: true });
		expect(sent).toEqual([]);

		first.answer({ data: { agents: true, people: false } });
		await Promise.all([agents, people]);

		expect(sent).toEqual([{ agents: true, people: true }]);
		expect(edits.over(loaded)).toEqual({ agents: true, people: true });
		expect(refresh).toHaveBeenCalledTimes(1);
	});

	it("takes back only the refused change and says so on its own control", async () => {
		const refresh = vi.fn(async () => {});
		const edits = new SettingEdits<Rules>(refresh);

		await edits.perform(turnOn("people", async (value) => ({ data: value })));
		refresh.mockClear();

		const line = await edits.perform(
			turnOn("agents", async () => ({
				error: { status: 403 },
				response: new Response(null, { status: 403 }),
			}))
		);

		expect(line).toBe("Not allowed.");
		expect(edits.failure("agents")).toBe("Not allowed.");
		expect(edits.failure("people")).toBeNull();
		expect(edits.over(loaded)).toEqual({ agents: false, people: true });
		expect(refresh).not.toHaveBeenCalled();
	});

	it("asks the server again when nobody knows whether a change went through", async () => {
		const refresh = vi.fn(async () => {});
		const edits = new SettingEdits<Rules>(refresh);

		const line = await edits.perform(
			turnOn("agents", async () => {
				throw new Error("offline");
			})
		);

		expect(line).toBe(unknownLine);
		expect(edits.saving("agents")).toBe(false);
		expect(refresh).toHaveBeenCalledTimes(1);
	});

	it("raises a refusal that lands after its screen was left", async () => {
		const edits = new SettingEdits<Rules>(async () => {});
		const answer = held();
		const asked = edits.perform(turnOn("agents", () => answer.asked));

		around.page.url = new URL("https://norn.test/northwind/issues");
		answer.answer({ error: { status: 403 }, response: new Response(null, { status: 403 }) });
		await asked;

		expect(around.raised).toEqual(["Not allowed."]);
	});
});
