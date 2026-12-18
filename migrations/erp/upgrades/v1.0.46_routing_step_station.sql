-- v1.0.46: 工艺步骤工位定义——工具、投入产出、换料、默认去向与异常开关

ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS tool_names TEXT;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS input_product_id INTEGER;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS aux_product_id INTEGER;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS output_product_id INTEGER;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS byproduct_type TEXT;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS sku_change INTEGER NOT NULL DEFAULT 0;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS allow_return INTEGER NOT NULL DEFAULT 1;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS allow_scrap INTEGER NOT NULL DEFAULT 1;
ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS default_exit TEXT NOT NULL DEFAULT 'next';

INSERT INTO erp_schema_migration (version, description, checksum)
VALUES ('v1.0.46', 'routing step station io', '1895ddda51f6ca9eb9fa96851592ba43adb82f1509c6f43a14c82bba2148e4ab')
ON CONFLICT (version) DO NOTHING;
