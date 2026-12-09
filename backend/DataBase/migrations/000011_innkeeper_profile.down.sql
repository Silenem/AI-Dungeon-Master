UPDATE scenarios s
SET definition = jsonb_set(s.definition, '{scene_npcs,tavern}', (
    SELECT jsonb_agg(
        CASE WHEN npc->>'id' = 'innkeeper'
             THEN (npc - 'role' - 'combat_profile' - 'equipment') || '{"hp":10,"armor_class":11}'::jsonb
             ELSE npc END
        ORDER BY position)
    FROM jsonb_array_elements(s.definition #> '{scene_npcs,tavern}') WITH ORDINALITY AS slot(npc, position)
), false)
WHERE s.id = 'aspen-ford' AND s.version BETWEEN 1 AND 5
  AND jsonb_typeof(s.definition #> '{scene_npcs,tavern}') = 'array';
