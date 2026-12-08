UPDATE scenarios
SET definition = definition || $conversations$
{
  "npc_answers": {
    "mill": {
      "npcs": ["innkeeper", "courier", "vara", "sava", "gurda"],
      "text": "От площади иди к колодцу. От него спустись вдоль канала к старому затвору. Там и мельница."
    },
    "lodging": {
      "npcs": ["innkeeper"],
      "text": "В «Пьяном драконе» есть комнаты наверху. За ночлег договариваются со мной."
    }
  },
  "revisits": {
    "tavern": [{"text": "Снова у очага «Пьяного дракона»."}],
    "square": [
      {"when":{"all":["curse_ended"]},"text":"На площади у скамьи ещё стоят Варя и соседи."},
      {"when":{"all":["tina_safe"]},"text":"С площади видны огни часовни. Варя осталась там с Тиной."},
      {"when":{"all":["mill_trail"]},"text":"От площади к мельнице можно пройти по нижней тропе."},
      {"text":"На площади можно свернуть к колодцу или расспросить Варю."}
    ],
    "well": [
      {"when":{"all":["case_ready","tina_safe"],"none":["curse_ended"]},"text":"Клим всё ещё ждёт у колодца."},
      {"when":{"all":["mill_trail"],"none":["tina_safe"]},"text":"Следы Тины ведут от колодца вдоль канала к затвору."},
      {"when":{"none":["tina_safe"]},"text":"У колодца видны следы. Дальше можно спуститься к каналу."},
      {"text":"Ты возвращаешься к колодцу."}
    ],
    "mill": [{"text":"Ты снова у мельничного затвора."}],
    "chapel": [{"text":"В часовне всё по-прежнему."}],
    "gurda": [{"text":"Ты снова у крыльца Гурды."}],
    "tower": [{"text":"Ты возвращаешься наверх, к колоколу."}]
  }
}
$conversations$::jsonb
WHERE id = 'aspen-ford' AND version = 5;
