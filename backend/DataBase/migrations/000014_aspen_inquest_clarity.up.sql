WITH option_patches(location, action, patch) AS (
    VALUES
        ('gurda', 'show_evidence', '{"when":{"all":["case_ready","tina_safe"],"any":["miller_account","orders_read"],"none":["gurda_confessed","gurda_alarm"]},"example":"Предъявляю Гурде бирку и доказательства о гибели Клима"}'::jsonb),
        ('tower', 'ring_bell', '{"when":{"all":["bell_empty","clapper_taken","register_read","tina_safe"],"none":["curse_ended"]},"example":"Возвращаю язык, называю имена погибших и звоню в колокол"}'::jsonb),
        ('square', 'finish_quiet', '{"example":"Остаюсь у скамьи с Варей и Тиной"}'::jsonb)
),
patched_scenes AS (
    SELECT jsonb_object_agg(scene.key, jsonb_set(scene.value, '{options}', options.value)) AS locations
    FROM scenarios AS scenario
    CROSS JOIN LATERAL jsonb_each(scenario.definition->'locations') AS scene
    CROSS JOIN LATERAL (
        SELECT jsonb_agg(entry.value || COALESCE(patch.patch, '{}'::jsonb) ORDER BY entry.ordinality) AS value
        FROM jsonb_array_elements(scene.value->'options') WITH ORDINALITY AS entry
        LEFT JOIN option_patches AS patch ON patch.location = scene.key AND patch.action = entry.value->>'id'
    ) AS options
    WHERE scenario.id = 'aspen-ford' AND scenario.version = 5
    AND scene.key IN (SELECT location FROM option_patches)
),
dialogue_patch AS (
    SELECT $dialogue$
    {
      "inspect_bell": [{"set":["bell_empty"],"text":"Язык сняли зубилом, но ось и серьга целы. На раме остались шесть зарубок. Если вернуть язык, колокол снова сможет звучать."}],
      "rescue_tina": [{"set":["tina_safe"],"text":"Герой освобождает Тину из решётки. Девочка кашляет, а потом говорит чужим голосом: «Назови шестерых. Не меня одного забыли». На мостках подбегает Варя и уводит дочь в часовню."}],
      "read_register": [{"set":["register_read"],"text":"В книге шесть имён без поминальной отметки: Анфиса, Еремей, Матрёна, Лука, Степан и Ульяна. На полях запись Клима: «Гурда сняла язык, чтобы деревня не звонила при море. Сегодня попробую поднять тревогу». Ниже приписано другой рукой: «Звонарь не вернулся»."}],
      "finish_quiet": [{"set":["finish_story"],"text":"Герой остаётся с Варей и Тиной у скамьи. Пока они сидят вместе, соседи закрывают старый водосброс и договариваются приносить семье дрова."}]
    }
    $dialogue$::jsonb AS data
)
UPDATE scenarios AS scenario
SET definition = scenario.definition || jsonb_build_object(
    'locations', scenario.definition->'locations' || patched_scenes.locations,
    'dialogue', scenario.definition->'dialogue' || dialogue_patch.data,
    'messages', scenario.definition->'messages' || jsonb_build_object(
        'bell_needs_names', 'Клим просил назвать шестерых погибших. Ты можешь назвать их по книге и затем ударить в колокол.',
        'bell_rite', 'Язык возвращён на ось. Звучат имена шестерых, затем колокол ударяет. На воде проступают шесть отражений и исчезают. С площади Варя зовёт героя к Тине.'
    ),
    'endings', scenario.definition->'endings' || jsonb_build_object(
        'bell_rite_public', 'Клим ушёл на последнем ударе. Тина пришла в себя. Наутро ключи Гурды лежат на столе у соседей. Шесть семей впервые поминают погибших по имени.'
    ),
    'world_context', jsonb_set(scenario.definition->'world_context', '{issues}', (
        SELECT jsonb_agg(CASE entry.value->>'text'
            WHEN 'Предъявить улики Гурде или найти способ открыть кладовую.'
                THEN jsonb_set(entry.value, '{text}', to_jsonb('Расспросить Саву о гибели Клима, чтобы предъявить Гурде показания, или найти другой доступ в кладовую.'::text))
            WHEN 'Осмотреть колокол, вернуть язык и отпеть погибших.'
                THEN jsonb_set(entry.value, '{text}', to_jsonb('Узнать имена шестерых из поминальной книги, вернуть язык колокола и назвать погибших перед звоном.'::text))
            ELSE entry.value END ORDER BY entry.ordinality)
        FROM jsonb_array_elements(scenario.definition->'world_context'->'issues') WITH ORDINALITY AS entry
    ))
)
FROM patched_scenes, dialogue_patch
WHERE scenario.id = 'aspen-ford' AND scenario.version = 5;
