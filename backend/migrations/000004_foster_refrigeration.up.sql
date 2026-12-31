INSERT INTO categories (id, name, icon, subcategories, sort_order) VALUES (
    'cat-foster',
    'Промислові холодильники Foster',
    'snowflake',
    '["Холодильні шафи Foster EcoPro", "Морозильні шафи Foster", "Холодильні столи Гастронорм"]'::jsonb,
    6
) ON CONFLICT DO NOTHING;

INSERT INTO products (
    id, sku, barcode, qr_code, name, category_id, subcategory, condition,
    price, discount_percent, wholesale_price,
    purchase_price, shipping_cost, repair_cost, expense_note,
    stock, short_specs, description,
    images, testing_passport, upgrades, sort_order, created_at
)
SELECT
    v.id, v.sku, v.barcode, v.qr_code, v.name,
    COALESCE((SELECT id FROM categories WHERE id = 'cat-foster' OR LOWER(TRIM(name)) = LOWER('Промислові холодильники Foster') LIMIT 1), 'cat-appliances'),
    v.subcategory, v.condition,
    v.price, v.discount_percent, v.wholesale_price,
    v.purchase_price, v.shipping_cost, v.repair_cost, v.expense_note,
    v.stock, v.short_specs, v.description,
    v.images, v.testing_passport, v.upgrades, v.sort_order, v.created_at
