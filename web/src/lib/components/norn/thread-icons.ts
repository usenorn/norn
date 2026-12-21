const ink = "currentColor";
const paper = "var(--icon-paper, var(--card))";

function path(d: string, fill = "none", width = 1.5) {
	return `<path d="${d}" stroke="${width ? ink : "none"}" stroke-width="${width}" fill="${fill}"/>`;
}

function circle(x: number, y: number, r: number, fill = "none", width = 1.5) {
	return `<circle cx="${x}" cy="${y}" r="${r}" fill="${fill}" stroke="${width ? ink : "none"}" stroke-width="${width}"/>`;
}

function phase(t: number, start = 0, end = 1) {
	const u = Math.min(1, Math.max(0, (t - start) / (end - start)));
	return u * u * (3 - 2 * u);
}

function docs(t: number) {
	const turn = phase(t, 0, .92);
	const lift = Math.sin(Math.PI * turn);
	const edge = 6.5 * Math.cos(Math.PI * turn);
	const x = 8 + edge;
	const top = 3.35 - 2.36 * lift;
	const spread = path("M8 4.85 Q5.6 3.1 1.5 3.35 V12.65 Q5 12.35 8 14 Q11 12.35 14.5 12.65 V3.35 Q10.4 3.1 8 4.85 V14");
	const ribbon = phase(t, .61, 1) * 4.85;
	const bookmark = path(`M10.45 3.6 V${3.6 + ribbon} l1.25 -1.05 1.25 1.05 V3.3 Z`, ink, 0);
	const leaf = path(`M8 4.85 Q${8 + edge * .37} ${3.1 - lift} ${x} ${top} v9.3 Q${8 + edge * .46} ${12.35 - lift * 1.6} 8 14 Z`, paper);
	return spread + (ribbon > 1.1 ? bookmark : "") + leaf;
}

function review(t: number) {
	const scan = phase(t, 0, .84);
	const x = 10.35 - 4.6 * scan + 1.85 * phase(t, .68, 1);
	const y = 10.4 - 4.35 * phase(t, 0, .55) + 1.85 * phase(t, .55, 1);
	const page = path("M12.15 7.7 V4 L9.5 1.35 H3.8 Q2 1.35 2 3.15 V14.25 H8.3 M4.5 4.7 H9 M4.5 7.9 H9.5 M4.5 10.9 H7.3");
	const lens = circle(x, y, 5.15, paper, 0) + circle(x, y, 3.4, paper) + path(`M${x + 2.28} ${y + 2.28} l2.75 2.75`, "none", 1.85);
	const line = phase(t, .23, .62) * 1.85;
	return page + lens + path(`M${x - line} ${y - .97} h${2 * line} M${x - line} ${y + 1.17} h${1.36 * line}`, ink, 1.05);
}

function issues(t: number, lanes = 0) {
	const turn = phase(lanes, 0, .72);
	const pick = phase(t);
	const focus = phase(t, .12, .94);
	const shift = (list: number, board: number) => list + (board - list) * turn;
	const fold = phase(lanes, .14, .76);
	const extend = phase(lanes, .32, 1);
	const weight = 1.5 + 1.65 * extend;
	const row = (x: number, y: number, start: number, offset: number, height: number) => {
	    const edge = x + (start - x) * (1 - fold);
	    const corner = y + offset * phase(lanes, .76, 1);
	    const dot = circle(2.6 + (x - 2.6) * fold, y, 1.18 * (1 - fold), ink, 0);
	    return dot + path(`M${edge} ${corner} H${x} V${corner + (height - corner) * extend}`, "none", weight);
	};
	const top = shift(3 - 1.05 * focus, 2.275);
	const bottom = shift(13 + 1.05 * focus, 13.725);
	const stack = row(shift(13.7, 13.725), top, 5.45, .825, 9.35) + row(shift(5.45, 2.275), bottom, 11.75, -.825, 3.1);
	const slide = 1.5 * pick + .45 * Math.sin(Math.PI * pick);
	const left = shift(1 + slide, 6.15);
	const right = shift(14.65, 9.85);
	const y = 4.6 + (1.8 - 4.8 * pick) * phase(lanes, .56, 1);
	const base = y + shift(6.8, 7.05);
	const cut = shift(1.85, 1.25);
	const r = shift(1.4, 0);
	const ticket = path(`M${left} ${y} H${right - cut} l${cut} ${cut} V${base - r} Q${right} ${base} ${right - r} ${base} H${left} Z`, paper, shift(1.38, 1.42));
	const mark = circle(shift(2.6 + slide * 1.75, 8), 8, 1.18 * (1 - turn), ink, 0);
	const line = path(`M${shift(5.45 + slide * 1.68, 8)} 8 H${shift(12.15 + .45 * pick, 8)}`);
	const next = path(`M5.5 13.9 h5 v-${3 * pick * phase(lanes, .75, 1)} h-5 Z`, ink, 0);
	return stack + next + `<g opacity="${shift(focus, 1)}">${ticket}</g>` + mark + line;
}

