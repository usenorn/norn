export function admitted(sizes: readonly number[], budget: number, cap = Infinity): number[] {
	let left = budget;

	return sizes.map((size) => {
		const taken = Math.min(size, cap, left);

		left -= taken;

		return taken;
	});
}