FROM (
    VALUES
    (
        'prod-bt-fst-001',
        'BT-FST-001',
        '5055898707001',
        'BT-QR-FOSTER-EP700H',
        'Промислова холодильна шафа Foster EcoPro G2 EP700H (600 л, +1°C…+4°C, AISI 304, UK)',
        'Холодильні шафи Foster EcoPro',
        'Вживаний',
        46800, 8, 38900,
        26500, 3800, 1400,
        'Пряма палетна поставка з King''s Lynn (UK), перевірка контуру R290, новий магнітний ущільнювач',
        6,
        'Foster UK (King''s Lynn) • Об''єм 600 л (GN 2/1) • Режим +1°C…+4°C • Холодоагент R290 • Нержавіюча сталь AISI 304 • Foster Touch',
        'Флагманська британська промислова холодильна шафа Foster EcoPro G2 EP700H стандарту Gastronorm 2/1 для ресторанів, супермаркетів, готелів та харчових виробництв. Виготовлена на заводі Foster Refrigerator (King''s Lynn, Велика Британія) з харчової нержавіючої сталі AISI 304, оснащена енергоощадним компресором на еко-фреоні R290 та системою примусової циркуляції повітря +AirDistribution.',
        '["https://images.unsplash.com/photo-1584568694244-14fbdf83bd30?auto=format&fit=crop&w=900&q=80", "https://images.unsplash.com/photo-1556911220-bff31c812dba?auto=format&fit=crop&w=900&q=80"]'::jsonb,
        '["Термотест 24 год під навантаженням (+1°C…+4°C): OK", "Тиск компресора та герметичність R290: 100% OK", "Новий магнітний ущільнювач дверей встановлено", "Гарантія 6 міс."]'::jsonb,
        '[{"id":"upg-fst-shelf2","label":"Додати 2 полиці GN 2/1 з нержавіючої сталі + направляючі","price":2400},{"id":"upg-fst-castors","label":"Комплект посилених промислових коліс із стопорами","price":1850},{"id":"upg-fst-ukeu","label":"Промисловий силовий кабель/перехідник UK → EU (16A із заземленням)","price":350}]'::jsonb,
        9,
        NOW() - INTERVAL '12 hours'
    ),
    (
        'prod-bt-fst-002',
        'BT-FST-002',
        '5055898707002',
        'BT-QR-FOSTER-EP700L',
        'Промислова морозильна шафа Foster EcoPro G2 EP700L (600 л, -18°C…-21°C, Нержавійка, UK)',
        'Морозильні шафи Foster',
        'Вживаний',
        52400, 5, 44800,
        30200, 3900, 1600,
        'Імпорт із мережі HoReCa Лондона, тест авторозморожування ТЕНами, чистка конденсатора',
        4,
        'Foster UK • Морозильна -18°C…-21°C • 600 л (GN 2/1) • Автоматичне розморожування • Ізоляція 80 мм • Кліматичний клас 5 (до +43°C)',
        'Низькотемпературна промислова морозильна шафа Foster EcoPro G2 EP700L із Великої Британії. Розрахована на безперервну роботу у гарячих кухонних цехах (кліматичний клас 5 — температура навколишнього середовища до +43°C). Посилена теплоізоляція 80 мм мінімізує споживання електроенергії.',
        '["https://images.unsplash.com/photo-1571175443880-49e1d25b2bc5?auto=format&fit=crop&w=900&q=80", "https://images.unsplash.com/photo-1584568694244-14fbdf83bd30?auto=format&fit=crop&w=900&q=80"]'::jsonb,
        '["Стабільний режим -21°C (тест у камері 24 год): OK", "Автоматична відтайка та підігрів контуру дверей: OK", "Компресор R290 перевірений під навантаженням", "Гарантія 6 міс."]'::jsonb,
        '[{"id":"upg-fstl-shelf2","label":"Додати 2 посилені полиці GN 2/1 з полімерним покриттям","price":2200},{"id":"upg-fstl-stab","label":"Реле захисту компресора від перепадів напруги 16A","price":1250},{"id":"upg-fstl-ukeu","label":"Промисловий силовий кабель/перехідник UK → EU (16A)","price":350}]'::jsonb,
        10,
        NOW() - INTERVAL '10 hours'
    ),
    (
        'prod-bt-fst-003',
        'BT-FST-003',
        '5055898714401',
        'BT-QR-FOSTER-EP1440H',
        'Дводверна промислова холодильна шафа Foster EcoPro G2 EP1440H (1350 л, +1°C…+4°C, HoReCa, UK)',
        'Холодильні шафи Foster EcoPro',
        'Вживаний',
        74900, 7, 63500,
        43500, 5800, 2100,
        'Великогабаритна доставка з Британії, повне сервісне ТО верхнього холодильного моноблока',
        3,
        'Foster UK • 2 двері • Об''єм 1350 л (6 полиць GN 2/1) • +1°C…+4°C • Повністю AISI 304 всередині та зовні • Замки дверей',
        'Великооб’ємна дводверна промислова холодильна шафа Foster EcoPro G2 EP1440H на 1350 літрів із пост-лізингу британського харчового рітейлу. Верхнє розташування агрегата захищає конденсатор від пилу та забезпечує максимальний корисний об’єм під гастроємності GN 2/1.',
        '["https://images.unsplash.com/photo-1556911220-bff31c812dba?auto=format&fit=crop&w=900&q=80", "https://images.unsplash.com/photo-1584568694244-14fbdf83bd30?auto=format&fit=crop&w=900&q=80"]'::jsonb,
        '["Холодопродуктивність на 1350 л (+2°C за 28 хв): OK", "Герметичність обох камер та ущільнювачів: OK", "Електронний контролер Foster +PureControl: OK", "Гарантія 12 міс."]'::jsonb,
        '[{"id":"upg-fst14-shelf","label":"Додатковий комплект 2 полиць GN 2/1 з кліпсами","price":2400},{"id":"upg-fst14-stab","label":"Промисловий стабілізатор напруги для холодильного агрегата","price":3400},{"id":"upg-fst14-ukeu","label":"Промисловий силовий кабель/перехідник UK → EU (16A)","price":350}]'::jsonb,
        11,
        NOW() - INTERVAL '8 hours'
    ),
    (
        'prod-bt-fst-004',
        'BT-FST-004',
        '5055898701204',
        'BT-QR-FOSTER-EP12H',
        'Промисловий холодильний стіл Foster EcoPro G2 EP1/2H (290 л, 2 секції GN 1/1, AISI 304, UK)',
        'Холодильні столи Гастронорм',
        'Вживаний',
        39500, 0, 34900,
        22800, 3100, 1100,
        'Полірування робочої стільниці AISI 304, перевірка вентилятора випарника та датчиків NTC',
        5,
        'Foster UK • Стіл-холодильник GN 1/1 (290 л) • +1°C…+4°C • Посилена стільниця 50 мм AISI 304 • Боковий касетний агрегат',
        'Професійний гастрономічний холодильний стіл Foster EcoPro G2 EP1/2H із робочою поверхнею з нержавіючої сталі AISI 304. Поєднує ергономічний робочий стіл кухаря та охолоджувану камеру під гастроємності GN 1/1 для ресторанів, піцерій, пекарень і dark kitchen.',
        '["https://images.unsplash.com/photo-1556910103-1c02745aae4d?auto=format&fit=crop&w=900&q=80", "https://images.unsplash.com/photo-1556911220-bff31c812dba?auto=format&fit=crop&w=900&q=80"]'::jsonb,
        '["Рівномірне охолодження обох секцій +1°C…+4°C: OK", "Стільниця AISI 304 без деформацій, ущільнювачі OK", "Енергоощадний компресор R290 перевірений", "Гарантія 6 міс."]'::jsonb,
        '[{"id":"upg-fstt-gn","label":"Набір гастроємностей GN 1/1 з нержавіючої сталі (4 шт. з кришками)","price":2600},{"id":"upg-fstt-cast","label":"Комплект роликових опор із фіксаторами","price":1650},{"id":"upg-fstt-ukeu","label":"Промисловий силовий кабель/перехідник UK → EU (16A)","price":350}]'::jsonb,
        12,
        NOW() - INTERVAL '6 hours'
    )
) AS v(
    id, sku, barcode, qr_code, name, subcategory, condition,
    price, discount_percent, wholesale_price,
    purchase_price, shipping_cost, repair_cost, expense_note,
    stock, short_specs, description,
    images, testing_passport, upgrades, sort_order, created_at
)
ON CONFLICT DO NOTHING;
