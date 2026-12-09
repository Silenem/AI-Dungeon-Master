-- Scene presence is separate from encounter configuration. Existing saves
-- continue to use their scenario version and load its NPC roster on resume.
WITH rosters AS (
    SELECT $scene_npcs$
    {
      "tavern": [
        {"id":"innkeeper","name":"Трактирщик","aliases":["трактирщика","хозяина таверны","хозяина"],"hp":10,"armor_class":11},
        {"id":"courier","name":"Незнакомец с письмом","aliases":["незнакомца","посыльного"],"when":{"none":["met_yur"]},"dialogue":["talk_stranger"]},
        {"id":"courier","name":"Юр","aliases":["Юра","посыльного","незнакомца"],"when":{"all":["met_yur"]},"dialogue":["talk_stranger"]},
        {"id":"tavern_guest","name":"Посетитель у соседнего стола","aliases":["посетителя","гостя у соседнего стола"],"distance":10}
      ],
      "square": [
        {"id":"vara","name":"Варя","aliases":["Варю","Варе","женщину с башмаком"],"when":{"none":["tina_safe","curse_ended"]},"dialogue":["talk_vara","call_tina","hear_vara"]},
        {"id":"vara","name":"Варя","aliases":["Варю","Варе"],"when":{"all":["curse_ended"]},"dialogue":["talk_vara","call_tina","hear_vara"]},
        {"id":"tina","name":"Тина","aliases":["Тину","девочку"],"when":{"all":["curse_ended","tina_safe"]},"dialogue":["hear_vara"]}
      ],
      "gurda": [
        {"id":"gurda","name":"Гурда","aliases":["Гурду","старосту"],"when":{"none":["gurda_alarm"]},"dialogue":["talk_gurda","show_evidence","write_testimony"]}
      ]
    }
    $scene_npcs$::jsonb AS common,
    $scene_npcs$
    {
      "well": [
        {"id":"klim","name":"Клим","aliases":["Клима","звонаря"],"distance":15,"when":{"all":["case_ready","tina_safe"],"none":["curse_ended"]},"dialogue":["address_klim","start_klim"]}
      ],
      "chapel": [
        {"id":"sava","name":"Сава","aliases":["Саву","мельника"],"dialogue":["talk_sava"]},
        {"id":"vara","name":"Варя","aliases":["Варю","Варе"],"when":{"all":["tina_safe"]},"dialogue":["take_chapel_potion"]},
        {"id":"tina","name":"Тина","aliases":["Тину","девочку"],"when":{"all":["tina_safe"]},"dialogue":["talk_tina"]}
      ],
      "mill": [
        {"id":"sluice_warden","name":"Сторож затвора","aliases":["Сторожа","Сторожа затвора"],"distance":20,"when":{"none":["sluice_defeated"]},"dialogue":["fight_sluice"]},
        {"id":"tina","name":"Тина","aliases":["Тину","девочку"],"distance":20,"when":{"none":["tina_safe"]},"dialogue":["rescue_tina"]}
      ]
    }
    $scene_npcs$::jsonb AS current,
    $scene_npcs$
    {
      "well": [
        {"id":"tina","name":"Тина","aliases":["Тину","девочку"],"distance":10,"dialogue":["talk_tina"]},
        {"id":"klim","name":"Клим","aliases":["Клима","звонаря"],"distance":15,"when":{"all":["klim_called"]},"dialogue":["start_fight"]}
      ]
    }
    $scene_npcs$::jsonb AS legacy
)
UPDATE scenarios
SET definition = jsonb_set(definition, '{scene_npcs}',
    rosters.common || CASE WHEN version = 5 THEN rosters.current ELSE rosters.legacy END)
FROM rosters
WHERE id = 'aspen-ford' AND version BETWEEN 1 AND 5;