function inbox(t: number, mail = 1) {
	const pull = phase(t, .06, .94);
	const rim = 8.05 + 1.1 * phase(t, 0, .44);
	const top = 8.25 - 6.75 * pull * mail;
	const tray = path(`M1.3 ${rim} L3.6 4.4 H12.4 L14.7 ${rim} V12.25 Q14.7 14 12.95 14 H1.3 Z`);
	const letter = path(`M3.55 ${top} h8.9 V11 H3.55 Z M3.55 ${top} L8 ${top + 3.25} L12.45 ${top}`, paper, 1.36);
	const lip = path(`M1.3 ${rim} H4.75 L6.3 ${rim + 1.65} H9.7 L11.25 ${rim} H14.7 V12.25 Q14.7 14 12.95 14 H1.3 Z`, paper);
	return tray + (pull * mail ? letter : "") + lip;
}

function mine(t: number) {
	const slide = phase(t, .16, .9);
	const clip = phase(t, 0, .26) - phase(t, .72, 1);
	const board = path("M5 3.25 H2.35 V14.55 H11.9 Q13.65 14.55 13.65 12.8 V3.25 H11");
	const tab = path(`M5 ${1.8 - .7 * clip} H11 v${2.5 - .55 * clip} H5 Z`, paper);
	const y = 10.4 - 3.1 * slide;
	const form = path(`M4.85 ${y} H11 M4.85 ${y + 3} h${3.9 * slide}`);
	return board + form + tab;
}

function projects(t: number) {
	const open = phase(t, 0, .7);
	const lift = phase(t, .16, 1);
	const back = path("M1.3 13.45 V3.9 Q1.3 2.4 2.8 2.4 H5.85 L7.8 4.35 H12.4 Q13.7 4.35 13.7 5.65 V12.25");
	const y = 7.15 - lift * 5.7;
	const file = path(`M4 ${y} H10 L12 ${y + 2} V12 H4 Z M6 ${y + 3.1} H10`, paper, 1.35);
	const rim = 6.9 + 1.55 * open;
	const flap = path(`M1.3 13.45 L${1.3 + 2.55 * open} ${rim} H${13.7 + 1.15 * open} L${13.7 - .85 * open} 13.45 Z`, paper);
	return back + file + flap;
}

function triage(t: number) {
	const feed = phase(t, 0, .73);
	const out = phase(t, .51, 1);
	const y = 1.6 + feed * 10.4;
	const width = 3.35 - 2.8 * feed;
	const funnel = path("M1.5 4.5 H14.5 L9.5 10 V12 L6.5 13.5 V10 Z");
	const item = path(`M${8 - width} ${y} h${width * 2}`);
	const row = path(`M${8 - 3.1 * out} 14.15 h${6.2 * out}`);
	return `<g transform="translate(0 ${-2.6 * phase(t, .2, .86)})">${funnel}</g><g opacity="${1 - out}">${item}</g>` + row;
}

function memories(t: number) {
	const sweep = phase(t);
	const dial = path("M1.5 2 V6 H5.5 M1.8 5.75 C3.05 2.4 5.7 1.25 8.3 1.45 C12.1 1.55 14.6 4.5 14.6 8 C14.6 11.6 11.75 14.55 8.15 14.55 C5.25 14.55 2.65 12.65 1.8 10");
	const hand = (length: number, angle: number) => path(`M8.15 8 l${length * Math.sin(angle)} ${-length * Math.cos(angle)}`);
	return dial + hand(3.92, .8 - 2.62 * sweep) + hand(2.93, 2.7 - 2.62 * sweep / 12) + circle(8.15, 8, 1, ink, 0);
}

