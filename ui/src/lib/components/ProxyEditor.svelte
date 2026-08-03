<script lang="ts">
	import * as m from '$lib/paraglide/messages.js';
	import type { Locale } from '$lib/paraglide/runtime.js';
	import { cloneProxy, newProxy, newRoute, type ProxyConfig } from '$lib/utils/types';
	import Icon from './Icon.svelte';

	let {
		config,
		creating,
		locale,
		onSave,
		onCancel
	}: {
		config: ProxyConfig;
		creating: boolean;
		locale: Locale;
		onSave: (config: ProxyConfig) => Promise<void>;
		onCancel: () => void;
	} = $props();

	let draft = $state<ProxyConfig>(newProxy());
	let saving = $state(false);
	let error = $state('');
	let localeOptions = $derived({ locale });
	const methods = ['', 'GET', 'HEAD', 'POST', 'PUT', 'PATCH', 'DELETE', 'OPTIONS', 'CONNECT', 'TRACE'];

	$effect.pre(() => {
		draft = cloneProxy(config);
	});

	function addRoute() {
		draft.routes.push(newRoute());
	}

	function removeRoute(index: number) {
		if (draft.routes.length <= 1) return;
		draft.routes.splice(index, 1);
	}

	function prefixChanged(index: number) {
		if (!draft.routes[index].rewrite_prefix) draft.routes[index].rewrite_location = false;
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		saving = true;
		try {
			await onSave(cloneProxy(draft));
		} catch (cause) {
			error = cause instanceof Error ? cause.message : m.request_failed({ status: 0 }, localeOptions);
		} finally {
			saving = false;
		}
	}
</script>

