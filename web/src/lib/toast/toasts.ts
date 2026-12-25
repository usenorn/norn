import { toast } from "svelte-sonner";
import Toast, { type ToastTone } from "#lib/components/norn/toast.svelte";

export type Raised = {
	href?: string;
	detail?: string;
	action?: string;
	tone?: ToastTone;
	duration?: number;
	onaction?: () => void;
};

const failureFor = 8_000;
const actionFor = 10_000;

let passing: number | string | undefined;

export function showToast(message: string, options: Raised = {}) {
	if (passing !== undefined) toast.dismiss(passing);

	let taken = false;

	const id = toast.custom(Toast, {
		unstyled: true,
		duration: options.duration ?? (options.onaction ? actionFor : undefined),
		componentProps: {
			message,
			href: options.href,
			detail: options.detail,
			action: options.action,
			tone: options.tone,
			onaction:
				options.onaction &&
				(() => {
					if (taken) return;

					taken = true;
					toast.dismiss(id);
					options.onaction?.();
				}),
			onnavigate: () => toast.dismiss(id),
		},
		onDismiss: () => release(id),
		onAutoClose: () => release(id),
	});

	passing = mustStay(options) ? undefined : id;

	return id;
}

export function mustStay(options: Raised): boolean {
	return (
		options.onaction !== undefined ||
		options.href !== undefined ||
		options.tone === "failure" ||
		options.tone === "pending"
	);
}

export function dismissToast(id: number | string) {
	toast.dismiss(id);
	release(id);
}

function release(id: number | string) {
	if (passing === id) passing = undefined;
}

export function showPending(message: string): () => void {
	const id = showToast(message, { tone: "pending", duration: Number.POSITIVE_INFINITY });

	return () => dismissToast(id);
}

export function showSuccess(message: string, options: Omit<Raised, "tone"> = {}) {
	return showToast(message, { ...options, tone: "success" });
}

export function showFailure(message: string, options: Omit<Raised, "tone"> = {}) {
	return showToast(message, {
		...options,
		tone: "failure",
		duration: options.duration ?? (options.onaction ? actionFor : failureFor),
	});
}
