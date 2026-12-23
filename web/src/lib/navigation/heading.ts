type Destination = { pathname: string; searchParams: URLSearchParams };

export function headsTo(destination: Destination | null | undefined, href: string): boolean {
	if (!destination) return false;

	const [path, query] = href.split("#")[0].split("?");
	if (destination.pathname !== path) return false;

	for (const [key, value] of new URLSearchParams(query)) {
		if (destination.searchParams.get(key) !== value) return false;
	}

	return true;
}
