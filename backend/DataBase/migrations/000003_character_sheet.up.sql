BEGIN;

ALTER TABLE characters ADD COLUMN IF NOT EXISTS backstory TEXT NOT NULL DEFAULT '';
ALTER TABLE characters ALTER COLUMN starting_gear
    SET DEFAULT '{"inventory":[],"equipment":{}}'::jsonb;

WITH item_definitions(label, item_def_id, quantity, slot, part) AS (
    VALUES
        ('Чешуйчатый доспех', 'scale_mail', 1, 'body', 1),
        ('Копьё', 'spear', 1, 'main_hand', 1),
        ('Кожаный доспех', 'leather_armor', 1, 'body', 1),
        ('Длинный лук и колчан с 20 стрелами', 'longbow', 1, 'main_hand', 1),
        ('Длинный лук и колчан с 20 стрелами', 'quiver', 1, NULL, 2),
        ('Длинный лук и колчан с 20 стрелами', 'arrow', 20, NULL, 3),
        ('Короткий меч', 'shortsword', 1, NULL, 1),
        ('Обычная одежда', 'common_clothes', 1, 'body', 1),
        ('Боевой посох', 'quarterstaff', 1, 'main_hand', 1)
), legacy_items AS MATERIALIZED (
    SELECT c.id AS character_id, gen_random_uuid() AS instance_id, old.ordinality, defs.part,
           COALESCE(defs.item_def_id, 'legacy:' || old.label) AS item_def_id,
           COALESCE(defs.quantity, 1) AS quantity, defs.slot
    FROM characters AS c
    CROSS JOIN LATERAL jsonb_array_elements_text(
        CASE WHEN jsonb_typeof(c.starting_gear) = 'array' THEN c.starting_gear ELSE '[]'::jsonb END
    ) WITH ORDINALITY AS old(label, ordinality)
    LEFT JOIN item_definitions AS defs ON old.label = defs.label
    WHERE old.label IS NOT NULL
), normalized AS (
    SELECT character_id,
        jsonb_agg(jsonb_build_object('instance_id', instance_id, 'item_def_id', item_def_id, 'quantity', quantity)
                  ORDER BY ordinality, part) AS inventory,
        jsonb_object_agg(slot, instance_id ORDER BY ordinality, part) FILTER (WHERE slot IS NOT NULL) AS equipment
    FROM legacy_items GROUP BY character_id
)
UPDATE characters AS c
SET starting_gear = COALESCE(
    (SELECT jsonb_build_object('inventory', n.inventory, 'equipment', COALESCE(n.equipment, '{}'::jsonb))
     FROM normalized AS n WHERE n.character_id = c.id),
    '{"inventory":[],"equipment":{}}'::jsonb
)
WHERE jsonb_typeof(c.starting_gear) = 'array';

COMMIT;
