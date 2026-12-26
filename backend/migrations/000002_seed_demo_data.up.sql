INSERT INTO site_design (
    id, hero_badge, hero_title, hero_subtitle, company_about, catalog_title,
    contact_phone, contact_email, contact_address, font_family, base_font_size,
    hero_title_scale, hero_bg_image, hero_overlay_opacity, accent_theme, store_bg_theme
) VALUES (
    1,
    'Прямі поставки з Великої Британії та ЄС • Склад в Україні',
    'Професійна IT-техніка, сервери та побутові прилади з Британії і Європи',
    'Компанія «БРЕКЗІТ ТРЕЙД» — прямі поставки вживаної (пост-лізингової) та нової техніки з Великої Британії та Європи (Dell, ThinkPad, HP, Cisco, MikroTik, DeLonghi, Dyson). Кожен пристрій проходить інженерний стрес-тест і отримує Паспорт тестування та гарантію.',
    '«БРЕКЗІТ ТРЕЙД» спеціалізується на прямому імпорті пост-лізингового парку IT-обладнання великих британських та європейських компаній, а також продажу нового мережевого устаткування. У нашому сервісному центрі кожен ноутбук, сервер, PoE-комутатор чи кавомашина проходить повну діагностику, чистку та тестування під навантаженням.',
    'Каталог обладнання та техніки',
    '+38 (067) 555-24-80',
    'sales@brexitrade.ua',
    'Україна, м. Львів / Київська кільцева, логістичний хаб «БРЕКЗІТ ТРЕЙД»',
    'Inter',
    '16',
    'normal',
    'https://images.unsplash.com/photo-1558494949-ef010cbdcc31?auto=format&fit=crop&w=1600&q=80',
    0.84,
    'emerald',
    'slate'
) ON CONFLICT (id) DO NOTHING;

INSERT INTO categories (id, name, icon, subcategories, sort_order) VALUES
    ('cat-laptops', 'Ноутбуки', 'laptop', '["Бізнес-ноутбуки", "Робочі станції та ультрабуки"]'::jsonb, 1),
    ('cat-pc', 'Комп''ютери', 'monitor', '["Міні-ПК Micro/Tiny", "Системні блоки SFF/Tower"]'::jsonb, 2),
    ('cat-servers', 'Сервери', 'server', '["Стоєчні сервери 1U/2U", "Серверні комплектуючі"]'::jsonb, 3),
    ('cat-network', 'Мережеве обладнання', 'network', '["Керовані свічі PoE+", "Маршрутизатори"]'::jsonb, 4),
    ('cat-appliances', 'Побутова техніка', 'coffee', '["Кавомашини", "Техніка для дому"]'::jsonb, 5)
ON CONFLICT (id) DO NOTHING;

