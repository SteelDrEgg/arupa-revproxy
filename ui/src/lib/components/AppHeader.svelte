<script lang="ts">
	import * as m from '$lib/paraglide/messages.js';
	import type { Locale } from '$lib/paraglide/runtime.js';
	import type { AvailableLanguage } from '$lib/utils/locale';
	import Icon from './Icon.svelte';

	let {
		darkTheme,
		selectedLanguage,
		languages,
		showBack = false,
		onThemeChange,
		onLanguageChange,
		onNew,
		onBack
	}: {
		darkTheme: boolean;
		selectedLanguage: Locale;
		languages: AvailableLanguage[];
		showBack?: boolean;
		onThemeChange: (dark: boolean) => void;
		onLanguageChange: (locale: string) => void;
		onNew: () => void;
		onBack: () => void;
	} = $props();

	let localeOptions = $derived({ locale: selectedLanguage });
</script>

<header class="sticky top-0 z-20 border-b border-base-300/80 bg-base-100/90 backdrop-blur-xl">
	<div class="mx-auto flex h-16 max-w-7xl items-center gap-3 px-4 sm:px-6 lg:px-8">
		{#if showBack}
			<button class="btn btn-ghost btn-circle" type="button" onclick={onBack} aria-label={m.back_to_proxies({}, localeOptions)}>
				<Icon name="arrow-left" />
			</button>
		{:else}
			<div class="grid size-10 place-items-center rounded-xl bg-primary text-primary-content shadow-sm">
				<Icon name="route" size={23} />
			</div>
		{/if}

		<div class="min-w-0 flex-1">
			<div class="truncate text-base font-bold sm:text-lg">{m.product_name({}, localeOptions)}</div>
			<div class="hidden truncate text-xs text-base-content/55 sm:block">{m.product_subtitle({}, localeOptions)}</div>
		</div>

		<label class="sr-only" for="language-select">{m.language({}, localeOptions)}</label>
		<select
			id="language-select"
			class="select select-ghost select-sm w-auto"
			value={selectedLanguage}
			onchange={(event) => onLanguageChange(event.currentTarget.value)}
		>
			{#each languages as language}
				<option value={language.code}>{language.nativeName}</option>
			{/each}
		</select>

		<button
			class="btn btn-ghost btn-circle btn-sm"
			type="button"
			onclick={() => onThemeChange(!darkTheme)}
			aria-label={darkTheme ? m.theme_light({}, localeOptions) : m.theme_dark({}, localeOptions)}
		>
			<Icon name={darkTheme ? 'sun' : 'moon'} />
		</button>

		{#if !showBack}
			<button class="btn btn-primary btn-sm gap-1.5" type="button" onclick={onNew}>
				<Icon name="plus" size={18} />
				<span class="hidden sm:inline">{m.new_proxy({}, localeOptions)}</span>
			</button>
		{/if}
	</div>
</header>
