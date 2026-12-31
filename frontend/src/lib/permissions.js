export const PERMISSIONS = {
	PRODUCTS_MANAGE: 'products_manage',
	COSTS_VIEW: 'costs_view',
	CATEGORIES_MANAGE: 'categories_manage',
	ORDERS_MANAGE: 'orders_manage',
	CRM_MANAGE: 'crm_manage',
	DESIGN_MANAGE: 'design_manage',
	ANALYTICS_VIEW: 'analytics_view',
	USERS_MANAGE: 'users_manage',
	HOMESHARE_MANAGE: 'homeshare_manage'
};

export const PERMISSIONS_LIST = [
	{
		id: PERMISSIONS.PRODUCTS_MANAGE,
		label: '📦 База товарів, Склад та QR/Штрих-коди',
		desc: 'Додавання, редагування, сканування штрих/QR-кодів, залишки та обмін з Excel'
	},
	{
		id: PERMISSIONS.COSTS_VIEW,
		label: '🔒 Внутрішня собівартість, закупка та чистий прибуток',
		desc: 'Доступ до закритих полів закупки, перевезення, ремонту та маржі'
	},
	{
		id: PERMISSIONS.CATEGORIES_MANAGE,
		label: '🗂️ Категорії та підкатегорії',
		desc: 'Створення, перейменування та видалення категорій магазину'
	},
	{
		id: PERMISSIONS.ORDERS_MANAGE,
		label: '🛒 Управління замовленнями',
		desc: 'Обробка замовлень, статуси, ТТН та перегляд історії покупок клієнта'
	},
	{
		id: PERMISSIONS.CRM_MANAGE,
		label: '👥 База покупців (CRM)',
		desc: 'Профілі клієнтів, нотатки менеджера, аналітика LTV та експорт CRM'
	},
	{
		id: PERMISSIONS.DESIGN_MANAGE,
		label: '🎨 Дизайн та Головна сторінка',
		desc: 'Редагування текстів, контактів, шрифтів, кольорів та фону сайту'
	},
	{
		id: PERMISSIONS.ANALYTICS_VIEW,
		label: '📊 Статистика та Прибуток',
		desc: 'Фінансові звіти за періодами, графіки виторгу та лідери продажів'
	},
	{
		id: PERMISSIONS.USERS_MANAGE,
		label: '🛡️ Користувачі, права доступу та Бекап/Відновлення БД',
		desc: 'Керування адміністраторами/працівниками та резервними копіями PostgreSQL'
	},
	{
		id: PERMISSIONS.HOMESHARE_MANAGE,
		label: '📂 Домашня папка (файли та фільми звідусіль)',
		desc: 'Читання, перегляд відео та запис великих файлів у спільну Домашню папку на сервері'
	}
];

export const ROLE_PRESETS = [
	{
		roleLabel: 'Адміністратор',
		buttonLabel: '👑 Повний Адмін (усі права)',
		permissions: PERMISSIONS_LIST.map((p) => p.id)
	},
	{
		roleLabel: 'Менеджер продажів',
		buttonLabel: '🛒 Менеджер продажів (Замовлення + CRM)',
		permissions: [PERMISSIONS.ORDERS_MANAGE, PERMISSIONS.CRM_MANAGE]
	},
	{
		roleLabel: 'Комірник / Склад',
		buttonLabel: '📦 Комірник (Склад + Сканер без собівартості)',
		permissions: [PERMISSIONS.PRODUCTS_MANAGE, PERMISSIONS.CATEGORIES_MANAGE]
	},
	{
		roleLabel: 'Старший менеджер',
		buttonLabel: '💼 Старший менеджер (Склад + Собівартість + Замовлення + CRM)',
		permissions: [
			PERMISSIONS.PRODUCTS_MANAGE,
			PERMISSIONS.COSTS_VIEW,
			PERMISSIONS.CATEGORIES_MANAGE,
			PERMISSIONS.ORDERS_MANAGE,
			PERMISSIONS.CRM_MANAGE
		]
	},
	{
		roleLabel: 'Контент-менеджер',
		buttonLabel: '🎨 Контент-менеджер (Товари + Категорії + Дизайн)',
		permissions: [
			PERMISSIONS.PRODUCTS_MANAGE,
			PERMISSIONS.CATEGORIES_MANAGE,
			PERMISSIONS.DESIGN_MANAGE
		]
	}
];

export function hasPerm(user, perm) {
	if (!user || !Array.isArray(user.permissions)) return false;
	return user.permissions.includes(perm);
}

export function canAccessHomeShare(user) {
	return hasPerm(user, PERMISSIONS.USERS_MANAGE) || hasPerm(user, PERMISSIONS.HOMESHARE_MANAGE);
}
