<script lang="ts">
	import { onMount } from 'svelte';
	import AppHeader from '$lib/components/AppHeader.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import ProxyEditor from '$lib/components/ProxyEditor.svelte';
	import ProxyList from '$lib/components/ProxyList.svelte';
	import * as m from '$lib/paraglide/messages.js';
	import type { Locale } from '$lib/paraglide/runtime.js';
	import { checkProxy, createProxy, deleteProxy, loadProxies, updateProxy } from '$lib/utils/api';
	import { availableLanguages, changeLocale, initializeLocale, locale } from '$lib/utils/locale';
	import { getTheme, setTheme, subscribeTheme } from '$lib/utils/preferences';
	import {
		cloneProxy,
		newProxy,
		type ParamsDiagnostic,
		type ProxyConfig,
		type ProxyView
	} from '$lib/utils/types';

	type ViewMode = 'list' | 'new' | 'edit';

	let proxies: ProxyView[] = $state([]);
	let diagnostics: ParamsDiagnostic[] = $state([]);
	let loading = $state(true);
	let error = $state('');
	let notice = $state('');
	let noticeKind: 'success' | 'warning' | 'error' = $state('success');
	let mode: ViewMode = $state('list');
	let editing: ProxyConfig = $state(newProxy());
	let darkTheme = $state(false);
	let selectedLanguage: Locale = $derived($locale);
	let localeOptions = $derived({ locale: $locale });

	function showNotice(message: string, kind: 'success' | 'warning' | 'error' = 'success') {
		notice = message;
		noticeKind = kind;
	}

	async function refresh() {
		loading = true;
		error = '';
		try {
			const payload = await loadProxies();
			proxies = payload.proxies || [];
			diagnostics = payload.diagnostics || [];
		} catch (cause) {
			error = cause instanceof Error ? cause.message : m.load_failed({}, localeOptions);
		} finally {
			loading = false;
		}
	}

	function openNew() {
		editing = newProxy();
		mode = 'new';
		notice = '';
		window.scrollTo({ top: 0 });
	}

	function openEdit(proxy: ProxyView) {
		editing = cloneProxy(proxy);
		mode = 'edit';
		notice = '';
		window.scrollTo({ top: 0 });
	}

	function backToList() {
		mode = 'list';
		error = '';
		window.scrollTo({ top: 0 });
	}

	async function save(config: ProxyConfig) {
		const saved = mode === 'new' ? await createProxy(config) : await updateProxy(config);
		mode = 'list';
		await refresh();
		const conflicts = saved.issues.filter((issue) => issue.conflict).length;
		if (conflicts > 0) {
			showNotice(m.conflicts_found({}, localeOptions), 'warning');
		} else if (saved.issues.length > 0) {
			showNotice(m.registration_issues_found({}, localeOptions), 'error');
		} else {
			showNotice(m.proxy_saved({}, localeOptions));
		}
	}

	async function check(proxy: ProxyView) {
		error = '';
		try {
			const checked = await checkProxy(proxy.name);
			proxies = proxies.map((candidate) => (candidate.name === checked.name ? checked : candidate));
			const conflicts = checked.issues.filter((issue) => issue.conflict).length;
			if (conflicts > 0) showNotice(m.conflicts_found({}, localeOptions), 'warning');
			else if (checked.issues.length > 0) showNotice(m.registration_issues_found({}, localeOptions), 'error');
			else showNotice(m.no_conflicts({}, localeOptions));
		} catch (cause) {
			error = cause instanceof Error ? cause.message : m.load_failed({}, localeOptions);
		}
	}

	async function remove(proxy: ProxyView) {
		if (!window.confirm(m.delete_confirm({ name: proxy.name }, localeOptions))) return;
		error = '';
		try {
			await deleteProxy(proxy.name);
			proxies = proxies.filter((candidate) => candidate.name !== proxy.name);
			showNotice(m.proxy_deleted({}, localeOptions));
		} catch (cause) {
			error = cause instanceof Error ? cause.message : m.load_failed({}, localeOptions);
		}
	}

	function changeLanguage(candidate: string) {
		const language = availableLanguages.find(({ code }) => code === candidate);
		if (language) changeLocale(language.code);
	}

	function changeTheme(enabled: boolean) {
		darkTheme = setTheme(enabled ? 'dark' : 'light') === 'dark';
	}

	onMount(() => {
		const disconnectLocale = initializeLocale();
		darkTheme = setTheme(getTheme()) === 'dark';
		const unsubscribeTheme = subscribeTheme((theme) => {
			darkTheme = setTheme(theme) === 'dark';
		});
		void refresh();
		return () => {
			disconnectLocale();
			unsubscribeTheme();
		};
	});
