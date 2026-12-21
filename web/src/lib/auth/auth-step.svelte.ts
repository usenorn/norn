import { createContext, tick, untrack } from "svelte";

const [getTransition, provideTransition] = createContext<() => (back: boolean) => void>();

export { provideTransition };

export function authStep(read: () => string) {
	const prepare = getTransition();
	let first: string | undefined;
	let previous: string | undefined;

	$effect.pre(() => {
		const next = read();
		first ??= next;
		if (previous !== undefined && next !== previous) {
			const enter = untrack(prepare);
			void tick().then(() => enter(next === first));
		}
		previous = next;
	});
}
