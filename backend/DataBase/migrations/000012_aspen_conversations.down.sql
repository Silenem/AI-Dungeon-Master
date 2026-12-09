UPDATE scenarios
SET definition = definition - 'npc_answers' - 'revisits'
WHERE id = 'aspen-ford' AND version = 5;
