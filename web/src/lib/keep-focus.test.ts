import { afterEach, describe, expect, it } from "vitest";
import { keepsFocus } from "./keep-focus.js";

let detach: (() => void) | void;

function region(rows: string[], extra = ""): HTMLElement {
	document.body.innerHTML = `<section><ul>${rows
		.map((row) => `<li id="${row}"><button id="remove-${row}">Remove</button></li>`)
		.join("")}</ul>${extra}</section>`;

	const element = document.querySelector("section") as HTMLElement;

	detach = keepsFocus(element);

	return element;
}

function remove(row: string) {
	document.getElementById(`remove-${row}`)?.focus();
	document.getElementById(row)?.remove();
}

const settled = () => new Promise((resolve) => setTimeout(resolve));

afterEach(() => detach?.());

describe("focus after a row removes itself", () => {
	it("moves to the row that took its place", async () => {
		region(["a", "b", "c"]);
		remove("b");
		await settled();

		expect(document.activeElement?.id).toBe("remove-c");
	});

	it("moves to the row before when the last one goes", async () => {
		region(["a", "b"]);
		remove("b");
		await settled();

		expect(document.activeElement?.id).toBe("remove-a");
	});

	it("moves to the control beside the list when no row is left", async () => {
		region(["a"], '<button id="add">Add</button>');
		remove("a");
		await settled();

		expect(document.activeElement?.id).toBe("add");
	});

	it("stays on the row when only the control that was pressed goes", async () => {
		region(["a", "b"]);
		document.getElementById("remove-b")?.focus();
		document.getElementById("remove-b")?.remove();
		await settled();

		expect(document.activeElement?.id).toBe("b");
	});

	it("counts a card once, whatever lists it holds", async () => {
		region(["a", "b", "c"]);
		document.getElementById("a")?.insertAdjacentHTML("beforeend", "<ol><li></li><li></li></ol>");
		remove("b");
		await settled();

		expect(document.activeElement?.id).toBe("remove-c");
	});

	it("rests on the region when nothing in it can be reached", async () => {
		const element = region(["a"]);

		remove("a");
		await settled();

		expect(document.activeElement).toBe(element);
	});

	it("waits for a dialog to close before moving", async () => {
		region(["a", "b"]);
		document.body.insertAdjacentHTML(
			"beforeend",
			'<div role="alertdialog"><button id="confirm">Yes</button></div>'
		);
		document.getElementById("remove-a")?.focus();
		document.getElementById("confirm")?.focus();
		document.getElementById("a")?.remove();
		await settled();
		expect(document.activeElement?.id).toBe("confirm");

		document.querySelector('[role="alertdialog"]')?.remove();
		await settled();
		expect(document.activeElement?.id).toBe("remove-b");
	});

	it("leaves focus alone once somebody has moved it", async () => {
		region(["a", "b"]);
		document.body.insertAdjacentHTML("beforeend", '<input id="elsewhere" />');
		document.getElementById("remove-a")?.focus();
		document.getElementById("elsewhere")?.focus();
		document.getElementById("a")?.remove();
		await settled();

		expect(document.activeElement?.id).toBe("elsewhere");
	});
});