</script>

<svelte:head>
	<title>{m.page_title({}, localeOptions)}</title>
	<meta name="description" content={m.page_description({}, localeOptions)} />
</svelte:head>

<div class="min-h-screen bg-base-200 text-base-content">
	<AppHeader
		{darkTheme}
		{selectedLanguage}
		languages={availableLanguages}
		showBack={mode !== 'list'}
		onThemeChange={changeTheme}
		onLanguageChange={changeLanguage}
		onNew={openNew}
		onBack={backToList}
	/>

	{#if mode === 'list'}
		<main class="mx-auto max-w-7xl px-4 py-6 sm:px-6 sm:py-9 lg:px-8">
			<div class="mb-6 flex items-end justify-between gap-4">
				<div>
					<h1 class="text-2xl font-bold tracking-tight sm:text-3xl">{m.product_name({}, localeOptions)}</h1>
					{#if !loading}<p class="mt-1 text-sm text-base-content/55">{m.proxy_count({ count: proxies.length }, localeOptions)}</p>{/if}
				</div>
			</div>

			{#if notice}
				<div class="alert mb-5" class:alert-success={noticeKind === 'success'} class:alert-warning={noticeKind === 'warning'} class:alert-error={noticeKind === 'error'} role="status">
					<Icon name={noticeKind === 'success' ? 'check' : 'warning'} /><span>{notice}</span>
					<button class="btn btn-ghost btn-xs ml-auto" type="button" onclick={() => (notice = '')}>✕</button>
				</div>
			{/if}

			{#if error}
				<div class="alert alert-error mb-5" role="alert"><Icon name="warning" /><span>{error}</span></div>
			{/if}

			{#if diagnostics.length > 0}
				<div class="collapse-arrow collapse surface mb-5">
					<input type="checkbox" />
					<div class="collapse-title flex items-center gap-2 font-bold"><Icon name="warning" size={18} /> {m.params_diagnostics({}, localeOptions)}</div>
					<div class="collapse-content">
						<p class="mb-3 text-sm text-base-content/60">{m.params_diagnostics_help({}, localeOptions)}</p>
						<ul class="space-y-2 text-sm">
							{#each diagnostics as diagnostic}
								<li><code class="font-semibold">{diagnostic.key}</code><span class="text-base-content/60"> — {diagnostic.message}</span></li>
							{/each}
						</ul>
					</div>
				</div>
			{/if}

			{#if loading}
				<div class="surface grid min-h-80 place-items-center">
					<div class="text-center text-sm text-base-content/60"><span class="loading loading-spinner loading-lg mb-3 block text-primary"></span>{m.loading({}, localeOptions)}</div>
				</div>
			{:else}
				<ProxyList {proxies} locale={$locale} onEdit={openEdit} onCheck={check} onDelete={remove} onNew={openNew} />
			{/if}
		</main>
	{:else}
		{#key `${mode}:${editing.name}`}
			<ProxyEditor config={editing} creating={mode === 'new'} locale={$locale} onSave={save} onCancel={backToList} />
		{/key}
	{/if}
</div>
