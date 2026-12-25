import { describe, expect, it } from "vitest";
import type { Execution } from "./executions";
import { planDecision, type ExecutionPlan } from "./plans";

const waiting = { state: "awaiting_plan_approval", stage: "planning" } as Execution;
const right = { canDecide: true, decider: "Rae Okafor" };
const plan: ExecutionPlan = {
	id: "plan-1",
	executionId: "exec-45",
	revision: 1,
	body: "Rename the endpoint.",
	proposedAt: "2026-10-05T19:20:00Z",
};

describe("approving a plan", () => {
	it("waits while the run's questions could not be read", () => {
		expect(planDecision(waiting, plan, plan, [], "unavailable", right).kind).toBe("blocked");
	});

	it("is open once they are read and none is waiting", () => {
		expect(planDecision(waiting, plan, plan, [], "loaded", right).kind).toBe("open");
	});
});
