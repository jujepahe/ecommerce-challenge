ALTER TABLE products CREATE COLUMN
	category_id INTEGER REFERENCES categories(id) ON DELETE SET NULL;

ALTER TABLE products
	ADD CONSTRAINT fk_products_category
	FOREIGN KEY (category_id) REFERENCES categories(id);
