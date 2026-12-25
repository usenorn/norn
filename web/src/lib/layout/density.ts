export type Density = "comfortable" | "compact";

export const densityCookie = "norn.density";

const remembered = 60 * 60 * 24 * 365;

export function readDensity(held: string | undefined): Density {
	return held === "compact" ? "compact" : "comfortable";
}

export function withDensity(html: string, density: Density): string {
	return density === "compact" ? html.replace("<html", `<html data-density="${density}"`) : html;
}

export function toggleDensity(): Density {
	const root = document.documentElement;
	const next: Density = root.dataset.density === "compact" ? "comfortable" : "compact";

	if (next === "compact") root.dataset.density = next;
	else delete root.dataset.density;

	document.cookie = `${densityCookie}=${next};path=/;max-age=${remembered};samesite=lax`;

	return next;
}
