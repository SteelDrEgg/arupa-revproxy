<script lang="ts">
	import ArrowLeftIcon from '@iconify-svelte/mynaui/arrow-left';
	import CheckIcon from '@iconify-svelte/mynaui/check';
	import DangerTriangleIcon from '@iconify-svelte/mynaui/danger-triangle';
	import EditIcon from '@iconify-svelte/mynaui/edit';
	import GitBranchIcon from '@iconify-svelte/mynaui/git-branch';
	import GlobeIcon from '@iconify-svelte/mynaui/globe';
	import PlusIcon from '@iconify-svelte/mynaui/plus';
	import RefreshIcon from '@iconify-svelte/mynaui/refresh';
	import ServersIcon from '@iconify-svelte/mynaui/servers';
	import ShieldIcon from '@iconify-svelte/mynaui/shield';
	import TrashIcon from '@iconify-svelte/mynaui/trash';

	type IconName =
		| 'arrow-left'
		| 'check'
		| 'edit'
		| 'globe'
		| 'plus'
		| 'refresh'
		| 'route'
		| 'server'
		| 'shield'
		| 'trash'
		| 'warning';

	const icons = {
		'arrow-left': ArrowLeftIcon,
		check: CheckIcon,
		edit: EditIcon,
		globe: GlobeIcon,
		plus: PlusIcon,
		refresh: RefreshIcon,
		route: GitBranchIcon,
		server: ServersIcon,
		shield: ShieldIcon,
		trash: TrashIcon,
		warning: DangerTriangleIcon
	};

	let {
		name,
		size = 20,
		className = ''
	}: { name: IconName; size?: number; className?: string } = $props();

	let Icon = $derived(icons[name]);
	let dimension = $derived(String(size));
</script>

<Icon width={dimension} height={dimension} class={className} aria-hidden="true" />
