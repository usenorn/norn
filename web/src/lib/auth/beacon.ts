const period = 12;
const samplesPerSecond = 15;

function swell(t: number, width: number) {
	return Math.exp(-((t / width) ** 2));
}

function ripple(t: number) {
	return swell(t, 0.35) - 0.55 * swell(t - 0.67, 0.48) + 0.13 * swell(t - 1.5, 0.68);
}

function animate(node: Element, attribute: string, values: string[] | number[]) {
	const animation = document.createElementNS(node.namespaceURI, "animate");
	animation.setAttribute("attributeName", attribute);
	animation.setAttribute("dur", period + "s");
	animation.setAttribute("repeatCount", "indefinite");
	animation.setAttribute("values", values.join(";"));
	node.append(animation);
}

function strand(path: SVGPathElement) {
	const coordinates = path.getAttribute("d")!
		.match(/-?[\d.]+,-?[\d.]+/g)!
		.map((pair) => pair.split(",").map(Number));
	const last = coordinates.length - 1;
	const edge = coordinates.slice(0, coordinates.length / 2);
	const depth = edge.at(-1)![1];
	return edge.map(([x, y], i) => {
		const [u, v] = coordinates[last - i];
		const distance = i / (edge.length - 1);
		return {
			x: (x + u) / 2,
			y: (y + v) / 2,
			dx: x - u,
			dy: y - v,
			distance,
			slack: Math.sin(Math.PI * distance) ** 0.6 * (0.45 + y / depth),
		};
	});
}

type Point = ReturnType<typeof strand>[number];

function pull({ x, y, dx, dy, distance, slack }: Point, time: number) {
	const envelope = Math.sin(Math.PI / 2 * Math.min(1, time / 0.6, (period - time) / 1.4)) ** 2;
	const delay = 2.85 * (1 - distance);
	const first = time - 0.44 - delay;
	const second = first - 0.91;
	const answer = time - 5.65 - 3.5 * distance;
	const force = ripple(first) + 0.62 * ripple(second) - 0.78 * ripple(answer * 0.65);
	const drift = Math.sin(Math.PI * (2 * time / period - distance * 3.1)) * Math.sin(time * Math.PI / period) ** 2;
	const lift = 22 * force + 10 * drift;
	const sweep = 28 * (ripple(first - 0.28) + 0.58 * ripple(second - 0.28) - ripple(answer * 0.65 - 0.28));
	const glint = 0.76 * swell(first, 0.45) + 0.42 * swell(second, 0.34) + 0.63 * swell(answer, 0.72);
	const width = 1 + 0.13 * force * envelope;

	return {
		x: x + envelope * slack * (sweep - 13 * drift),
		y: y - envelope * slack * lift,
		dx: dx * width,
		dy: dy * width,
		glint: glint * envelope,
	};
}

function outline(points: ReturnType<typeof pull>[], sheen: boolean) {
	const outside = [];
	const inside = [];
	for (const { x, y, dx, dy, glint } of points) {
		const half = sheen ? glint * 0.23 : 0.5;
		const offset = sheen ? -0.24 : 0;
		const edge = (weight: number) => (x + dx * weight).toFixed(2) + "," + (y + dy * weight).toFixed(2);
		outside.push(edge(offset + half));
		inside.push(edge(offset - half));
	}
	return "M" + outside[0] + " C" + outside.slice(1).join(" ") +
		" L" + inside.at(-1) + " C" + inside.reverse().slice(1).join(" ") + "Z";
}

export function animateBeacon(svg: SVGSVGElement) {
	const thread = svg.querySelector<SVGPathElement>("[data-thread] path")!;
	const beam = svg.querySelector<SVGGElement>("[data-beam]")!;
	const points = strand(thread);
	const sheen = document.createElementNS(svg.namespaceURI, "path");
	sheen.setAttribute("fill", "#FFBD87");
	sheen.setAttribute("opacity", "0.78");
	thread.after(sheen);

	const ribbon = [];
	const light = [];
	const lantern = [];
	const ink = [];
	for (let i = 0; i <= period * samplesPerSecond; i++) {
		const t = i / samplesPerSecond;
		const pose = points.map((point) => pull(point, t));
		const dim = 0.095 * swell(t - 3.38, 0.4) + 0.17 * swell(t - 4.29, 0.38) + 0.055 * swell(t - 5.2, 0.92);
		ribbon.push(outline(pose, false));
		light.push(outline(pose, true));
		lantern.push(1 - dim);
		ink.push(1 - 0.31 * swell(t - 4.82, 0.97));
	}
	animate(thread, "d", ribbon);
	animate(sheen, "d", light);
	animate(beam, "opacity", lantern);
	animate(thread, "opacity", ink);

	svg.setCurrentTime(0);

	return () => {
		sheen.remove();
		for (const animation of svg.querySelectorAll("animate")) animation.remove();
	};
}
