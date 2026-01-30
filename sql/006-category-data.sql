-- Insert categories
INSERT INTO categories (code, name) VALUES
('CAT001', 'Clothing'),
('CAT002', 'Shoes'),
('CAT003', 'Accessories');

-- Insert categories for each product using product code to look up product_id

-- Product 1, 4 and 7 bellong to Clothing 
UPDATE products 
SET category_id = (SELECT id FROM categories WHERE code = 'CAT001')
WHERE code IN ('PROD001', 'PROD004', 'PROD007');

-- Product 2 and 6 bellong to Shoes
UPDATE products 
SET category_id = (SELECT id FROM categories WHERE code = 'CAT002')
WHERE code IN ('PROD002', 'PROD006');

-- Product 3, 5 and 8 bellong to Shoes
UPDATE products 
SET category_id = (SELECT id FROM categories WHERE code = 'CAT003')
WHERE code IN ('PROD003', 'PROD005', 'PROD008');
