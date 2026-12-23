import { goto, type BeforeNavigate } from "$app/navigation";

export function resumeNavigation(navigation: BeforeNavigate) {
	if (!navigation.to) return;

	if (navigation.type === "popstate") history.go(navigation.delta);
	else if (navigation.willUnload) location.assign(navigation.to.url);
	else void goto(navigation.to.url);
}
