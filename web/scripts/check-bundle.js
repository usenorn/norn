import { readdirSync, readFileSync } from "node:fs";
import { dirname, join, normalize, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { gzipSync } from "node:zlib";
import { pageBudgets, unlistedPage } from "./bundle-budgets.js";

const build = fileURLToPath(new URL("../build", import.meta.url));
const immutable = join(build, "client/_app/immutable");

const staticImport = /(?:from|import)\s*["'](\.[^"']+\.js)["']/g;

const scripts = new Map(
	readdirSync(immutable, { recursive: true })
		.filter((file) => file.endsWith(".js"))
		.map((file) => {
			const source = readFileSync(join(immutable, file));
			const imports = [...source.toString().matchAll(staticImport)].map(([, path]) =>
				normalize(join(dirname(file), path))
			);

			return [normalize(file), { bytes: gzipSync(source).length, imports }];
		})
);

function reachable(entries) {
	const seen = new Set();
	const waiting = [...entries];

	while (waiting.length > 0) {
		const file = waiting.pop();
		if (seen.has(file)) continue;

		const script = scripts.get(file);
		if (!script) throw new Error(`${file} is imported and was not built`);

		seen.add(file);
		waiting.push(...script.imports);
	}

	return seen;
}

function nodeScript(index) {
	return [...scripts.keys()].find((file) => file.startsWith(`nodes/${index}.`));
}

const { manifest } = await import(join(build, "server/manifest.js"));
const shell = [manifest.client.start, manifest.client.app].map((path) =>
	relative("_app/immutable", path)
);

const pages = manifest.routes
	.filter((route) => route.page && nodeScript(route.page.leaf))
	.map((route) => {
		const nodes = [...route.page.layouts, route.page.leaf].map(nodeScript).filter(Boolean);
		const loaded = [...reachable([...shell, ...nodes])];

		return {
			id: route.id,
			kilobytes: loaded.reduce((sum, file) => sum + scripts.get(file).bytes, 0) / 1024,
			files: loaded.length,
		};
	})
	.sort((one, other) => other.kilobytes - one.kilobytes);

let broken = 0;

for (const page of pages) {
	const allowed = pageBudgets[page.id] ?? unlistedPage;
	const over = page.kilobytes > allowed.kilobytes || page.files > allowed.files;

	if (over) broken += 1;

	console.log(
		`${over ? "OVER" : "ok  "} ${page.kilobytes.toFixed(1).padStart(6)} of ${allowed.kilobytes} KB ` +
			`${String(page.files).padStart(3)} of ${allowed.files} files  ${page.id}`
	);
}

const gone = Object.keys(pageBudgets).filter((id) => !pages.some((page) => page.id === id));

if (gone.length > 0) {
	console.error(`budgets name pages that do not exist: ${gone.join(", ")}`);
}

if (broken > 0) {
	console.error(`${broken} pages load more script than their budget`);
}

process.exitCode = broken > 0 || gone.length > 0 ? 1 : 0;
