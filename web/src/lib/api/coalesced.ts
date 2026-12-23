export function coalesced(run: () => Promise<void>, windowMs: number): () => void {
	let waiting = false;
	let again = false;

	async function turn() {
		do {
			again = false;
			await new Promise((passed) => setTimeout(passed, windowMs));
			await run().catch(() => {});
		} while (again);

		waiting = false;
	}

	return () => {
		if (waiting) {
			again = true;

			return;
		}

		waiting = true;
		void turn();
	};
}
