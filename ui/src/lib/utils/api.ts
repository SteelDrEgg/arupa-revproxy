import * as m from '$lib/paraglide/messages.js';
import { getLocale } from '$lib/paraglide/runtime.js';
import type { ProxiesPayload, ProxyConfig, ProxyView } from './types';

const PROXIES_API = '/reverse-proxy/api/proxies';
const CHECK_API = '/reverse-proxy/api/check';

interface Envelope<T> {
	success: boolean;
	message?: string;
	data?: T;
}

function localeOptions() {
	return { locale: getLocale() };
}

async function request<T>(url: string, init?: RequestInit): Promise<T> {
	const response = await fetch(url, {
		...init,
		headers: init?.body ? { 'Content-Type': 'application/json', ...init.headers } : init?.headers
	});
	let payload: Envelope<T>;
	try {
		payload = (await response.json()) as Envelope<T>;
	} catch {
		throw new Error(m.api_invalid_json({}, localeOptions()));
	}
	if (!response.ok || !payload.success) {
		throw new Error(payload.message || m.request_failed({ status: response.status }, localeOptions()));
	}
	if (payload.data === undefined) {
		return undefined as T;
	}
	return payload.data;
}

export async function loadProxies(): Promise<ProxiesPayload> {
	return request<ProxiesPayload>(PROXIES_API);
}

export async function createProxy(config: ProxyConfig): Promise<ProxyView> {
	const data = await request<{ proxy: ProxyView }>(PROXIES_API, {
		method: 'POST',
		body: JSON.stringify(config)
	});
	return data.proxy;
}

export async function updateProxy(config: ProxyConfig): Promise<ProxyView> {
	const data = await request<{ proxy: ProxyView }>(PROXIES_API, {
		method: 'PUT',
		body: JSON.stringify(config)
	});
	return data.proxy;
}

export async function deleteProxy(name: string): Promise<void> {
	await request<void>(`${PROXIES_API}?name=${encodeURIComponent(name)}`, { method: 'DELETE' });
}

export async function checkProxy(name: string): Promise<ProxyView> {
	const data = await request<{ proxy: ProxyView }>(CHECK_API, {
		method: 'POST',
		body: JSON.stringify({ name })
	});
	return data.proxy;
}
