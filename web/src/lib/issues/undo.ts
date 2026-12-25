import { dismissToast } from "#lib/toast/toasts.js";

type Offer = { issueId: string; fields: string[]; toast: number | string };

let offers: Offer[] = [];

export function offerUndo(issueId: string, fields: string[], toast: number | string) {
	offers = [...offers, { issueId, fields, toast }];
}

export function withdrawUndo(issueIds: string[], fields?: string[]) {
	const outdated = offers.filter(
		(offer) =>
			issueIds.includes(offer.issueId) &&
			(!fields || offer.fields.some((field) => fields.includes(field)))
	);

	if (outdated.length === 0) return;

	offers = offers.filter((offer) => !outdated.includes(offer));

	for (const { toast } of outdated) dismissToast(toast);
}