function teams(t: number) {
	const meet = phase(t);
	const lead = 4 + meet;
	const join = 12.4 - 1.08 * meet;
	const second = circle(join, 5.4 - 1.9 * meet, 2.1, paper) + path(`M${join - 3.1} ${13.55 - meet} v-.95 c0 -4.8 6.1 -4.8 6.1 0 v.95`);
	const front = circle(lead, 4.35 + .8 * meet, 2.38, paper) + path(`M${lead - 3.65} 14 V13 c0 -5.15 7.3 -5.15 7.3 0 V14`, paper);
	return second + front;
}

function privateTeam(t: number) {
	const lift = phase(t);
	const frame = path("M4.6 6.8 V4.95 C4.6 .25 11.4 .25 11.4 4.95 V6.8 M2.3 6.8 H12 L13.7 8.5 V12.9 Q13.7 14.4 12.2 14.4 H2.3 Z");
	const keyhole = path("M8 10.1 V12.35") + circle(8, 10.05, 1.42, ink, 0);
	const plate = path(`M2.3 6.8 H${13.7 - 11.4 * lift} V14.4 H2.3 Z`, paper, 0);
	return keyhole + plate + frame;
}

function cycles(t: number) {
	const top = path("M1.65 7.35 C2.1 1.65 9.6 -.8 13.5 4.9 M13.5 1 V5.25 H9.25");
	return `<g transform="rotate(${90 * phase(t)} 8 8)">${top}<g transform="rotate(180 8 8)">${top}</g></g>`;
}

function bookmark(t: number) {
	const pull = phase(t);
	const tip = 5.65 + 6.05 * pull;
	const card = path("M3 3.75 V2.8 Q3 1.45 4.35 1.45 H11 L13 3.45 V14.45 H3 Z");
	const ribbon = path(`M5.88 1.5 V${tip} l2.12 -2 2.12 2 V1.5 Z`, ink, 0);
	return card + ribbon;
}

function workspace(t: number) {
	const turn = phase(t);
	const grid = path("M1.6 8 H14.4");
	const meridian = (x: number) => path(`M8 1.45 C${x} 3.55 ${x} 12.45 8 14.55`, "none", 1.25);
	const sweep = turn * 8.4;
	return circle(8, 8, 6.55) + grid + meridian(12.2 - sweep) + `<g opacity="${1 - turn}">${meridian(3.8 - sweep / 2)}</g><g opacity="${turn}">${meridian(16.4 - sweep / 2)}</g>`;
}

function views(t: number) {
	const spread = phase(t);
	const card = path("M2.45 6.5 H11.75 L13.55 8.3 V14.25 H2.45 Z", paper);
	const rear = path(`M${4.5 - 2.6 * spread} 1.35 h7`);
	const middle = path(`M${3.5 + 2.6 * spread} 3.95 h9`);
	return rear + middle + `<g transform="translate(${-1.3 * spread} 0)">${card}</g>`;
}

function search(t: number) {
	const aim = phase(t);
	const x = 6 + 1.5 * aim;
	const y = 6 + 1.5 * aim;
	const r = 4.7 + 1.22 * aim;
	const lens = circle(x, y, r) + path(`M${x + .7 * r} ${y + .7 * r} L14.55 14.55`, "none", 1.85);
	const read = phase(t, .22, .88);
	return lens + path(`M${x - 2.95 * read} ${y - 1.4} h${5.9 * read} M${x - 2.95 * read} ${y + 1.4} h${4.15 * read}`);
}

function add(t: number) {
	const open = phase(t);
	const size = 5.75 - 2.95 * open;
	const plus = path(`M${8 - size} 8 h${2 * size} M8 ${8 - size} v${2 * size}`, "none", 1.65);
	const sheet = path("M2.4 14.5 V3.35 Q2.4 1.5 4.25 1.5 H11.25 L13.6 3.85 V14.5 Z");
	return plus + `<g opacity="${open}" transform="translate(${-2 * (1 - open)} 0)">${sheet}</g>`;
}

function settings(t: number) {
	const slide = (y: number, x: number) => path(`M1.5 ${y} H14.5`) + circle(x, y, 2, paper, 1.4);
	return slide(4.5, 5 + 5 * phase(t, 0, .8)) + slide(11.5, 11 - 5 * phase(t, .24, 1));
}

function more() {
	return [2.85, 8, 13.15].map(x => circle(x, 8, 1.26, ink, 0)).join("");
}

export const drawings = {
	inbox, "my-issues": mine, issues, review, filter: triage, projects, logs: docs, history: memories,
	teams, private: privateTeam, cycles, save: bookmark, public: workspace, list: views, search, add, settings, more
};

export type ThreadIconName = keyof typeof drawings;
