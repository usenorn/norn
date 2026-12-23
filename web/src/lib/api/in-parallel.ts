export async function inParallel<T, R>(
	items: T[],
	limit: number,
	run: (item: T) => Promise<R>
): Promise<R[]> {
	const results = new Array<R>(items.length);
	let next = 0;

	const work = async () => {
		while (next < items.length) {
			const index = next++;

			results[index] = await run(items[index]);
		}
	};

	await Promise.all(Array.from({ length: Math.min(limit, items.length) }, work));

	return results;
}