<main class="mx-auto max-w-5xl px-4 py-6 sm:px-6 sm:py-10 lg:px-8">
	<button class="btn btn-ghost btn-sm -ml-2 mb-4 gap-1.5" type="button" onclick={onCancel} disabled={saving}>
		<Icon name="arrow-left" size={17} />
		{m.back_to_proxies({}, localeOptions)}
	</button>

	<div class="mb-7">
		<h1 class="text-2xl font-bold tracking-tight sm:text-3xl">
			{creating ? m.new_proxy_title({}, localeOptions) : m.edit_proxy_title({ name: config.name }, localeOptions)}
		</h1>
		<p class="mt-2 text-sm text-base-content/60">{m.editor_description({}, localeOptions)}</p>
	</div>

	{#if error}
		<div class="alert alert-error mb-5" role="alert"><Icon name="warning" /><span>{error}</span></div>
	{/if}

	<form class="space-y-5" onsubmit={submit}>
		<section class="card card-border bg-base-100 p-5 shadow-sm sm:p-6">
			<div class="mb-5 flex items-center gap-3">
				<div class="grid size-9 place-items-center rounded-box bg-primary/10 text-primary"><Icon name="shield" size={19} /></div>
				<h2 class="text-lg font-bold">{m.identity({}, localeOptions)}</h2>
			</div>
			<label class="field-label" for="proxy-name">{m.proxy_name({}, localeOptions)}</label>
			<input
				id="proxy-name"
				class="input w-full"
				type="text"
				bind:value={draft.name}
				placeholder={m.proxy_name_placeholder({}, localeOptions)}
				disabled={!creating || saving}
				required
				maxlength="80"
			/>
			<p class="field-help">{m.proxy_name_help({}, localeOptions)}</p>
		</section>

		<section class="card card-border bg-base-100 p-5 shadow-sm sm:p-6">
			<div class="mb-5 flex items-center gap-3">
				<div class="grid size-9 place-items-center rounded-box bg-secondary/10 text-secondary"><Icon name="server" size={19} /></div>
				<h2 class="text-lg font-bold">{m.upstream({}, localeOptions)}</h2>
			</div>
			<div class="grid gap-5 sm:grid-cols-[1fr_1fr_2fr]">
				<div>
					<label class="field-label" for="network">{m.network({}, localeOptions)}</label>
					<select id="network" class="select w-full" bind:value={draft.upstream.network} disabled={saving}>
						<option value="tcp">{m.tcp({}, localeOptions)}</option>
						<option value="unix">{m.unix({}, localeOptions)}</option>
					</select>
				</div>
				<div>
					<label class="field-label" for="scheme">{m.scheme({}, localeOptions)}</label>
					<select id="scheme" class="select w-full" bind:value={draft.upstream.scheme} disabled={saving}>
						<option value="http">HTTP</option>
						<option value="https">HTTPS</option>
					</select>
				</div>
				<div>
					<label class="field-label" for="address">{m.address({}, localeOptions)}</label>
					<input
						id="address"
						class="input w-full font-mono"
						type="text"
						bind:value={draft.upstream.address}
						placeholder={draft.upstream.network === 'tcp' ? m.tcp_address_placeholder({}, localeOptions) : m.unix_address_placeholder({}, localeOptions)}
						disabled={saving}
						required
					/>
					<p class="field-help">{draft.upstream.network === 'tcp' ? m.tcp_address_help({}, localeOptions) : m.unix_address_help({}, localeOptions)}</p>
				</div>
			</div>
		</section>

		<section class="space-y-4">
			<div class="flex items-end justify-between gap-4 px-1">
				<div>
					<h2 class="text-lg font-bold">{m.routes({}, localeOptions)}</h2>
					<p class="mt-1 text-xs text-base-content/60">{m.routes_help({}, localeOptions)}</p>
				</div>
				<button class="btn btn-outline btn-sm shrink-0 gap-1.5" type="button" onclick={addRoute} disabled={saving || draft.routes.length >= 50}>
					<Icon name="plus" size={16} /> {m.add_route({}, localeOptions)}
				</button>
			</div>

			{#each draft.routes as route, index}
				<article class="card card-border bg-base-100 p-5 shadow-sm sm:p-6">
					<div class="mb-5 flex items-center justify-between gap-3">
						<div class="flex items-center gap-3">
							<div class="grid size-8 place-items-center rounded-box bg-accent/12 text-accent"><Icon name="route" size={17} /></div>
							<h3 class="font-bold">{m.route_number({ number: index + 1 }, localeOptions)}</h3>
						</div>
						<button class="btn btn-ghost btn-sm btn-circle text-error" type="button" onclick={() => removeRoute(index)} disabled={saving || draft.routes.length === 1} aria-label={m.remove_route({}, localeOptions)}>
							<Icon name="trash" size={17} />
						</button>
					</div>

					<div class="grid gap-5 sm:grid-cols-[10rem_minmax(0,1fr)]">
						<div>
							<label class="field-label" for={`method-${index}`}>{m.method({}, localeOptions)}</label>
							<select id={`method-${index}`} class="select w-full font-mono" bind:value={route.method} disabled={saving}>
								{#each methods as method}
									<option value={method}>{method || m.any_method({}, localeOptions)}</option>
								{/each}
							</select>
						</div>
						<div>
							<label class="field-label" for={`path-${index}`}>{m.path({}, localeOptions)}</label>
							<input id={`path-${index}`} class="input w-full font-mono" type="text" bind:value={route.pattern} placeholder={m.path_placeholder({}, localeOptions)} disabled={saving} required />
						</div>
					</div>

					<div class="divider my-4"></div>
					<div class="grid gap-5 md:grid-cols-2">
						<div>
							<label class="field-label" for={`access-${index}`}>{m.access({}, localeOptions)}</label>
							<select id={`access-${index}`} class="select w-full" bind:value={route.access.kind} disabled={saving}>
								<option value="public">{m.access_public({}, localeOptions)}</option>
								<option value="login">{m.access_login({}, localeOptions)}</option>
								<option value="group">{m.access_group({}, localeOptions)}</option>
							</select>
							{#if route.access.kind === 'group'}
								<label class="field-label mt-4" for={`group-${index}`}>{m.group_name({}, localeOptions)}</label>
								<input id={`group-${index}`} class="input w-full" type="text" bind:value={route.access.group} placeholder={m.group_placeholder({}, localeOptions)} disabled={saving} required maxlength="128" />
							{/if}
						</div>
						<div class="space-y-4 rounded-box bg-base-200/60 p-4">
							<label class="flex cursor-pointer items-start gap-3">
								<input class="checkbox checkbox-primary checkbox-sm mt-0.5" type="checkbox" bind:checked={route.rewrite_prefix} onchange={() => prefixChanged(index)} disabled={saving} />
								<span><span class="block text-sm font-semibold">{m.rewrite_prefix({}, localeOptions)}</span><span class="mt-1 block text-xs text-base-content/55">{m.rewrite_prefix_help({}, localeOptions)}</span></span>
							</label>
							<label class="flex cursor-pointer items-start gap-3" class:opacity-50={!route.rewrite_prefix}>
								<input class="checkbox checkbox-primary checkbox-sm mt-0.5" type="checkbox" bind:checked={route.rewrite_location} disabled={saving || !route.rewrite_prefix} />
								<span><span class="block text-sm font-semibold">{m.rewrite_location({}, localeOptions)}</span><span class="mt-1 block text-xs text-base-content/55">{m.rewrite_location_help({}, localeOptions)}</span></span>
							</label>
						</div>
					</div>
				</article>
			{/each}
		</section>

		<div class="sticky bottom-0 z-10 -mx-4 flex justify-end gap-3 border-t border-base-300 bg-base-200/90 px-4 py-4 backdrop-blur-xl sm:static sm:mx-0 sm:border-0 sm:bg-transparent sm:px-0 sm:backdrop-blur-none">
			<button class="btn btn-ghost" type="button" onclick={onCancel} disabled={saving}>{m.cancel({}, localeOptions)}</button>
			<button class="btn btn-primary min-w-36 gap-2" type="submit" disabled={saving}>
				{#if saving}<span class="loading loading-spinner loading-sm"></span>{:else}<Icon name="check" size={18} />{/if}
				{saving ? m.saving({}, localeOptions) : m.save_proxy({}, localeOptions)}
			</button>
		</div>
	</form>
</main>
