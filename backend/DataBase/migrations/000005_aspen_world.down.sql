DELETE FROM scenarios WHERE id = 'aspen-ford' AND version = 2
AND NOT EXISTS (SELECT 1 FROM sessions WHERE scenario_id = 'aspen-ford' AND scenario_version = 2);
