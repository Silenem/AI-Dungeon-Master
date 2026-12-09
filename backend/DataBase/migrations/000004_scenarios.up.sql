CREATE TABLE IF NOT EXISTS scenarios (
    id          TEXT NOT NULL,
    version     INTEGER NOT NULL CHECK (version > 0),
    title       TEXT NOT NULL,
    opening     TEXT NOT NULL,
    description TEXT NOT NULL,
    definition  JSONB NOT NULL CHECK (jsonb_typeof(definition) = 'object'),
    PRIMARY KEY (id, version)
);

INSERT INTO scenarios (id, version, title, opening, description, definition)
VALUES (
    'aspen-ford', 1, 'Осиновый Брод',
    'В таверне «Пьяный дракон» потрескивает огонь. Незнакомец в мокром плаще подсаживается к твоему столу и молча кладёт перед тобой запечатанное письмо.',
    'В деревне по ночам слышен колокол, а дети идут к колодцу. Письмо незнакомца зовёт на помощь.',
    $aspen$
{
  "start": "tavern",
  "initial_facts": {},
  "locations": {
    "tavern": {
      "title": "Таверна «Пьяный дракон»",
      "description": "У очага сидит незнакомец в мокром плаще. На столе лежит письмо.",
      "options": [
        {"id":"talk_stranger","example":"Спрашиваю незнакомца, кто он"},
        {"id":"read_letter","example":"Вскрываю и читаю письмо","when":{"none":["letter_read"]}},
        {"id":"go_square","example":"Выхожу из таверны на площадь"}
      ]
    },
    "square": {
      "title": "Деревенская площадь",
      "description": "На площади слышен глухой звон. Отсюда видны колокольня, колодец и дом старосты Гурды. У стены стоит ящик с припасами.",
      "options": [
        {"id":"go_well","example":"Иду к колодцу"},
        {"id":"go_tower","example":"Иду на колокольню"},
        {"id":"go_gurda","example":"Иду к дому Гурды"},
        {"id":"go_tavern","example":"Возвращаюсь в таверну"},
        {"id":"take_tools","example":"Беру воровские инструменты из ящика","object":"tools"},
        {"id":"take_potion","example":"Беру зелье лечения из ящика","object":"potion"}
      ]
    },
    "tower": {
      "title": "Колокольня",
      "description": "Старая лестница ведёт к колоколу. На балках дрожит пыль от каждого удара.",
      "options": [
        {"id":"inspect_bell","example":"Осматриваю колокол","when":{"none":["bell_empty"]}},
        {"id":"ring_bell","example":"Возвращаю язык в колокол и отпеваю погибших","when":{"all":["clapper_taken"]}},
        {"id":"go_square","example":"Возвращаюсь на площадь"}
      ]
    },
    "well": {
      "title": "Колодец",
      "description": "У каменного колодца стоит девочка Тина. У сруба темнеет мокрая верёвка.",
      "options": [
        {"id":"talk_tina","example":"Говорю с Тиной"},
        {"id":"inspect_well","example":"Осматриваю колодец и верёвку","when":{"none":["rope_clue"]}},
        {"id":"start_fight","example":"Вызываю Клима на бой","when":{"any":["rope_clue","tina_voice"]}},
        {"id":"rite","example":"Провожу отпевание у колодца без языка","class":"mystic","when":{"any":["rope_clue","tina_voice"]}},
        {"id":"go_square","example":"Возвращаюсь на площадь"}
      ]
    },
    "gurda": {
      "title": "Дом Гурды",
      "description": "Староста стоит на крыльце. Рядом с её домом — запертая кладовая.",
      "variants": [{"when":{"all":["storehouse_open"]},"text":"Дверь кладовой открыта. Под половицей виден сундук."}],
      "options": [
        {"id":"talk_gurda","example":"Спрашиваю Гурду о колоколе"},
        {"id":"show_evidence","example":"Предъявляю Гурде улики","when":{"any":["rope_clue","bell_empty","tina_voice"]}},
        {"id":"take_clapper","example":"Обыскиваю сундук в кладовой и беру язык колокола","when":{"all":["storehouse_open"]},"object":"clapper"},
        {"id":"force_door","example":"Выламываю дверь кладовой","when":{"none":["storehouse_open"]}},
        {"id":"pick_lock","example":"Вскрываю замок отмычкой","when":{"none":["storehouse_open"]}},
        {"id":"freeze_lock","example":"Применяю Луч холода на замок","when":{"none":["storehouse_open"]}},
        {"id":"go_square","example":"Возвращаюсь на площадь"}
      ]
    }
  },
  "objects": {
    "clapper":{"item":"bell_clapper","pickup_fact":"clapper_taken","pickup_text":"Под тряпьём в сундуке лежит язык колокола. Он теперь в инвентаре героя."},
    "tools":{"item":"thieves_tools","pickup_text":"В ящике нашлись воровские инструменты. Они теперь в инвентаре героя."},
    "potion":{"item":"healing_potion","pickup_text":"В ящике нашлось зелье лечения. Оно теперь в инвентаре героя."}
  },
  "dialogue": {
    "talk_stranger":[{"text":"Незнакомец шепчет: «Дети идут к воде, когда слышат звон. Письмо тебе, если решишь помочь»."}],
    "read_letter":[{"set":["letter_read"],"text":"В письме сказано, что ночью дети идут к колодцу. Автор просит помочь Тине до следующего звона."}],
    "talk_tina":[{"set":["tina_voice"],"text":"Тина шепчет чужим голосом: «Девять… десять. Дозвони за тех, кого не отпели»."}],
    "inspect_well":[{"set":["rope_clue"],"text":"На срубе видны глубокие царапины. К мокрой верёвке привязана бирка с именем звонаря Клима."}],
    "inspect_bell":[{"set":["bell_empty"],"text":"У колокола нет языка. Крепление цело, а на оси остались следы инструмента."}],
    "talk_gurda":[
      {"when":{"all":["gurda_confessed"]},"text":"Гурда отступает от двери. «Я сказала, где искать. Верни им звон»."},
      {"text":"Гурда отвечает коротко: «Язык сплавили. В колодце одна вода. Детей уводи оттуда»."}
    ],
    "show_evidence":[
      {"when":{"all":["gurda_alarm"]},"text":"Гурда слышала, как выломали дверь, и перестала разговаривать. Кладовая открыта."},
      {"set":["evidence_presented"],"text":"Перед уликами Гурда признаётся: во время мора она утопила Клима, чтобы он не ударил в набат. Она отпирает кладовую. Язык лежит в сундуке под половицей."}
    ]
  },
  "checks": {
    "force_door":{"target":"storehouse","ability":"strength","dc":12,"success_fact":"storehouse_open","cost":{"minimum":9,"fact":"gurda_alarm","message":"Дверь поддалась с грохотом. Гурда услышала удар."}},
    "pick_lock":{"target":"storehouse","ability":"dexterity","dc":11,"tool":"thieves_tools","success_fact":"storehouse_open"},
    "freeze_lock":{"target":"storehouse","ability":"willpower","dc":11,"spell":"ray_of_frost","success_fact":"storehouse_open"},
    "rite":{"target":"well","ability":"willpower","dc":12,"success_fact":"rest_spirit","cost":{"minimum":9,"fact":"ritual_cost","message":"Клим услышал отпевание. Последний удар отдаётся болью."}}
  },
  "encounter":{
    "id":"klim","name":"Клим","reach":5,"movement":20,"damage_sides":6,"damage_bonus":1,
    "actor":{"strength":12,"dexterity":10,"willpower":12,"constitution":12,"hp":12,"max_hp":12,"armor_class":11}
  },
  "global_events":[
    {"id":"gurda_confession","conditions":{"all":["evidence_presented"],"none":["gurda_alarm"]},"effects":{"set":["gurda_confessed","storehouse_open"]}},
    {"id":"bell_returned","conditions":{"all":["bell_restored"]},"effects":{"ending":"bell_rite"}},
    {"id":"rite_completed","conditions":{"all":["rest_spirit"]},"effects":{"ending":"spirit_rite"}},
    {"id":"hero_fell","conditions":{"all":["hero_fallen"]},"effects":{"ending":"hero_defeated"}},
    {"id":"klim_defeated","conditions":{"all":["klim_defeated"]},"effects":{"ending":"spirit_defeated"}}
  ],
  "endings":{
    "bell_rite":"Колокол смолк. Клим ушёл, а Тина и другие дети проснулись. Деревня впервые за много ночей уснула в тишине.",
    "spirit_rite":"У колодца заканчивается отпевание. Клим уходит, и дети просыпаются. Язык колокола остался в деревне.",
    "spirit_defeated":"Цепь Клима исчезла в воде. Звон прекратился, но Тина осталась безучастной. Жители винят героя в том, что с ней случилось.",
    "hero_defeated":"Герой больше не может продолжать бой. Клим скрывается в колодце, и звон возвращается."
  },
  "known_facts":{
    "letter_read":"Письмо просит помочь Тине до следующего звона.",
    "tina_voice":"Тина говорит голосом Клима и просит отпеть погибших.",
    "rope_clue":"У колодца найдены царапины и именная бирка Клима.",
    "bell_empty":"Языка колокола нет, крепление цело.",
    "gurda_confessed":"Гурда призналась, что утопила Клима. Язык спрятан в сундуке под половицей кладовой.",
    "gurda_alarm":"Гурда услышала взлом и отказывается разговаривать.",
    "clapper_taken":"Герой нашёл язык колокола."
  },
  "messages":{
    "bell_rite":"Язык возвращён в колокол. Над деревней звучит последний удар, и погибших отпевают.",
    "fight":"Клим поднимается из колодца с мокрой цепью.",
    "rite_cost":"Отпевание удалось с ценой: звон отнял у героя один хит, если у него оставалось больше одного.",
    "rite_success":"Отпевание удалось.",
    "rite_failed":"Клим не слышит отпевания. Звон продолжается.",
    "door_open":"Кладовая открыта. Под половицей виден небольшой сундук.",
    "door_closed":"Замок выдержал. Кладовая по-прежнему закрыта."
  }
}
$aspen$::jsonb
)
ON CONFLICT (id, version) DO NOTHING;
