export function pollWhileVisible(read: () => Promise<unknown>, every: number): () => void {
	let reading = false;

	const tick = async () => {
		if (reading || document.visibilityState !== "visible") return;

		reading = true;

		try {
			await read();
		} finally {
			reading = false;
		}
	};
	const timer = setInterval(tick, every);

	document.addEventListener("visibilitychange", tick);

	return () => {
		clearInterval(timer);
		document.removeEventListener("visibilitychange", tick);
	};
}
