ALTER TABLE site_design
    ADD COLUMN IF NOT EXISTS contact_phones JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS foster_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS foster_nav_label TEXT NOT NULL DEFAULT 'Foster UK',
    ADD COLUMN IF NOT EXISTS foster_badge TEXT NOT NULL DEFAULT 'FOSTER REFRIGERATOR • MADE IN BRITAIN (KING''S LYNN, UK)',
    ADD COLUMN IF NOT EXISTS foster_title TEXT NOT NULL DEFAULT 'Промислові холодильники та морозильні шафи FOSTER',
    ADD COLUMN IF NOT EXISTS foster_subtitle TEXT NOT NULL DEFAULT 'Прямий імпорт професійного холодильного обладнання Foster EcoPro G2 з Великої Британії для ресторанів, супермаркетів, пекарень, dark kitchen та харчових виробництв. Харчова нержавіюча сталь AISI 304, стандарт Gastronorm GN 2/1 та GN 1/1, екологічний холодоагент R290 та робота в гарячих цехах до +43°C.',
    ADD COLUMN IF NOT EXISTS foster_button_text TEXT NOT NULL DEFAULT 'Відкрити всі моделі Foster у каталозі',
    ADD COLUMN IF NOT EXISTS foster_features JSONB NOT NULL DEFAULT '[{"title":"+1°C / -21°C","desc":"Середньотемпературні та морозильні шафи EcoPro G2"},{"title":"AISI 304","desc":"Харчова нержавіюча сталь та стандарт GN 2/1 і GN 1/1"},{"title":"24 год тест","desc":"Перевірка тиску R290, відтайки та нові ущільнювачі дверей"},{"title":"Опт HoReCa","desc":"Спецціни від 3 та 5 одиниць для мереж і ресторанів"}]'::jsonb;

UPDATE site_design
SET contact_phones = jsonb_build_array(jsonb_build_object('phone', contact_phone, 'label', ''))
WHERE jsonb_array_length(contact_phones) = 0
  AND TRIM(contact_phone) <> '';
