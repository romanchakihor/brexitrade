<script>
	import { formatUAH } from '$lib/utils.js';

	let { report = null, loading = false, onClose, onFinalize } = $props();
</script>

{#if report}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) onClose?.();
		}}
		class="fixed inset-0 z-[60] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div
			class="bg-white rounded-3xl shadow-2xl w-full max-w-xl overflow-hidden border border-slate-200"
		>
			<div class="px-5 py-4 bg-slate-900 text-white flex items-center justify-between">
				<h3 class="font-extrabold text-sm">📂 Перевірка імпорту з Excel (.xlsx / .csv)</h3>
				<button
					type="button"
					onclick={() => onClose?.()}
					class="text-slate-400 hover:text-white font-bold"
				>
					✕
				</button>
			</div>

			<div class="p-5 space-y-4 text-xs">
				<div
					class="p-3.5 rounded-xl bg-slate-50 border border-slate-200 flex items-center justify-between"
				>
					<div>
						<div class="text-slate-500">Файл для імпорту:</div>
						<div class="font-extrabold text-sm text-slate-900">{report.fileName}</div>
					</div>
					<div class="text-right">
						<span class="px-2.5 py-1 rounded-lg bg-emerald-100 text-emerald-800 font-extrabold">
							Нових SKU: {report.newItems.length}
						</span>
						<span class="px-2.5 py-1 rounded-lg bg-amber-100 text-amber-900 font-extrabold ml-1">
							Дублікатів SKU: {report.duplicateItems.length}
						</span>
					</div>
				</div>

				{#if report.duplicateItems.length > 0}
					<div class="rounded-xl bg-amber-50 border-2 border-amber-300 p-4 space-y-2">
						<div class="font-extrabold text-amber-950 flex items-center gap-1.5">
							<span>
								⚠️ Виявлено вже існуючі Артикули (SKU) у базі ({report.duplicateItems.length} поз.):
							</span>
						</div>
						<ul class="max-h-36 overflow-y-auto space-y-1 text-[11px] text-amber-900 pr-1">
							{#each report.duplicateItems as d}
								<li>
									• <strong class="font-mono">{d.parsed.sku}</strong> — «{d.parsed.name}» (у базі: {formatUAH(
										d.existing.price
									)} → у файлі: {formatUAH(d.parsed.price)})
								</li>
							{/each}
						</ul>
						<p class="text-[11px] text-slate-600 pt-1">
							Оберіть, як обробити дублікати SKU під час імпорту:
						</p>
					</div>
				{:else}
					<div
						class="p-3.5 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-900 font-semibold"
					>
						✅ Конфліктів чи дублікатів SKU не виявлено! Всі {report.newItems.length} товарів готові
						до додавання в базу.
					</div>
				{/if}

				<div class="flex flex-wrap justify-end gap-2.5 pt-2 border-t border-slate-200">
					<button
						type="button"
						onclick={() => onClose?.()}
						class="px-4 py-2.5 rounded-xl bg-slate-100 hover:bg-slate-200 text-slate-700 font-bold"
					>
						Скасувати
					</button>
					{#if report.duplicateItems.length > 0}
						<button
							type="button"
							disabled={loading}
							onclick={() => onFinalize?.('skip')}
							class="px-4 py-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 disabled:opacity-60 text-white font-bold"
						>
							Пропустити дублікати (додати лише нові: {report.newItems.length})
						</button>
						<button
							type="button"
							disabled={loading}
							onclick={() => onFinalize?.('overwrite')}
							class="px-4 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-60 text-white font-extrabold"
						>
							Оновити існуючі ({report.duplicateItems.length}) + Додати нові ({report.newItems
								.length})
						</button>
					{:else}
						<button
							type="button"
							disabled={loading}
							onclick={() => onFinalize?.('skip')}
							class="px-5 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-60 text-white font-extrabold"
						>
							Імпортувати {report.newItems.length} товарів
						</button>
					{/if}
				</div>
			</div>
		</div>
	</div>
{/if}
