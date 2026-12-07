UPDATE scenarios
SET definition = definition - 'scene_npcs'
WHERE id = 'aspen-ford' AND version BETWEEN 1 AND 5;
