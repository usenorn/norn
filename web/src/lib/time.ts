const locale = "en-GB";

const dayMs = 86_400_000;

function parts(instant: string, timezone: string, options: Intl.DateTimeFormatOptions): string {
	return new Date(instant).toLocaleString(locale, { ...options, timeZone: timezone });
}

export function onDate(instant: string, timezone: string): string {
	return parts(instant, timezone, { year: "numeric", month: "short", day: "numeric" });
}

export function onDateAndTime(instant: string, timezone: string): string {
	return parts(instant, timezone, {
		month: "short",
		day: "numeric",
		hour: "2-digit",
		minute: "2-digit",
	});
}

export function onFullDateAndTime(instant: string, timezone: string): string {
	return parts(instant, timezone, {
		year: "numeric",
		month: "short",
		day: "numeric",
		hour: "2-digit",
		minute: "2-digit",
	});
}

export function atClock(instant: string, timezone: string): string {
	return parts(instant, timezone, { hour: "2-digit", minute: "2-digit", hour12: false });
}

export function onMonth(instant: string, timezone: string): string {
	return parts(instant, timezone, { year: "numeric", month: "short" });
}

export function elapsed(from: string, to: string): string {
	const seconds = Math.max(0, Math.floor((new Date(to).getTime() - new Date(from).getTime()) / 1000));

	if (seconds < 60) return `${seconds}s`;

	const minutes = Math.floor(seconds / 60);

	if (minutes < 60) return `${minutes}m ${seconds % 60}s`;

	const hours = Math.floor(minutes / 60);

	if (hours < 24) return `${hours}h ${minutes % 60}m`;

	return `${Math.floor(hours / 24)}d ${hours % 24}h`;
}

export function daysBetween(from: string, to: string): number {
	return Math.floor((new Date(to).getTime() - new Date(from).getTime()) / dayMs);
}

export function joinedOn(instant: string | undefined, timezone: string): string {
	if (!instant) return "Joined";

	return `Joined ${onDate(instant, timezone)}`;
}

export function lastActive(instant: string | undefined, now: string, timezone: string): string {
	if (!instant) return "Never signed in";

	const days = daysBetween(instant, now);

	if (days <= 0) return "Active today";
	if (days === 1) return "Active yesterday";
	if (days < 30) return `Active ${days} days ago`;

	return `Active ${onMonth(instant, timezone)}`;
}

export function onDayMonth(instant: string, now: string, timezone: string): string {
	const year = { year: "numeric" } as const;
	const sameYear = parts(instant, timezone, year) === parts(now, timezone, year);

	return parts(
		instant,
		timezone,
		sameYear ? { month: "short", day: "numeric" } : { year: "numeric", month: "short", day: "numeric" }
	);
}

export function dueLabel(
	due: string | undefined,
	now: string,
	timezone: string,
	settled: boolean
): string {
	if (!due) return "No due date";

	const today = calendarDate(now, timezone);

	if (due === today) return "Due today";
	if (due === shiftDays(today, 1)) return "Due tomorrow";
	if (due === shiftDays(today, -1)) return settled ? "Due yesterday" : "Overdue by a day";

	if (due < today) {
		return settled ? `Due ${onDueDate(due, today)}` : `Overdue · ${onDueDate(due, today)}`;
	}

	return `Due ${onDueDate(due, today)}`;
}

export function dueValue(
	due: string | undefined,
	now: string,
	timezone: string,
	settled: boolean
): string {
	const label = dueLabel(due, now, timezone, settled);

	if (!label.startsWith("Due ")) return label;

	const rest = label.slice("Due ".length);

	return rest.charAt(0).toUpperCase() + rest.slice(1);
}

export function overdue(due: string | undefined, now: string, timezone: string): boolean {
	return Boolean(due) && (due as string) < calendarDate(now, timezone);
}

function onDueDate(due: string, today: string): string {
	const sameYear = due.slice(0, 4) === today.slice(0, 4);

	return new Date(`${due}T00:00:00Z`).toLocaleString(locale, {
		...(sameYear ? {} : { year: "numeric" }),
		month: "short",
		day: "numeric",
		timeZone: "UTC",
	});
}

export function calendarDate(instant: string, timezone: string): string {
	const parts = new Intl.DateTimeFormat("en-CA", {
		year: "numeric",
		month: "2-digit",
		day: "2-digit",
		timeZone: timezone,
	}).format(new Date(instant));

	return parts;
}

export function clockHour(instant: string, timezone: string): number {
	return Math.floor((wallClock(Date.parse(instant), timezone) % dayMs) / hourMs);
}

export function instantAt(date: string, hour: number, timezone: string): string {
	const wall = Date.parse(`${date}T00:00:00Z`) + hour * hourMs;
	const near = wall - (wallClock(wall, timezone) - wall);

	return new Date(near - (wallClock(near, timezone) - wall)).toISOString();
}

const hourMs = 3_600_000;

function wallClock(instant: number, timezone: string): number {
	const parts = new Intl.DateTimeFormat("en-CA", {
		year: "numeric",
		month: "2-digit",
		day: "2-digit",
		hour: "2-digit",
		minute: "2-digit",
		second: "2-digit",
		hourCycle: "h23",
		timeZone: timezone,
	}).formatToParts(new Date(instant));
	const read = (type: Intl.DateTimeFormatPartTypes) =>
		parts.find((part) => part.type === type)?.value ?? "00";

	return Date.parse(
		`${read("year")}-${read("month")}-${read("day")}T${read("hour")}:${read("minute")}:${read("second")}Z`
	);
}

export function shiftDays(date: string, days: number): string {
	const shifted = new Date(`${date}T00:00:00Z`).getTime() + days * dayMs;

	return new Date(shifted).toISOString().slice(0, 10);
}

export function onCalendarDate(date: string): string {
	return new Date(`${date}T00:00:00Z`).toLocaleString(locale, {
		month: "short",
		day: "numeric",
		timeZone: "UTC",
	});
}

export function onCalendarDay(date: string): string {
	return new Date(`${date}T00:00:00Z`).toLocaleString(locale, {
		year: "numeric",
		month: "short",
		day: "numeric",
		timeZone: "UTC",
	});
}

export function cycleWindow(startsOn: string, endsOn: string): string {
	return `${onCalendarDate(startsOn)} – ${onCalendarDate(endsOn)}`;
}
