import type { Attachment } from "svelte/attachments";

const reachable =
	'a[href], button:not([disabled]), input:not([disabled]), textarea:not([disabled]), select:not([disabled]), [tabindex="0"]';

type Row = { element: HTMLElement; position: number };

function rowsWithin(region: HTMLElement): HTMLElement[] {
	return [...region.querySelectorAll<HTMLElement>("li")];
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
		const element = (event.target as HTMLElement).closest("li");

		held =
			element && region.contains(element)
				? { element, position: rowsWithin(region).indexOf(element) }
				: null;
	};

	const settle = () => {
		if (!held || held.element.isConnected) return;

		if (!focusLost()) {
			if (!inDialog()) held = null;

			return;
		}

		const rows = rowsWithin(region);
		const near = rows[Math.min(held.position, rows.length - 1)];
		const next = (near && firstReachable(near)) ?? outsideRows(region);

		held = null;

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
