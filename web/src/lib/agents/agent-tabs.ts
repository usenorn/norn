export const agentTabs = [
	{ value: "overview", label: "Overview" },
	{ value: "execution", label: "Execution" },
	{ value: "capabilities", label: "Capabilities" },
	{ value: "telegram", label: "Telegram" },
	{ value: "scope", label: "Scope" },
	{ value: "instructions", label: "Instructions" },
	{ value: "activity", label: "Activity" },
] as const;

export type AgentDetailTab = (typeof agentTabs)[number]["value"];

const actionTabs = { "/telegram": "telegram", "/connect": "capabilities", connection: "capabilities" } as const;

export function agentTab(search: Pick<URLSearchParams, "get" | "has">): AgentDetailTab {
	const named = agentTabs.find((tab) => tab.value === search.get("tab"));

	if (named) return named.value;

	for (const [asked, tab] of Object.entries(actionTabs)) {
		if (search.has(asked)) return tab;
	}

	return "overview";
}
