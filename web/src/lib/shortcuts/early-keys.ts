export function drainEarlyKeys(handle: (event: KeyboardEvent) => void) {
	window.dispatchEvent(new CustomEvent("norn:shortcuts-ready", { detail: handle }));
}
