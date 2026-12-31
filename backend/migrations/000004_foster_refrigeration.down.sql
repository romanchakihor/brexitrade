DELETE FROM products WHERE id IN (
    'prod-bt-fst-001',
    'prod-bt-fst-002',
    'prod-bt-fst-003',
    'prod-bt-fst-004'
);

DELETE FROM categories
WHERE id = 'cat-foster'
  AND NOT EXISTS (SELECT 1 FROM products WHERE category_id = 'cat-foster');
