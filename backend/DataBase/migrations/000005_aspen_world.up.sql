INSERT INTO scenarios (id, version, title, opening, description, definition)
SELECT id, 2, title, opening, description, definition || $world$
{
  "world_context": {
    "places": {
      "tavern": {
        "view": "Потрескивает очаг, с края мокрого плаща капает вода.",
        "npcs": [{"text":"Незнакомец у очага, избегает долгих объяснений."}],
        "objects": [
          {"when":{"none":["letter_read"]},"text":"На столе запечатанное письмо."},
          {"when":{"all":["letter_read"]},"text":"Письмо прочитано: ночью дети идут к колодцу. Автор просит помочь Тине."}
        ]
      },
      "square": {
        "view": "Колокольня отсюда слева, колодец справа, дом Гурды через площадь. На камнях дрожит глухой звон.",
        "objects": [
          {"text":"У стены ящик с припасами."},
          {"when":{"all":["storehouse_open"]},"text":"Кладовая у дома Гурды открыта."}
        ]
      },
      "well": {
        "view": "Каменное кольцо колодца, деревянный сруб и мокрая верёвка. Звон слышен со стороны колокольни.",
        "npcs": [
          {"when":{"none":["tina_voice","klim_called"]},"text":"Тина у сруба, бледная и молчаливая."},
          {"when":{"all":["tina_voice"],"none":["klim_called"]},"text":"Тина у сруба. Когда говорит чужим голосом, считает удары и просит дозвонить."},
          {"when":{"all":["klim_called"]},"text":"Тина рядом с колодцем, Клим вышел наружу с мокрой цепью."}
        ],
        "objects": [{"when":{"all":["rope_clue"]},"text":"На срубе царапины, на мокрой верёвке бирка Клима."}]
      },
      "gurda": {
        "view": "Крыльцо дома и дверь кладовой. Из щелей в половице тянет сыростью.",
        "npcs": [
          {"when":{"all":["gurda_alarm"]},"text":"Гурда слышала взлом и отказывается разговаривать."},
          {"when":{"all":["gurda_confessed"],"none":["gurda_alarm"]},"text":"Гурда призналась в гибели Клима. Говорит коротко, больше не мешает."},
          {"when":{"none":["gurda_confessed","gurda_alarm"]},"text":"Гурда на крыльце. Резкие короткие ответы, уводит разговор от колокола."}
        ],
        "objects": [
          {"when":{"none":["storehouse_open"]},"text":"Кладовая заперта."},
          {"when":{"all":["storehouse_open"],"none":["clapper_taken","gurda_confessed"]},"text":"Кладовая открыта, под половицей сундук."},
          {"when":{"all":["storehouse_open","gurda_confessed"],"none":["clapper_taken"]},"text":"Кладовая открыта. По словам Гурды, язык в сундуке под половицей."},
          {"when":{"all":["storehouse_open","clapper_taken"]},"text":"Кладовая открыта, язык вынут из сундука."}
        ]
      },
      "tower": {
        "view": "Деревянные ступени скрипят. На балках дрожит пыль.",
        "objects": [
          {"when":{"none":["bell_empty"]},"text":"Колокол ещё не осмотрен."},
          {"when":{"all":["bell_empty"]},"text":"У колокола нет языка, ось цела."}
        ]
      }
    },
    "clues": [
      {"when":{"all":["rope_clue"]},"text":"У колодца нашли царапины и именную бирку звонаря Клима."},
      {"when":{"all":["bell_empty"]},"text":"Язык сняли с целого крепления."},
      {"when":{"all":["tina_voice"]},"text":"Тина чужим голосом просила отпеть погибших."},
      {"when":{"all":["gurda_confessed"]},"text":"Гурда утопила Клима во время мора, чтобы тот не ударил в набат."}
    ],
    "issues": [
      {"when":{"all":["klim_called"]},"text":"Исход боя ещё не решён."},
      {"when":{"all":["clapper_taken"]},"text":"Язык найден. Осталось вернуть его в колокол и отпеть погибших."},
      {"when":{"all":["gurda_confessed"]},"text":"Гурда открыла кладовую. Язык ещё предстоит забрать."},
      {"when":{"any":["rope_clue","tina_voice","bell_empty"]},"text":"Найти связь между уликами, колоколом и ночными походами детей."},
      {"when":{"all":["letter_read"]},"text":"Помочь Тине и выяснить, почему дети идут к колодцу."}
    ]
  }
}
$world$::jsonb
FROM scenarios WHERE id = 'aspen-ford' AND version = 1
ON CONFLICT (id, version) DO NOTHING;
