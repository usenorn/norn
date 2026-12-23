<script lang="ts">
	import SsoLink from "./sso-link.svelte";
	import { providerLabel, type SignInWorkspace } from "./sign-in-step";

	let {
		workspaces,
		returnTo,
		preferred,
	}: { workspaces: SignInWorkspace[]; returnTo: string; preferred: boolean } = $props();
</script>

<ul class="flex flex-col gap-2">
	{#each workspaces as workspace (workspace.workspace)}
		<li>
			<SsoLink
				workspace={workspace.workspace}
				{returnTo}
				variant={preferred ? "default" : "secondary"}
				size="access"
				class="w-full"
			>
				{providerLabel(workspace, workspaces.length)}
			</SsoLink>
		</li>
	{/each}
</ul>
