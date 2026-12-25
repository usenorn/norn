import type { Attachment } from "svelte/attachments";

export const arrive: Attachment<HTMLElement> = (node) => {
	const arriving = requestAnimationFrame(() => {
		node.scrollIntoView({ block: "center" });
		node.focus({ preventScroll: true });
	});

	return () => cancelAnimationFrame(arriving);
};
