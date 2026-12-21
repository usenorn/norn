import { clsx, type ClassValue } from "clsx";
import { extendTailwindMerge } from "tailwind-merge";
import { createTV } from "tailwind-variants";

export type { VariantProps } from "tailwind-variants";

const twMergeConfig = {
	extend: {
		theme: {
			text: ["heading", "issue", "otp"],
			"font-weight": ["otp"],
			radius: ["track", "check", "skeleton", "row", "option", "switch"],
			spacing: [
				"control-xs", "control-sm", "control-md", "control-lg",
				"otp-slot", "otp-slot-sm", "otp-caret",
				"row", "row-x", "icon-row", "icon-toolbar", "sidebar", "detail", "page", "form",
			],
		},
	},
};

const twMerge = extendTailwindMerge(twMergeConfig);
export const tv = createTV({ twMergeConfig });

export function cn(...inputs: ClassValue[]) {
	return twMerge(clsx(inputs));
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type WithoutChild<T> = T extends { child?: any } ? Omit<T, "child"> : T;
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type WithoutChildren<T> = T extends { children?: any } ? Omit<T, "children"> : T;
export type WithoutChildrenOrChild<T> = WithoutChildren<WithoutChild<T>>;
export type WithElementRef<T, U extends HTMLElement = HTMLElement> = T & { ref?: U | null };

export type IconComponent = import("svelte").Component<{
	class?: string;
	"aria-hidden"?: boolean | "true" | "false";
}>;
