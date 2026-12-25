(() => {
	const moving = new Set(["j", "k", "arrowup", "arrowdown"]);
	const onIssues = new Set(["x", " "]);
	const anywhere = new Set(["c"]);
	const limit = 8;
	const freshness = 2000;
	const expiry = 3000;
	const queued = new Array();
	let opening = false;
	const controller = new AbortController();
	const timer = setTimeout(() => controller.abort(), expiry);
	const { signal } = controller;

	window.addEventListener("keydown", (event) => {
		const pressed = event.key.toLowerCase();

		if (opening || queued.length >= limit) return;
		if (event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) return;
		if (event.repeat || event.isComposing) return;

		const target = event.target;

		if (target instanceof HTMLElement) {
			if (target.isContentEditable || target.closest('input,textarea,select,[role="textbox"]')) return;
		}

		const offered = document.querySelector("[data-early-keys]")?.getAttribute("data-early-keys");
		const taken =
			anywhere.has(pressed) ||
			(moving.has(pressed) && document.querySelector("[data-issue], [data-cursor]")) ||
			(onIssues.has(pressed) && document.querySelector("[data-issue]")) ||
			offered?.split(" ").includes(pressed);

		if (!taken) return;
		if (document.querySelector("dialog[open]")) return;

		for (const dialog of document.querySelectorAll('[role="dialog"]')) {
			if (dialog.hasAttribute("hidden") || dialog.getAttribute("aria-hidden") === "true") continue;
			if (dialog.checkVisibility?.() ?? true) return;
		}

		event.preventDefault();
		event.stopImmediatePropagation();
		queued.push({ key: event.key, at: performance.now() });
		opening = !moving.has(pressed) && !onIssues.has(pressed);
	}, { capture: true, signal });

	window.addEventListener("norn:shortcuts-ready", (event) => {
		if (!(event instanceof CustomEvent) || typeof event.detail !== "function") return;

		clearTimeout(timer);
		controller.abort();

		const now = performance.now();

		for (const early of queued) {
			if (now - early.at > freshness) continue;

			event.detail(new KeyboardEvent("keydown", { key: early.key }));
		}
	}, { signal });
})();
