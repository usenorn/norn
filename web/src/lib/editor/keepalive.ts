const keepaliveLimit = 60_000;

export function outlivesPage(body: unknown): boolean {
	return new Blob([JSON.stringify(body)]).size < keepaliveLimit;
}
