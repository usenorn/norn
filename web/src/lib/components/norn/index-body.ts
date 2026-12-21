import { tv } from "#lib/utils.js";

export const indexBody = tv({
	base: "motion-reveal mx-auto flex min-w-0 w-full flex-col gap-5 px-4 pt-5 pb-[calc(--spacing(10)+env(safe-area-inset-bottom))] sm:px-6 lg:px-8",
	variants: {
		layout: {
			collection: "max-w-page lg:pt-7",
			reader: "max-w-188 gap-6 lg:pt-10",
			editor: "max-w-188 gap-5 lg:pt-8",
			activity: "max-w-220 gap-6 lg:pt-8",
			compare: "max-w-300 gap-6",
			overview: "max-w-page lg:flex-row lg:items-start lg:gap-8 lg:pt-8",
		},
	},
});