INSERT INTO products (
    id, sku, name, category_id, subcategory, condition, price, discount_percent, wholesale_price,
    purchase_price, shipping_cost, repair_cost, expense_note, stock, short_specs, description,
    images, testing_passport, upgrades, sort_order, created_at
) VALUES
(
    'prod-bt-lap-001',
    'BT-LAP-001',
    'Ноутбук Dell Latitude 5520 15.6" FHD IPS (i5-1145G7 / 16GB / 256GB NVMe)',
    'cat-laptops',
    'Бізнес-ноутбуки',
    'Вживаний',
    16200, 5, 14100,
    9900, 750, 450,
    'Чистка системи охолодження, термопаста MX-6, тест батареї',
    14,
    'Intel Core i5-1145G7 (4.4 ГГц) • 16 ГБ DDR4 • 256 ГБ NVMe SSD • 15.6" FullHD IPS + NumPad • Thunderbolt 4 • Win 11 Pro',
    'Корпоративний 15.6-дюймовий бізнес-ноутбук із повнорозмірною цифровою клавіатурою з пост-лізингу фінансового сектору Лондона. Яскрава IPS-матриця без засвітів, зарядка USB Type-C / Thunderbolt 4.',
    '["https://images.unsplash.com/photo-1588872657578-7efd1f1555ed?auto=format&fit=crop&w=900&q=80", "https://images.unsplash.com/photo-1496181133206-80ce9b88a853?auto=format&fit=crop&w=900&q=80"]'::jsonb,
    '["Залишок батареї 89% (оригінал Dell)", "S.M.A.R.T. диска OK (100%)", "Стрес-тест FurMark/AIDA64 OK", "Гарантія 6 міс."]'::jsonb,
    '[{"id":"upg-ram16","label":"+16 ГБ ОЗП (разом 32 ГБ DDR4)","price":1100},{"id":"upg-ssd1tb","label":"Замінити SSD на 1 ТБ NVMe","price":1650},{"id":"upg-laser","label":"Лазерне гравіювання української клавіатури","price":300},{"id":"upg-ukeu","label":"Додати перехідник/кабель UK → EU","price":150}]'::jsonb,
    1,
    NOW() - INTERVAL '8 days'
),
(
    'prod-bt-lap-002',
    'BT-LAP-002',
    'Ноутбук Lenovo ThinkPad T14 Gen 2 (Ryzen 5 PRO 5650U / 16GB / 512GB SSD)',
    'cat-laptops',
    'Бізнес-ноутбуки',
    'Вживаний',
    18500, 0, 16600,
    12100, 800, 400,
    'Повна діагностика Lenovo Vantage, профілактика кулера',
    11,
    'AMD Ryzen 5 PRO 5650U (6 ядер / 12 потоків) • 16 ГБ DDR4 • 512 ГБ PCIe NVMe • 14" FHD IPS • MIL-STD-810H',
    'Легендарна бізнес-серія ThinkPad T14 Gen 2 із Великої Британії. 6-ядерний процесор Ryzen PRO забезпечує миттєву роботу віртуальних машин, Docker, BAS та офісних програм.',
    '["https://images.unsplash.com/photo-1517336714731-489689fd1ca8?auto=format&fit=crop&w=900&q=80", "https://images.unsplash.com/photo-1525547719571-a2d4ac8945e2?auto=format&fit=crop&w=900&q=80"]'::jsonb,
    '["Залишок батареї 92% (до 7 год)", "S.M.A.R.T. диска OK (99%)", "IPS матриця Клас A+ без засвітів", "Гарантія 6 міс."]'::jsonb,
    '[{"id":"upg-tp-ram16","label":"+16 ГБ ОЗП (разом 32 ГБ DDR4)","price":1100},{"id":"upg-tp-ssd1tb","label":"Замінити SSD на 1 ТБ NVMe","price":1650},{"id":"upg-tp-laser","label":"Лазерне гравіювання української клавіатури","price":300},{"id":"upg-tp-ukeu","label":"Додати перехідник/кабель UK → EU","price":150}]'::jsonb,
    2,
    NOW() - INTERVAL '7 days'
),
(
    'prod-bt-pc-003',
    'BT-PC-003',
    'Міні-ПК HP EliteDesk 800 G6 Mini (Core i5-10500T / 16GB / 256GB NVMe)',
    'cat-pc',
    'Міні-ПК Micro/Tiny',
    'Вживаний',
    11800, 0, 10400,
    7300, 550, 250,
    'Чистка радіатора, оновлення BIOS, оригінальний БЖ HP 65W',
    16,
    'Intel Core i5-10500T (6 ядер / 12 потоків) • 16 ГБ DDR4 • 256 ГБ NVMe • 2x DisplayPort + USB-C • Win 11 Pro',
    'Надкомпактний корпоративний Міні-ПК об’ємом лише 1 літр із пост-лізингу Британії. Кріпиться позаду монітора VESA, споживає мінімум електроенергії та працює абсолютно безшумно.',
    '["https://images.unsplash.com/photo-1587202372775-e229f172b9d7?auto=format&fit=crop&w=900&q=80", "https://images.unsplash.com/photo-1593640408182-31c70c8268f5?auto=format&fit=crop&w=900&q=80"]'::jsonb,
    '["S.M.A.R.T. диска NVMe OK", "Стрес-тест CPU/RAM 4 год OK", "Ліцензія Windows 11 Pro у BIOS", "Гарантія 6 міс."]'::jsonb,
    '[{"id":"upg-hp-ram16","label":"+16 ГБ ОЗП (разом 32 ГБ DDR4)","price":1100},{"id":"upg-hp-ssd1tb","label":"Замінити SSD на 1 ТБ NVMe","price":1650},{"id":"upg-hp-wifi","label":"Внутрішній модуль Wi-Fi 6 + антени","price":600},{"id":"upg-hp-ukeu","label":"Додати перехідник/кабель UK → EU","price":150}]'::jsonb,
    3,
    NOW() - INTERVAL '6 days'
),
(
    'prod-bt-srv-004',
    'BT-SRV-004',
    'Сервер Dell PowerEdge R640 1U (2x Xeon Gold 6138 / 64GB ECC / 2x 480GB Enterprise SSD)',
    'cat-servers',
    'Стоєчні сервери 1U/2U',
    'Вживаний',
    49500, 6, 43200,
    31800, 2400, 900,
    'Оновлення iDRAC9 Enterprise, тест PERC H730P та обох PSU 750W',
    5,
    '2x Intel Xeon Gold 6138 (40 ядер / 80 потоків) • 64 ГБ DDR4 ECC Reg • 2x 480 ГБ Enterprise SSD • PERC H730P • iDRAC9 Ent • 2x 750W',
    'Високопродуктивний 1U стоєчний сервер Dell PowerEdge R640 із європейського дата-центру Tier-3. Готовий до високих навантажень Proxmox, VMware ESXi, 1C/BAS, SQL та термінальних серверів.',
    '["https://images.unsplash.com/photo-1558494949-ef010cbdcc31?auto=format&fit=crop&w=900&q=80", "https://images.unsplash.com/photo-1597852074816-d933c7d2b988?auto=format&fit=crop&w=900&q=80"]'::jsonb,
    '["iDRAC9 Enterprise Health: 100% OK", "S.M.A.R.T. Enterprise SSD: 98% OK", "2x Блоки живлення 750W Platinum перевірені", "Гарантія 12 міс."]'::jsonb,
    '[{"id":"upg-r640-ram64","label":"+64 ГБ DDR4 ECC Reg (разом 128 ГБ)","price":3200},{"id":"upg-r640-ssd","label":"Додати 2x 960 ГБ Enterprise SSD у кошиках","price":6400},{"id":"upg-r640-rails","label":"Комплект рейок Dell ReadyRails 1U","price":2400},{"id":"upg-r640-cables","label":"2x Кабелі живлення C13 UK → EU","price":300}]'::jsonb,
    4,
    NOW() - INTERVAL '5 days'
),
(
    'prod-bt-net-005',
    'BT-NET-005',
    'Керований PoE+ свіч Cisco Catalyst WS-C2960X-48FPS-L (48 портів PoE+ 740W, 4x 10G SFP+)',
    'cat-network',
    'Керовані свічі PoE+',
    'Вживаний',
    12900, 0, 11200,
    7400, 850, 300,
    'Тест усіх 48 портів PoE+ навантажувачем, чистка турбін',
    18,
    '48x Gigabit Ethernet PoE+ (бюджет 740 Вт) • 4x 10G SFP+ аплинки • L2/L3 Static • Вуха в стійку 19"',
    'Надійний корпоративний комутатор Cisco Catalyst 2960-X із повним бюджетом живлення PoE+ 740 Вт. Бестселер для систем відеоспостереження, Wi-Fi 6 точок доступу та офісних мереж.',
    '["https://images.unsplash.com/photo-1544197150-b99a580bb7a8?auto=format&fit=crop&w=900&q=80", "https://images.unsplash.com/photo-1606904825846-647eb07f5be2?auto=format&fit=crop&w=900&q=80"]'::jsonb,
    '["Всі 48 портів PoE+ перевірені під навантаженням", "Всі 4 порти 10G SFP+ протестовані", "Скинутий до заводських налаштувань IOS", "Гарантія 6 міс."]'::jsonb,
    '[{"id":"upg-c2960-sfp","label":"Додати 2x оптичні модулі SFP+ 10G LC","price":950},{"id":"upg-c2960-con","label":"Консольний кабель USB — RJ45 Cisco","price":350},{"id":"upg-c2960-eu","label":"Додати перехідник/кабель UK → EU","price":150}]'::jsonb,
    5,
    NOW() - INTERVAL '4 days'
),
(
    'prod-bt-net-006',
    'BT-NET-006',
    'Маршрутизатор MikroTik RB5009UG+S+IN (7x 1G, 1x 2.5G, 1x 10G SFP+, новий)',
    'cat-network',
    'Маршрутизатори',
    'Новий',
    9400, 0, 8650,
    7250, 200, 0,
    'Нова офіційна поставка з ЄС, заводські пломби',
    20,
    'Новий • 4-ядерний ARM 1.4 ГГц • 1 ГБ RAM • Порт 2.5G Ethernet + 10G SFP+ + 7x Gigabit • RouterOS v7 L5',
    'Надпотужний новий маршрутизатор MikroTik RB5009UG+S+IN у металевому корпусі для середніх та великих офісів, балансування декількох інтернет-провайдерів, WireGuard та IPSec VPN.',
    '["https://images.unsplash.com/photo-1606904825846-647eb07f5be2?auto=format&fit=crop&w=900&q=80"]'::jsonb,
    '["Новий у заводському пакуванні", "Офіційна ліцензія RouterOS Level 5", "Гарантія 12 міс."]'::jsonb,
    '[{"id":"upg-rb5009-dac","label":"Кабель прямого підключення SFP+ 10G DAC (1м)","price":750},{"id":"upg-rb5009-rack","label":"Комплект кріплення в стійку 19\" RB5009-RM","price":650}]'::jsonb,
    6,
    NOW() - INTERVAL '3 days'
),
(
    'prod-bt-app-007',
    'BT-APP-007',
    'Кавомашина DeLonghi Magnifica S ECAM 22.110.B (Оригінал з Британії)',
    'cat-appliances',
    'Кавомашини',
    'Вживаний',
    9600, 10, 7950,
    5400, 650, 550,
    'Нові силіконові ущільнювачі O-Ring, декальцинація, змащення заварювального блоку',
    8,
    'Зернова та мелена кава • Тиск помпи 15 Бар • Жорнова кавомолка на 13 ступенів • Капучинатор • Ринок UK',
    'Автоматична зернова кавомашина DeLonghi Magnifica S із Великої Британії після повного сервісного ТО у нашій майстерні: проведено декальцинацію та замінено ущільнювачі.',
    '["https://images.unsplash.com/photo-1517668808822-9ebb02f2a0e6?auto=format&fit=crop&w=900&q=80", "https://images.unsplash.com/photo-1495474472287-4d71bcdd2085?auto=format&fit=crop&w=900&q=80"]'::jsonb,
    '["Тиск помпи ULKA 15 Бар: OK", "Заварювальний блок обслужений (нові O-Ring)", "Повна декальцинація проведена", "Гарантія 6 міс."]'::jsonb,
    '[{"id":"upg-del-ukeu","label":"Додати перехідник/кабель UK → EU (16A із заземленням)","price":150},{"id":"upg-del-desc","label":"Фірмовий засіб DeLonghi EcoDecalk 500 мл","price":420},{"id":"upg-del-beans","label":"Кава в зернах 1 кг (100% Арабіка свіжого обсмаження)","price":580}]'::jsonb,
    7,
    NOW() - INTERVAL '2 days'
),
(
    'prod-bt-app-008',
    'BT-APP-008',
    'Бездротовий пилосос Dyson V11 Absolute Extra (Оригінал з UK)',
    'cat-appliances',
    'Техніка для дому',
    'Вживаний',
    12500, 0, 11100,
    7850, 600, 450,
    'Встановлено новий HEPA-фільтр, ультразвукова чистка циклона',
    6,
    'Двигун Dyson Hyperdymium • Розумний LCD-екран • До 60 хв роботи • Електрощітка High Torque + Fluffy',
    'Оригінальний акумуляторний пилосос Dyson V11 Absolute Extra з Великої Британії у багатій комплектації. Повністю вичищений циклонний модуль, новий HEPA-фільтр та перевірена батарея.',
    '["https://images.unsplash.com/photo-1558317374-067fb5f30001?auto=format&fit=crop&w=900&q=80"]'::jsonb,
    '["Залишок батареї 91% (оригінал Dyson)", "Новий миючий HEPA-фільтр встановлено", "Турбощітка High Torque перевірена", "Гарантія 6 міс."]'::jsonb,
    '[{"id":"upg-dys-ukeu","label":"Додати перехідник/кабель UK → EU для зарядного блоку","price":150},{"id":"upg-dys-hepa","label":"Додатковий запасний HEPA-фільтр Dyson V11","price":480}]'::jsonb,
    8,
    NOW() - INTERVAL '1 day'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO customers (id, full_name, phone, preferred_delivery, preferred_payment, notes) VALUES
(
    'cust-kovalenko',
    'Коваленко Сергій Володимирович',
    '+380674512288',
    'Нова Пошта (м. Львів, Відділення №12)',
    'По банківському переказу',
    'Ключовий B2B клієнт (керівник ІТ-відділу у Львові). Регулярно замовляє партії ноутбуків з апгрейдом RAM/гравіюванням та мережеве обладнання Cisco за безготівковим рахунком.'
),
(
    'cust-melnyk',
    'Мельник Ірина Василівна',
    '+380503347791',
    'Нова Пошта (м. Київ, Відділення №45)',
    'Післяплата',
    'Постійна роздрібна клієнтка з Києва. Купувала кавомашину DeLonghi та ноутбук Dell із SSD 1 ТБ, тепер замовила Dyson V11 на подарунок.'
),
(
    'cust-bondarenko',
    'Бондаренко Олександр Петрович',
    '+380938126504',
    'Укрпошта (м. Дніпро, 49000)',
    'По банківському переказу',
    'Системний адміністратор виробничого підприємства (м. Дніпро). Цікавиться також додатковими дисками Enterprise SSD до сервера Dell R640.'
),
(
    'cust-savchuk',
    'Савчук Андрій Миколайович',
    '+380976041129',
    'Нова Пошта (м. Хмельницький, Відділення №4)',
    'Післяплата',
    'Інтегратор локальних мереж у Хмельницькому. Брав пару нових маршрутизаторів MikroTik RB5009 з вухами у стійку.'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO orders (
    id, created_at, status, customer_name, customer_phone, delivery_method,
    delivery_details, payment_method, comment, ttn_and_note, total_amount, total_cost, total_profit
) VALUES
(
    'ORD-2026-1048',
    NOW() - INTERVAL '25 minutes',
    'Нове',
    'Коваленко Сергій Володимирович',
    '+380674512288',
    'Нова Пошта',
    'м. Львів, Відділення №12',
    'По банківському переказу',
    'Виставити рахунок IBAN на ФОП, потрібна швидка відправка для нових розробників',
    'Очікує оплати рахунку №48-БТ',
    48063, 36030, 12033
),
(
    'ORD-2026-1047',
    NOW() - INTERVAL '2 hours',
    'В обробці',
    'Мельник Ірина Василівна',
    '+380503347791',
    'Нова Пошта',
    'м. Київ, Відділення №45',
    'Післяплата',
    'Замовляю тепер пилосос Dyson на подарунок батькам, минулого разу кавомашина і ноутбук прийшли супер!',
    'Готується до пакування на вечірній рейс НП',
    12650, 8998, 3652
),
(
    'ORD-2026-1042',
    NOW() - INTERVAL '3 days',
    'Відправлено',
    'Бондаренко Олександр Петрович',
    '+380938126504',
    'Укрпошта',
    'м. Дніпро, індекс 49000, відділення Центральне',
    'По банківському переказу',
    'Упакувати сервер у додатковий деревʼяний каркас',
    'ТТН Укрпошта: 0500349182741',
    49230, 36855, 12375
),
(
    'ORD-2026-1035',
    NOW() - INTERVAL '7 days',
    'Виконано',
    'Савчук Андрій Миколайович',
    '+380976041129',
    'Нова Пошта',
    'м. Хмельницький, Відділення №4',
    'Післяплата',
    '',
    'ТТН НП: 20450918273645 — Отримано клієнтом',
    20100, 15746, 4354
),
(
    'ORD-2026-1029',
    NOW() - INTERVAL '12 days',
    'Виконано',
    'Коваленко Сергій Володимирович',
    '+380674512288',
    'Нова Пошта',
    'м. Львів, Відділення №12',
    'По банківському переказу',
    'Комплектація мережевого вузла та 2 робочих місць',
    'ТТН НП: 20450899112233 — Оплачено по безналу',
    37900, 25661, 12239
),
(
    'ORD-2026-1018',
    NOW() - INTERVAL '21 days',
    'Виконано',
    'Мельник Ірина Василівна',
    '+380503347791',
    'Нова Пошта',
    'м. Київ, Відділення №45',
    'Післяплата',
    'Перевірте, будь ласка, гравіювання клавіатури та покладіть перехідник на кавомашину',
    'ТТН НП: 20450877441100 — Виконано успішно',
    26130, 19066, 7064
),
(
    'ORD-2026-1007',
    NOW() - INTERVAL '34 days',
    'Виконано',
    'Коваленко Сергій Володимирович',
    '+380674512288',
    'Нова Пошта',
    'м. Львів, Відділення №12',
    'По банківському переказу',
    'Оптове замовлення 5 ноутбуків ThinkPad для відділу QA',
    'ТТН НП: 20450844129001 — Постійний B2B партнер',
    83750, 66990, 16760
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO order_items (
    order_id, product_id, sku, name, qty, tier_label, unit_price_with_upgrades,
    unit_purchase_price, unit_shipping_cost, unit_repair_cost, unit_upgrades_cost, unit_cost, selected_upgrades
) VALUES
(
    'ORD-2026-1048', 'prod-bt-lap-001', 'BT-LAP-001',
    'Ноутбук Dell Latitude 5520 15.6" FHD IPS (i5-1145G7 / 16GB / 256GB NVMe)',
    3, 'Корпоративна знижка -5% (3–4 шт.)', 16021,
    9900, 750, 450, 910, 12010,
    '[{"label":"+16 ГБ ОЗП (разом 32 ГБ DDR4)","price":1100},{"label":"Лазерне гравіювання української клавіатури","price":300}]'::jsonb
),
(
    'ORD-2026-1047', 'prod-bt-app-008', 'BT-APP-008',
    'Бездротовий пилосос Dyson V11 Absolute Extra (Оригінал з UK)',
    1, 'Стандартна ціна (1–2 шт.)', 12650,
    7850, 600, 450, 98, 8998,
    '[{"label":"Додати перехідник/кабель UK → EU для зарядного блоку","price":150}]'::jsonb
),
(
    'ORD-2026-1042', 'prod-bt-srv-004', 'BT-SRV-004',
    'Сервер Dell PowerEdge R640 1U (2x Xeon Gold 6138 / 64GB ECC / 2x 480GB Enterprise SSD)',
    1, 'Акція -6%', 49230,
    31800, 2400, 900, 1755, 36855,
    '[{"label":"Комплект рейок Dell ReadyRails 1U","price":2400},{"label":"2x Кабелі живлення C13 UK → EU","price":300}]'::jsonb
),
(
    'ORD-2026-1035', 'prod-bt-net-006', 'BT-NET-006',
    'Маршрутизатор MikroTik RB5009UG+S+IN (7x 1G, 1x 2.5G, 1x 10G SFP+, новий)',
    2, 'Стандартна ціна (1–2 шт.)', 10050,
    7250, 200, 0, 423, 7873,
    '[{"label":"Комплект кріплення в стійку 19\" RB5009-RM","price":650}]'::jsonb
),
(
    'ORD-2026-1029', 'prod-bt-net-005', 'BT-NET-005',
    'Керований PoE+ свіч Cisco Catalyst WS-C2960X-48FPS-L (48 портів PoE+ 740W)',
    1, 'Стандартна ціна (1–2 шт.)', 14000,
    7400, 850, 300, 715, 9265,
    '[{"label":"Додати 2x оптичні модулі SFP+ 10G LC","price":950},{"label":"Додати перехідник/кабель UK → EU","price":150}]'::jsonb
),
(
    'ORD-2026-1029', 'prod-bt-pc-003', 'BT-PC-003',
    'Міні-ПК HP EliteDesk 800 G6 Mini (Core i5-10500T / 16GB / 256GB NVMe)',
    2, 'Стандартна ціна (1–2 шт.)', 11950,
    7300, 550, 250, 98, 8198,
    '[{"label":"Додати перехідник/кабель UK → EU","price":150}]'::jsonb
),
(
    'ORD-2026-1018', 'prod-bt-app-007', 'BT-APP-007',
    'Кавомашина DeLonghi Magnifica S ECAM 22.110.B (Оригінал з Британії)',
    1, 'Акція -10%', 8790,
    5400, 650, 550, 98, 6698,
    '[{"label":"Додати перехідник/кабель UK → EU (16A із заземленням)","price":150}]'::jsonb
),
(
    'ORD-2026-1018', 'prod-bt-lap-001', 'BT-LAP-001',
    'Ноутбук Dell Latitude 5520 15.6" FHD IPS (i5-1145G7 / 16GB / 256GB NVMe)',
    1, 'Акція -5%', 17340,
    9900, 750, 450, 1268, 12368,
    '[{"label":"Замінити SSD на 1 ТБ NVMe","price":1650},{"label":"Лазерне гравіювання української клавіатури","price":300}]'::jsonb
),
(
    'ORD-2026-1007', 'prod-bt-lap-002', 'BT-LAP-002',
    'Ноутбук Lenovo ThinkPad T14 Gen 2 (Ryzen 5 PRO 5650U / 16GB / 512GB SSD)',
    5, 'Оптова ціна B2B (від 5 шт.)', 16750,
    12100, 800, 400, 98, 13398,
    '[{"label":"Додати перехідник/кабель UK → EU","price":150}]'::jsonb
);
