import { describe, expect, it } from "vitest";
import { withDeliveries, type Invite } from "./invites";

const invite = (id: string, status: Invite["status"]): Invite => ({
	email: `${id}@northwind.co`,
	role: "member",
	teamIds: [],
	status,
	invitationId: id,
});

describe("following invitations out", () => {
	it("settles a pending invitation with what the provider reported", () => {
		const rows = withDeliveries([invite("a", "pending")], [{ id: "a", delivery: "failed" }]);

		expect(rows[0].status).toBe("failed");
	});

	it("stops waiting for an invitation that is no longer outstanding", () => {
		const rows = withDeliveries([invite("a", "pending")], []);

		expect(rows[0].status).toBe("closed");
	});

	it("leaves an invitation that already went out alone", () => {
		const rows = withDeliveries([invite("a", "sent")], []);

		expect(rows[0].status).toBe("sent");
	});
});
