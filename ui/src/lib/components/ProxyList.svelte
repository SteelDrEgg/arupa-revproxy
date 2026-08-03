<script lang="ts">
	import * as m from '$lib/paraglide/messages.js';
	import type { Locale } from '$lib/paraglide/runtime.js';
	import type { AccessConfig, ProxyView } from '$lib/utils/types';
	import Icon from './Icon.svelte';

	let {
		proxies,
		locale,
		onEdit,
		onCheck,
		onDelete,
		onNew
	}: {
		proxies: ProxyView[];
		locale: Locale;
		onEdit: (proxy: ProxyView) => void;
		onCheck: (proxy: ProxyView) => Promise<void>;
		onDelete: (proxy: ProxyView) => Promise<void>;
		onNew: () => void;
	} = $props();

	let working = $state('');
	let action = $state<'check' | 'delete' | ''>('');
	let localeOptions = $derived({ locale });

	function accessLabel(access: AccessConfig): string {
		if (access.kind === 'public') return m.access_public_short({}, localeOptions);
		if (access.kind === 'group') return access.group || m.access_group({}, localeOptions);
		return m.access_login_short({}, localeOptions);
	}

	async function run(proxy: ProxyView, next: 'check' | 'delete') {
		working = proxy.name;
		action = next;
		try {
			if (next === 'check') await onCheck(proxy);
			else await onDelete(proxy);
		} finally {
			working = '';
			action = '';
		}
	}
</script>

{#if proxies.length === 0}
	<section class="card card-border grid min-h-80 place-items-center bg-base-100 p-8 text-center shadow-sm">
		<div class="max-w-sm">
			<div class="mx-auto mb-5 grid size-16 place-items-center rounded-box bg-primary/10 text-primary">
				<Icon name="route" size={32} />
			</div>
			<h2 class="text-xl font-bold">{m.empty_title({}, localeOptions)}</h2>
			<p class="mt-2 text-sm leading-relaxed text-base-content/60">{m.empty_description({}, localeOptions)}</p>
			<button class="btn btn-primary mt-6 gap-2" type="button" onclick={onNew}>
				<Icon name="plus" size={18} />
				{m.create_first_proxy({}, localeOptions)}
			</button>
		</div>
	</section>
{:else}
	<div class="grid gap-4 xl:grid-cols-2">
		{#each proxies as proxy (proxy.name)}
			<article class="card card-border overflow-hidden bg-base-100 shadow-sm">
				<div class="flex items-start gap-4 p-5 sm:p-6">
					<div class="grid size-11 shrink-0 place-items-center rounded-box bg-secondary/12 text-secondary">
						<Icon name="server" size={22} />
					</div>
					<div class="min-w-0 flex-1">
						<div class="flex flex-wrap items-center gap-2">
							<h2 class="truncate text-lg font-bold">{proxy.name}</h2>
							{#if proxy.issues.length === 0}
								<span class="badge badge-success badge-sm gap-1"><Icon name="check" size={13} /> {m.healthy({}, localeOptions)}</span>
							{:else if proxy.issues.some((issue) => issue.conflict)}
								<span class="badge badge-warning badge-sm">{m.conflict_count({ count: proxy.issues.filter((issue) => issue.conflict).length }, localeOptions)}</span>
							{:else}
								<span class="badge badge-error badge-sm">{m.issue_count({ count: proxy.issues.length }, localeOptions)}</span>
							{/if}
						</div>
						<div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-base-content/60">
							<span class="badge badge-ghost badge-sm uppercase">{proxy.upstream.network === 'tcp' ? m.tcp({}, localeOptions) : m.unix({}, localeOptions)}</span>
							<code class="truncate">{proxy.upstream.scheme}://{proxy.upstream.address}</code>
						</div>
					</div>
				</div>

				<div class="border-y border-base-300/70 bg-base-200/45 px-5 py-4 sm:px-6">
					<div class="mb-3 flex items-center gap-2 text-xs font-bold uppercase tracking-wider text-base-content/50">
						<Icon name="route" size={15} />
						{m.route_count({ count: proxy.routes.length }, localeOptions)}
					</div>
					<div class="space-y-2">
						{#each proxy.routes as route}
							<div class="flex min-w-0 items-center gap-2 text-sm">
								<span class="badge badge-neutral badge-sm w-18 shrink-0 font-mono">{route.method || 'ANY'}</span>
								<code class="min-w-0 flex-1 truncate font-semibold">{route.pattern}</code>
								<span class="badge badge-outline badge-sm max-w-32 truncate">
									<Icon name={route.access.kind === 'public' ? 'globe' : 'shield'} size={12} />
									{accessLabel(route.access)}
								</span>
							</div>
						{/each}
					</div>
				</div>

				{#if proxy.issues.length > 0}
					<div class="space-y-2 border-b border-base-300/70 px-5 py-4 sm:px-6">
						{#each proxy.issues as issue}
							<div class="flex gap-2 text-xs leading-relaxed text-warning">
								<Icon name="warning" size={15} className="mt-0.5 shrink-0" />
								<span><code>{issue.resource_id || m.unknown_resource({}, localeOptions)}</code>: {issue.message}</span>
							</div>
						{/each}
					</div>
				{/if}

				<div class="flex flex-wrap justify-end gap-2 p-4 sm:px-6">
					<!-- This button reregisters route -->
<!--					<button class="btn btn-ghost btn-sm gap-1.5" type="button" disabled={working === proxy.name} onclick={() => run(proxy, 'check')}>-->
<!--						<span class:animate-spin={working === proxy.name && action === 'check'}><Icon name="refresh" size={16} /></span>-->
<!--						{working === proxy.name && action === 'check' ? m.checking({}, localeOptions) : m.check_conflicts({}, localeOptions)}-->
<!--					</button>-->
					<button class="btn btn-ghost btn-sm gap-1.5" type="button" disabled={working === proxy.name} onclick={() => onEdit(proxy)}>
						<Icon name="edit" size={16} /> {m.edit({}, localeOptions)}
					</button>
					<button class="btn btn-ghost btn-sm gap-1.5 text-error" type="button" disabled={working === proxy.name} onclick={() => run(proxy, 'delete')}>
						<Icon name="trash" size={16} />
						{working === proxy.name && action === 'delete' ? m.deleting({}, localeOptions) : m.delete({}, localeOptions)}
					</button>
				</div>
			</article>
		{/each}
	</div>
{/if}
