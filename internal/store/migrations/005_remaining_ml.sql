ALTER TABLE perfumes ADD COLUMN remaining_ml INTEGER CHECK (remaining_ml >= 0);
