import type { PickerOption } from "./property-picker.svelte";

export type Choices<Entry> =
	| { kind: "loading" }
	| { kind: "unavailable" }
	| { kind: "ready"; entries: Entry[] };

type Asked<Entry> = { current: Entry[] | undefined; error?: unknown };

export function choicesOf<Entry>(asked: Asked<Entry> | null): Choices<Entry> {
	if (asked?.current) return { kind: "ready", entries: asked.current };
	if (asked?.error) return { kind: "unavailable" };

	return { kind: "loading" };
}

export function entriesOf<Entry>(choices: Choices<Entry>): Entry[] {
	return choices.kind === "ready" ? choices.entries : [];
}

export function choiceOptions<Entry>(
	choices: Choices<Entry>,
	held: PickerOption | null,
	option: (entry: Entry) => PickerOption
): PickerOption[] {
	if (choices.kind === "ready") return choices.entries.map(option);

	const waiting: PickerOption = {
		value: choices.kind,
		label: choices.kind === "loading" ? "Loading…" : "The list could not be loaded",
		disabled: true,
	};

	return held ? [held, waiting] : [waiting];
}
