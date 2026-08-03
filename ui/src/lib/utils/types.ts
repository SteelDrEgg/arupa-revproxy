export type ProxyNetwork = 'tcp' | 'unix';
export type ProxyScheme = 'http' | 'https';
export type AccessKind = 'public' | 'login' | 'group';

export interface AccessConfig {
	kind: AccessKind;
	group?: string;
}

export interface UpstreamConfig {
	network: ProxyNetwork;
	address: string;
	scheme: ProxyScheme;
}

export interface RouteConfig {
	method: string;
	pattern: string;
	rewrite_prefix: boolean;
	rewrite_location: boolean;
	access: AccessConfig;
}

export interface RegistrationIssue {
	resource_id: string;
	message: string;
	conflict: boolean;
}

export interface ProxyConfig {
	name: string;
	upstream: UpstreamConfig;
	routes: RouteConfig[];
}

export interface ProxyView extends ProxyConfig {
	issues: RegistrationIssue[];
}

export interface ParamsDiagnostic {
	key: string;
	message: string;
}

export interface ProxiesPayload {
	proxies: ProxyView[];
	diagnostics: ParamsDiagnostic[];
}

export interface LanguageDefinition {
	name: string;
	nativeName: string;
}

export function newRoute(): RouteConfig {
	return {
		method: '',
		pattern: '/',
		rewrite_prefix: false,
		rewrite_location: false,
		access: { kind: 'login' }
	};
}

export function newProxy(): ProxyConfig {
	return {
		name: '',
		upstream: { network: 'tcp', address: '', scheme: 'http' },
		routes: [newRoute()]
	};
}

export function cloneProxy(proxy: ProxyConfig): ProxyConfig {
	return {
		name: proxy.name,
		upstream: { ...proxy.upstream },
		routes: proxy.routes.map((route) => ({
			...route,
			access: { ...route.access }
		}))
	};
}
