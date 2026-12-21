import type { Attachment } from "svelte/attachments";

export const scrollFocus: Attachment<HTMLElement> = (node) => {
	function update() {
		if (node.scrollHeight > node.clientHeight || node.scrollWidth > node.clientWidth) {
			node.tabIndex = 0;
		} else {
			node.removeAttribute("tabindex");
		}
	}

	update();
	const observer = new ResizeObserver(update);
	observer.observe(node);
	for (const child of node.children) observer.observe(child);

	return () => observer.disconnect();
};
