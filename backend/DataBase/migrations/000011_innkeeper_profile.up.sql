WITH preset AS (
    SELECT $innkeeper$
    {"role":"innkeeper","combat_profile":"commoner","equipment":["common_clothes"]}
    $innkeeper$::jsonb AS settings
)
UPDATE scenarios s
SET definition = jsonb_set(s.definition, '{scene_npcs,tavern}', (
    SELECT jsonb_agg(
        CASE WHEN npc->>'id' = 'innkeeper'
             THEN (npc - 'hp' - 'armor_class') || preset.settings
             ELSE npc END
        ORDER BY position)
    FROM jsonb_array_elements(s.definition #> '{scene_npcs,tavern}') WITH ORDINALITY AS slot(npc, position)
), false)
FROM preset
WHERE s.id = 'aspen-ford' AND s.version BETWEEN 1 AND 5
  AND jsonb_typeof(s.definition #> '{scene_npcs,tavern}') = 'array';
