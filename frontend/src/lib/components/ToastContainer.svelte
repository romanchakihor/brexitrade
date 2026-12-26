<script>
	import { dismissToast, toasts } from '$lib/stores/toast.js';
</script>

<div
	class="fixed top-4 right-4 z-[100] flex flex-col gap-2 max-w-sm w-full pointer-events-none px-4 sm:px-0"
>
	{#each $toasts as t (t.id)}
		<div
			class="pointer-events-auto flex items-center gap-3 px-4 py-3 rounded-xl shadow-xl border text-xs font-semibold transition-all duration-300 {t.type ===
			'error'
				? 'bg-rose-600 text-white border-rose-500'
				: t.type === 'info'
					? 'bg-slate-900 text-white border-slate-700'
					: 'bg-emerald-600 text-white border-emerald-500'}"
		>
			<span class="flex-1 leading-snug">{t.message}</span>
			<button
				type="button"
				onclick={() => dismissToast(t.id)}
				class="opacity-80 hover:opacity-100 font-bold text-sm"
			>
				✕
			</button>
		</div>
	{/each}
</div>
