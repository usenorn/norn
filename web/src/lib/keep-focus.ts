import { tick } from "svelte";
import type { Attachment } from "svelte/attachments";

const reachable =
	'a[href], button:not([disabled]), input:not([disabled]), textarea:not([disabled]), select:not([disabled]), [tabindex="0"]';

type Row = { element: HTMLElement; control: HTMLElement; position: number };

function rowsWithin(region: HTMLElement): HTMLElement[] {
	return [...region.querySelectorAll<HTMLElement>("li")].filter(
		(row) => outermostRow(region, row) === row
	);
}

function outermostRow(region: HTMLElement, inside: HTMLElement): HTMLElement | null {
	let found: HTMLElement | null = null;

	for (
		let row = inside.closest("li");
		row && region.contains(row);
		row = row.parentElement?.closest("li") ?? null
	) {
		found = row;
	}

	return found;
}

function firstReachable(within: HTMLElement): HTMLElement | undefined {
	return within.querySelector<HTMLElement>(reachable) ?? undefined;
}

function outsideRows(region: HTMLElement): HTMLElement | undefined {
	return [...region.querySelectorAll<HTMLElement>(reachable)].find((each) => !each.closest("li"));
}

function focusLost(): boolean {
	return document.activeElement === null || document.activeElement === document.body;
}

function inDialog(): boolean {
	return Boolean(document.activeElement?.closest('[role="dialog"], [role="alertdialog"]'));
}

export const keepsFocus: Attachment<HTMLElement> = (region) => {
	let held: Row | null = null;

	const remember = (event: FocusEvent) => {
		const control = event.target as HTMLElement;
		const element = outermostRow(region, control);

		held = element
			? { element, control, position: rowsWithin(region).indexOf(element) }
			: null;
	};

	const settle = () => {
		if (!held || held.control.isConnected) return;

		if (!focusLost()) {
			if (!inDialog()) held = null;

			return;
		}

		const rows = rowsWithin(region);
		const kept = held.element.isConnected ? held.element : undefined;
		const near = kept ?? rows[Math.min(held.position, rows.length - 1)];
		const next = (near && firstReachable(near)) ?? (kept ? undefined : outsideRows(region));

		held = null;

		if (kept && !next) {
			kept.tabIndex = -1;
			kept.focus();

			return;
		}

		if (next) {
			next.focus();

			return;
		}

		region.tabIndex = -1;
		region.focus();
	};

	const watching = new MutationObserver(settle);

	region.addEventListener("focusin", remember);
	watching.observe(document.body, { childList: true, subtree: true });

	return () => {
		watching.disconnect();
		region.removeEventListener("focusin", remember);
	};
};

export async function focusNext(...candidates: (() => HTMLElement | null | undefined)[]) {
	await tick();

	if (!focusLost()) return;

	for (const candidate of candidates) {
		const element = candidate();

		if (!element?.isConnected || element.matches(":disabled")) continue;
		if (!element.matches(reachable)) element.tabIndex = -1;

		element.focus();

		return;
	}
}
