import type { DocTree } from "#lib/docs/docs.js";

export type DocsPreview = { tree: DocTree };

export const docsPreviewStates: Record<string, DocsPreview> = import.meta.env.DEV
	? {
			loading: { tree: { kind: "loading" } },
			unavailable: { tree: { kind: "unavailable" } },
			empty: { tree: { kind: "empty" } },
			ready: {
				tree: {
					kind: "ready",
					partial: false,
					docs: [
						{
							id: "00000000-0000-4000-8000-000000000a01",
							title: "On-call runbook",
							audience: { visibility: "workspace" },
						},
						{
							id: "00000000-0000-4000-8000-000000000a02",
							parentId: "00000000-0000-4000-8000-000000000a01",
							title: "Restarting the payment worker",
							audience: { visibility: "workspace" },
						},
						{
							id: "00000000-0000-4000-8000-000000000a03",
							title: "Checkout rebuild decisions",
							audience: { visibility: "project", projectId: "00000000-0000-4000-8000-000000000801" },
						},
						{
							id: "00000000-0000-4000-8000-000000000a04",
							title: "Interview notes",
							audience: { visibility: "personal" },
						},
					],
					sections: [
						{
							key: "workspace",
							title: "Workspace",
							visibility: "workspace",
							nodes: [
								{
									doc: {
										id: "00000000-0000-4000-8000-000000000a01",
										title: "On-call runbook",
										audience: { visibility: "workspace" },
									},
									children: [
										{
											doc: {
												id: "00000000-0000-4000-8000-000000000a02",
												parentId: "00000000-0000-4000-8000-000000000a01",
												title: "Restarting the payment worker",
												audience: { visibility: "workspace" },
											},
											children: [],
										},
									],
								},
							],
						},
						{
							key: "project:00000000-0000-4000-8000-000000000801",
							title: "Checkout rebuild",
							visibility: "project",
							projectId: "00000000-0000-4000-8000-000000000801",
							nodes: [
								{
									doc: {
										id: "00000000-0000-4000-8000-000000000a03",
										title: "Checkout rebuild decisions",
										audience: { visibility: "project", projectId: "00000000-0000-4000-8000-000000000801" },
									},
									children: [],
								},
							],
						},
						{
							key: "personal",
							title: "Personal",
							visibility: "personal",
							nodes: [
								{
									doc: {
										id: "00000000-0000-4000-8000-000000000a04",
										title: "Interview notes",
										audience: { visibility: "personal" },
									},
									children: [],
								},
							],
						},
					],
				},
			},
		}
	: {};
