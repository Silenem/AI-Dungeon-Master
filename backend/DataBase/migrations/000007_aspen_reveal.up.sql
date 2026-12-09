WITH known_options AS (
    SELECT scenario.*,
           (SELECT jsonb_agg(
                CASE WHEN choice->>'id' IN ('start_fight', 'rite')
                     THEN jsonb_set(choice, '{when}', '{"any":["rope_clue","gurda_confessed"]}'::jsonb)
                     ELSE choice END
                ORDER BY position
            )
            FROM jsonb_array_elements(definition#>'{locations,well,options}') WITH ORDINALITY AS options(choice, position)
           ) AS well_options
    FROM scenarios AS scenario
    WHERE id = 'aspen-ford' AND version = 3
), revelations AS (
    SELECT *,
           jsonb_set(
               jsonb_set(definition, '{locations,well,options}', well_options),
               '{dialogue,talk_tina,0,text}',
               to_jsonb('Тина отвечает глухим, совсем чужим голосом: «Девять. Десять. Их оставили без отпевания. Дозвони, слышишь?»'::text)
           ) AS revised
    FROM known_options
)
INSERT INTO scenarios (id, version, title, opening, description, definition)
SELECT id, 4, title, opening, description,
       jsonb_set(
           jsonb_set(
               jsonb_set(revised, '{locations,square,variants}', $square$
                   [
                     {"when":{"all":["clapper_taken"]},"text":"С площади к колокольне ведёт узкая дорожка. Язык колокола уже у героя."},
                     {"when":{"all":["rope_clue"]},"text":"Гул на площади слышен сильнее, чем у колодца. Через площадь виден дом Гурды."}
                   ]
               $square$::jsonb),
               '{narration_details,square,0,text}',
               to_jsonb('В лужах на площади отражаются окна таверны.'::text)
           ),
           '{narration_details,tower,0,text}',
           to_jsonb('Ветер тянет сквозь щели между досками.'::text)
       )
FROM revelations
ON CONFLICT (id, version) DO NOTHING;
