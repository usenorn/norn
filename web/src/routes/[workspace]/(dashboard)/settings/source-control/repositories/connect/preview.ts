import type { ConnectRepositoriesView } from "./+page.server";

export type ConnectRepositoriesPreview = { view: ConnectRepositoriesView };

export const connectRepositoriesPreviewStates: Record<string, ConnectRepositoriesPreview> =
	import.meta.env.DEV
		? {
				offered: {
					view: {
						kind: "choose",
						connections: [
							{
								id: "c1",
								provider: "github",
								authKind: "app",
								tokenSet: false,
								tokenHint: "",
								status: "connected",
								identityLogin: "nornbot[bot]",
								accountLogin: "northwind",
								verifiedAt: "2026-08-13T09:00:00Z",
								repositoryCount: 1,
								createdAt: "2026-08-11T09:00:00Z",
								updatedAt: "2026-08-13T09:00:00Z",
							},
						],
						chosenId: "c1",
						offer: { kind: "offered", repositories: [
							{
								externalId: "1",
								fullName: "northwind/platform",
								private: true,
								defaultBranch: "main",
							},
							{ externalId: "2", fullName: "northwind/web", private: false, defaultBranch: "main" },
							{ externalId: "3", fullName: "northwind/docs", private: false, defaultBranch: "main" },
						] },
						connected: [{ connectionId: "c1", fullName: "northwind/docs" }],
					},
				},
				offer_unreadable: {
					view: {
						kind: "choose",
						connections: [
							{
								id: "c1",
								provider: "github",
								authKind: "app",
								tokenSet: false,
								tokenHint: "",
								status: "connected",
								identityLogin: "nornbot[bot]",
								accountLogin: "northwind",
								verifiedAt: "2026-08-13T09:00:00Z",
								repositoryCount: 0,
								createdAt: "2026-08-11T09:00:00Z",
								updatedAt: "2026-08-13T09:00:00Z",
							},
						],
						chosenId: "c1",
						offer: { kind: "unreadable" },
						connected: [],
					},
				},
				granted_nothing: {
					view: {
						kind: "choose",
						connections: [
							{
								id: "c1",
								provider: "github",
								authKind: "app",
								tokenSet: false,
								tokenHint: "",
								status: "connected",
								identityLogin: "nornbot[bot]",
								accountLogin: "northwind",
								verifiedAt: "2026-08-13T09:00:00Z",
								repositoryCount: 0,
								createdAt: "2026-08-11T09:00:00Z",
								updatedAt: "2026-08-13T09:00:00Z",
							},
						],
						chosenId: "c1",
						offer: { kind: "offered", repositories: [] },
						connected: [],
					},
				},
				no_connection: { view: { kind: "no_connection" } },
				forbidden: { view: { kind: "forbidden" } },
				unavailable: { view: { kind: "unavailable" } },
			}
		: {};
