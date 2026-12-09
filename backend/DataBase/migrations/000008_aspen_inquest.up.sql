INSERT INTO scenarios (id, version, title, opening, description, definition)
VALUES (
    'aspen-ford', 5, 'Осиновый Брод',
    'Колокол ударяет над рекой, хотя двенадцать лет висит без языка. В таверне «Пьяный дракон» незнакомец в мокром плаще кладёт перед героем письмо. Снаружи женщина зовёт Тину. Никто ей не отвечает.',
    'Тина пропала после ночного звона. Пока река поднимается, спаси девочку и выясни, почему деревня двенадцать лет молчала о гибели звонаря.',
    $aspen$
{
  "start": "tavern",
  "initial_facts": {},
  "locations": {
    "tavern": {
      "title": "Таверна «Пьяный дракон»",
      "description": "Ставни заперты изнутри. У очага ждёт незнакомец, на столе письмо с восковой печатью в форме колокола.",
      "variants": [{"when":{"all":["letter_read"]},"text":"На столе лежит вскрытое письмо Вари. У двери на крюках пустует целый ряд детских плащей."}],
      "options": [
        {"id":"read_letter","example":"Вскрываю и читаю письмо","when":{"none":["letter_read"]}},
        {"id":"talk_stranger","example":"Спрашиваю незнакомца, кто он","when":{"none":["met_yur"]}},
        {"id":"go_square","example":"Выхожу из таверны на площадь"}
      ]
    },
    "square": {
      "title": "Деревенская площадь",
      "description": "Варя перебирает башмаки у ящика с припасами. От площади расходятся дороги к колодцу, часовне, дому Гурды и колокольне.",
      "variants": [
        {"when":{"all":["bell_restored"]},"text":"Жители выходят на площадь. Колокол замолчал, и впервые за эту ночь над рекой слышны голоса людей. Варя стоит с Тиной у дубовой скамьи."},
        {"when":{"all":["rest_spirit"]},"text":"Над колодцем погасли блуждавшие огни. Варя привела Тину на площадь. Девочка просит у матери воды своим голосом."},
        {"when":{"all":["klim_defeated"]},"text":"Звон оборвался посреди удара. Варя выводит Тину из часовни. Девочка смотрит на скамью и не отвечает ни на одно слово. На площади собираются соседи."},
        {"when":{"all":["tina_safe"]},"text":"Ставни открыли, но площадь ещё пуста. Варя рядом с Тиной в часовне. До дома Гурды отсюда несколько шагов."},
        {"when":{"all":["met_vara"]},"text":"Варя ищет Тину у нижней тропы. На мокрой земле видны следы нескольких детей, ведущие к колодцу."}
      ],
      "options": [
        {"id":"talk_vara","example":"Спрашиваю Варю, когда пропала Тина","when":{"none":["met_vara","tina_safe","curse_ended"]}},
        {"id":"go_well","example":"Иду к колодцу","when":{"none":["curse_ended"]}},
        {"id":"go_chapel","example":"Иду к часовне","when":{"none":["curse_ended"]}},
        {"id":"go_mill","example":"Иду к мельнице по нижней тропе","when":{"all":["mill_trail"],"none":["tina_safe","curse_ended"]}},
        {"id":"go_gurda","example":"Иду к дому Гурды","when":{"none":["curse_ended"]}},
        {"id":"go_tower","example":"Иду на колокольню","when":{"none":["curse_ended"]}},
        {"id":"go_tavern","example":"Возвращаюсь в таверну","when":{"none":["curse_ended"]}},
        {"id":"take_tools","example":"Беру воровские инструменты из ящика","object":"tools","when":{"none":["curse_ended"]}},
        {"id":"take_potion","example":"Беру зелье лечения из ящика","object":"potion","when":{"none":["curse_ended"]}},
        {"id":"hear_vara","example":"Подхожу к Варе и Тине на рассвете","when":{"all":["curse_ended"],"none":["dawn_witnessed"]}},
        {"id":"publish_truth","example":"Оглашаю свидетельство о гибели Клима","when":{"all":["curse_ended","dawn_witnessed"],"any":["signed_testimony","orders_read"]}},
        {"id":"finish_quiet","example":"Остаюсь с Варей и Тиной до рассвета","when":{"all":["curse_ended","dawn_witnessed"]}}
      ]
    },
    "well": {
      "title": "Колодец",
      "description": "У сруба лежит детский башмак. Узкая тропа тянется от колодца к каналу, откуда доносится глухой стук.",
      "variants": [
        {"when":{"all":["rest_spirit"]},"text":"Вода в колодце стоит ровно. Снизу больше никто не считает удары. До площади можно дойти по сухой тропе."},
        {"when":{"all":["klim_defeated"]},"text":"Мокрая цепь осела на дно. Клим исчез, а вода не возвращает ни эха, ни голоса Тины."},
        {"when":{"all":["tina_safe","case_ready"]},"text":"У сруба на воде проступает отражение человека с обмотанной вокруг руки цепью. Он ждёт у колодца и слушает, произнесут ли имена."},
        {"when":{"all":["mill_trail"]},"text":"На верёвке висит бирка Клима. Следы у сруба ведут к старой мельнице по кромке канала."}
      ],
      "options": [
        {"id":"inspect_well","example":"Осматриваю колодец и верёвку","when":{"none":["rope_clue","curse_ended"]}},
        {"id":"trace_sluice","example":"Иду по следам Тины вдоль канала","when":{"all":["rope_clue"],"none":["mill_trail","tina_safe"]}},
        {"id":"go_mill","example":"Иду к мельнице по следам Тины","when":{"all":["mill_trail"],"none":["tina_safe","curse_ended"]}},
        {"id":"address_klim","example":"Спрашиваю Клима, чего он добивается","when":{"all":["case_ready","tina_safe"],"none":["heard_klim","curse_ended"]}},
        {"id":"start_klim","example":"Вызываю Клима на бой","when":{"all":["case_ready","tina_safe"],"none":["curse_ended"]}},
        {"id":"rite","example":"Отпеваю у колодца погибших по именам из книги","class":"mystic","when":{"all":["register_read","case_ready","tina_safe"],"none":["curse_ended"]}},
        {"id":"go_square","example":"Возвращаюсь на площадь"}
      ]
    },
    "chapel": {
      "title": "Часовня над каналом",
      "description": "На аналое лежит поминальная книга. Старый мельник Сава чинит обломанную скамью и косится на дверь, ведущую к каналу.",
      "variants": [{"when":{"all":["tina_safe"]},"text":"Варя греет Тине руки у жаровни. Сава держит дверь приоткрытой, чтобы услышать, если колокол снова ударит."}],
      "options": [
        {"id":"talk_sava","example":"Расспрашиваю Саву о ночи, когда пропал Клим","when":{"none":["miller_account"]}},
        {"id":"read_register","example":"Читаю записи о море в поминальной книге","when":{"none":["register_read"]}},
        {"id":"talk_tina","example":"Расспрашиваю Тину о голосе под водой","when":{"all":["tina_safe"],"none":["tina_voice"]}},
        {"id":"take_chapel_potion","example":"Принимаю от Вари лечебное зелье","object":"chapel_potion","when":{"all":["tina_safe"]}},
        {"id":"go_square","example":"Возвращаюсь на площадь"},
        {"id":"go_mill","example":"Иду к мельнице через нижнюю дверь часовни","when":{"all":["mill_trail"],"none":["tina_safe"]}}
      ]
    },
    "mill": {
      "title": "Мельничный затвор",
      "description": "Тина зацепилась рукавом за решётку. Между ней и настилом поднимается Сторож затвора, существо из ила и досок. У рукояти верхней заслонки пока сухо.",
      "variants": [
        {"when":{"all":["tina_safe"]},"text":"У решётки остался обрывок рукава Тины. Варя повела девочку в часовню по сухим мосткам."},
        {"when":{"all":["sluice_defeated"]},"text":"Сторож распался у решётки. Тина держится за железный прут, вода доходит ей до груди."},
        {"when":{"all":["gate_raised"]},"text":"Вода ушла в боковой жёлоб. Сторож ковыляет между сваями, цепляясь за сухие брёвна. Тина всё ещё за решёткой."}
      ],
      "options": [
        {"id":"raise_gate","example":"Поднимаю верхнюю заслонку, отвожу воду от Сторожа","when":{"none":["gate_raised","sluice_defeated"]}},
        {"id":"fight_sluice","example":"Перехватываю Сторожа затвора у решётки","when":{"none":["sluice_defeated"]}},
        {"id":"rescue_tina","example":"Освобождаю рукав Тины и вытаскиваю её на настил","when":{"all":["sluice_defeated"],"none":["tina_safe"]}},
        {"id":"go_chapel","example":"Иду следом за Варей в часовню","when":{"all":["tina_safe"]}},
        {"id":"go_well","example":"Возвращаюсь по тропе к колодцу","when":{"none":["sluice_defeated"]}}
      ]
    },
    "gurda": {
      "title": "Дом Гурды",
      "description": "Гурда подпирает закрытую кладовую. Через щель в половице у крыльца видно, что под домом устроен тайник.",
      "variants": [
        {"when":{"all":["clapper_taken"]},"text":"В открытой кладовой остался пустой сундук. Гурда сидит на крыльце и перебирает старые ключи."},
        {"when":{"all":["storehouse_open"]},"text":"Кладовая открыта. Под половицей виден сундук с промасленной тряпкой, рядом в ящике хранятся старые бумаги."}
      ],
      "options": [
        {"id":"talk_gurda","example":"Спрашиваю Гурду о снятом языке колокола","when":{"none":["gurda_confessed","gurda_alarm"]}},
        {"id":"show_evidence","example":"Предъявляю Гурде бирку Клима и свидетельство о ночи мора","when":{"all":["case_ready","tina_safe"],"none":["gurda_confessed","gurda_alarm"]}},
        {"id":"write_testimony","example":"Прошу Гурду подписать признание при Варе","when":{"all":["gurda_confessed"],"none":["signed_testimony"]}},
        {"id":"read_orders","example":"Читаю спрятанные под половицей распоряжения","when":{"all":["storehouse_open"],"none":["orders_read"]}},
        {"id":"take_clapper","example":"Обыскиваю сундук в кладовой и беру язык колокола","object":"clapper","when":{"all":["storehouse_open"]}},
        {"id":"force_door","example":"Выламываю дверь кладовой","when":{"all":["case_ready","tina_safe"],"none":["storehouse_open"]}},
        {"id":"pick_lock","example":"Вскрываю замок отмычкой","when":{"all":["case_ready","tina_safe"],"none":["storehouse_open"]}},
        {"id":"freeze_lock","example":"Применяю Луч холода на замок","class":"mystic","when":{"all":["case_ready","tina_safe"],"none":["storehouse_open"]}},
        {"id":"go_square","example":"Возвращаюсь на площадь"}
      ]
    },
    "tower": {
      "title": "Колокольня",
      "description": "На полу валяется вырванная скоба. Сам колокол висит над площадью и раскачивается в полной тишине.",
      "variants": [
        {"when":{"all":["bell_restored"]},"text":"Колокол стоит неподвижно. Внизу Варя выводит Тину на площадь, и первые жители выходят из домов."},
        {"when":{"all":["bell_empty"]},"text":"На оси зарубки от зубила, но крепление цело. Язык можно закрепить обратно."}
      ],
      "options": [
        {"id":"inspect_bell","example":"Осматриваю крепление колокола","when":{"none":["bell_empty","curse_ended"]}},
        {"id":"ring_bell","example":"Закрепляю язык в колоколе и звоню по погибшим","when":{"all":["bell_empty","clapper_taken","tina_safe"],"none":["curse_ended"]}},
        {"id":"go_square","example":"Спускаюсь на площадь"}
      ]
    }
  },
  "objects": {
    "clapper":{"item":"bell_clapper","pickup_fact":"clapper_taken","pickup_text":"Промасленная тряпка сползает с тяжёлого языка колокола. На металле выбита та же печать, что на письме. Герой забирает язык."},
    "tools":{"item":"thieves_tools","pickup_text":"В ящике лежат отмычки для старых замков. Герой забирает их."},
    "potion":{"item":"healing_potion","pickup_text":"Герой забирает запечатанное зелье лечения из ящика у стены."},
    "chapel_potion":{"item":"healing_potion","pickup_text":"Варя передаёт герою лечебное зелье. «Тина уже в тепле. А тебе ещё возвращаться к воде»."}
  },
  "dialogue": {
    "read_letter":[{"set":["letter_read"],"text":"«Я Варя. Моя Тина уже третий раз встаёт после звона и идёт к воде. Сегодня я не догнала её. Если меня не будет у таверны, поищи у колодца». На обороте нарисована старая мельница."}],
    "talk_stranger":[{"set":["met_yur"],"text":"«Юр. Развожу письма. Двенадцать лет назад мать заперла меня в доме, чтобы я не слышал колокол. Сегодня он звонил точно так же». Юр отодвигает кружку и показывает на площадь."}],
    "talk_vara":[{"set":["met_vara"],"text":"Варя прижимает к себе один башмак. «Когда колокол ударил, она сказала, что кто-то считает из-под воды. Второй башмак я видела у колодца. Если Тина спустилась к мельнице, там решётка. Она сама не выберется»."}],
    "inspect_well":[{"set":["rope_clue"],"text":"На срубе борозды от железа. К верёвке привязана бирка «Клим, звонарь». Под детским башмаком отпечатки босых ног. Они уходят от колодца, а не обрываются в нём."}],
    "trace_sluice":[{"set":["mill_trail"],"text":"За камышом виден старый водосброс мельницы. На гвозде у мостков клочок Тининого рукава. Из-за решётки доносится кашель, а ниже по течению что-то дерёт когтями доски."}],
    "raise_gate":[{"set":["gate_raised"],"text":"Рукоять поддаётся. Основная вода уходит в боковой жёлоб. На сухих сваях Сторожу труднее держать равновесие, а его панцирь из ила осыпается."}],
    "rescue_tina":[{"set":["tina_safe"],"text":"Герой освобождает Тину из решётки. Девочка кашляет, потом говорит низким чужим голосом: «Не десятого жду. Шестерых жду. Назови их». На мостках подбегает Варя и уводит дочь греться в часовню."}],
    "talk_sava":[{"set":["miller_account"],"text":"Сава кладёт молоток. «Гурда велела запереть колокольню, пока мор не пройдёт. Клим полез в обход через колодец. Я видел, как она дёрнула верёвку и опустила ворот на него. Двенадцать лет молчал. Скажи ей, что я всё видел»."}],
    "read_register":[{"set":["register_read"],"text":"В книге шесть имён без поминальной отметки. На полях запись Клима: «Гурда сняла язык, чтобы деревня не звонила при море. Сегодня попробую поднять тревогу». Следом другой рукой дописано: «Звонарь не вернулся»."}],
    "talk_tina":[{"set":["tina_voice"],"text":"Тина подносит кружку ко рту и вдруг говорит чужим басом: «Я не детей звал. Меня без имён оставили». Когда голос отпускает, девочка шепчет Варе: «Мама, я всё слышала»."}],
    "talk_gurda":[{"text":"«Язык сплавили. В колодце одна вода». Гурда глядит на зарубки на своём ключе. «В мор мы принимали решения за всех. Другого разговора не будет»."}],
    "show_evidence":[{"set":["gurda_confessed","storehouse_open"],"text":"Гурда кладёт ключ на крыльцо. «Клим хотел поднять набат. Я дёрнула верёвку. Думала, что спасаю деревню от толпы на переправе. Шесть семей после этого хоронили людей без звона. Язык под половицей, в сундуке». Она отпирает кладовую и отходит от двери."}],
    "write_testimony":[{"set":["signed_testimony"],"text":"Варя приходит на зов. Гурда пишет, что сделала с верёвкой, подписывает лист и отдаёт его герою. Варя читает до конца. «На рассвете деревня должна это услышать»."}],
    "read_orders":[{"set":["orders_read"],"text":"Под черновиками лежит приказ Гурды снять язык и запереть колокольню. На краю смазана короткая приписка: «Ворот у колодца держала я. За Клима отвечаю сама». Герой берёт распоряжение."}],
    "inspect_bell":[{"set":["bell_empty"],"text":"Язык сняли зубилом, но ось и серьга целы. Если вернуть язык, колокол снова сможет звучать. На раме вырезаны шесть имён."}],
    "address_klim":[{"set":["heard_klim"],"text":"Клим поднимает голову над водой. «Первый удар был для пожара, второй для набата. Мне нужен третий. Чтобы моих шестерых услышали хоть раз». Он разжимает ладонь, но цепь остаётся на запястье."}],
    "hear_vara":[
      {"when":{"all":["klim_defeated"]},"set":["dawn_witnessed"],"text":"Варя рассказывает Тине, что уже утро. Девочка не отзывается. «Деревня услышит, что случилось у колодца», — говорит Варя. Соседи собираются у скамьи."},
      {"set":["dawn_witnessed"],"text":"Тина сама застёгивает мокрый плащ. «Когда ударило, он отпустил мою руку». Варя берёт её за плечи. У скамьи уже стоят Сава, Гурда и соседи. Теперь они ждут, кто расскажет о той ночи."}
    ],
    "publish_truth":[{"set":["finish_story","truth_public"],"text":"На площади звучат шесть имён и свидетельство о гибели Клима. Гурда поднимается со скамьи. «Это моя рука держала ворот». Сава остаётся рядом, чтобы подтвердить её слова."}],
    "finish_quiet":[{"set":["finish_story"],"text":"Герой остаётся у скамьи с Варей и Тиной. Утром соседи закрывают старый водосброс и оставляют для семьи окно с огнём."}]
  },
  "checks": {
    "force_door":{"target":"storehouse","ability":"strength","dc":12,"success_fact":"storehouse_open","cost":{"minimum":9,"fact":"gurda_alarm","message":"Доски лопаются поперёк. Гурда слышит грохот, запирается в доме и отказывается разговаривать."}},
    "pick_lock":{"target":"storehouse","ability":"dexterity","dc":11,"tool":"thieves_tools","success_fact":"storehouse_open"},
    "freeze_lock":{"target":"storehouse","ability":"willpower","dc":11,"spell":"ray_of_frost","success_fact":"storehouse_open"},
    "rite":{"target":"well","ability":"willpower","dc":12,"success_fact":"rest_spirit","cost":{"minimum":9,"fact":"ritual_cost","message":"Клим услышал шесть имён. Последний удар отдаётся болью."}}
  },
  "encounters": {
    "fight_sluice":{
      "id":"sluice_warden","name":"Сторож затвора",
      "actor":{"strength":10,"dexterity":8,"willpower":8,"constitution":10,"hp":8,"max_hp":8,"armor_class":11},
      "reach":5,"movement":20,"damage_sides":4,"damage_bonus":0,
      "start_text":"Сторож отрывает доску от решётки и ведёт ею по настилу. Тина за решёткой, за спиной у героя сухой выход.",
      "defeat_fact":"sluice_defeated","victory_text":"Доска падает на настил. Из тела Сторожа уходит вода, остаются ил и щепки. Решётка свободна.",
      "preparation":{"when":{"all":["gate_raised"]},"movement":10,"armor_class":9}
    },
    "start_klim":{
      "id":"klim","name":"Клим",
      "actor":{"strength":12,"dexterity":10,"willpower":12,"constitution":12,"hp":12,"max_hp":12,"armor_class":11},
      "reach":5,"movement":20,"damage_sides":6,"damage_bonus":1,
      "start_text":"Клим выходит из колодца. На каждом звене цепи виден след от ногтей. «Опять глушишь звон?»",
      "defeat_fact":"klim_defeated","victory_text":"Цепь уходит на дно. Звон обрывается вместе с чужим голосом Тины."
    }
  },
  "global_events":[
    {"id":"assemble_case","conditions":{"all":["rope_clue"],"any":["miller_account","register_read"]},"effects":{"set":["case_ready"]}},
    {"id":"stop_ringing","conditions":{"any":["bell_restored","rest_spirit","klim_defeated"]},"effects":{"set":["curse_ended"]}},
    {"id":"warden_wins","conditions":{"all":["hero_fallen"],"none":["sluice_defeated"]},"effects":{"ending":"hero_defeated_sluice"}},
    {"id":"klim_wins","conditions":{"all":["hero_fallen"]},"effects":{"ending":"hero_defeated"}},
    {"id":"bells_public","conditions":{"all":["bell_restored","finish_story","truth_public"]},"effects":{"ending":"bell_rite_public"}},
    {"id":"bells_quiet","conditions":{"all":["bell_restored","finish_story"]},"effects":{"ending":"bell_rite"}},
    {"id":"names_public","conditions":{"all":["rest_spirit","finish_story","truth_public"]},"effects":{"ending":"spirit_rite_public"}},
    {"id":"names_quiet","conditions":{"all":["rest_spirit","finish_story"]},"effects":{"ending":"spirit_rite"}},
    {"id":"chain_public","conditions":{"all":["klim_defeated","finish_story","truth_public"]},"effects":{"ending":"spirit_defeated_public"}},
    {"id":"chain_quiet","conditions":{"all":["klim_defeated","finish_story"]},"effects":{"ending":"spirit_defeated"}}
  ],
  "endings":{
    "bell_rite_public":"Клим ушёл на последнем ударе. Тина пришла в себя. Наутро ключи Гурды лежат на столе у соседей. Шесть семей впервые хоронят своих по имени.",
    "bell_rite":"Клим ушёл на последнем ударе. Тина и другие дети проснулись. Когда Варя уводит дочь домой, Гурда снова вешает ключи у своей двери. О двенадцати годах молчания каждый рассказывает по-своему.",
    "spirit_rite_public":"Отпевание у колодца освобождает Клима. Язык остаётся в деревне. На рассвете жители записывают шесть имён в книгу и договариваются выслушать семьи до решения о Гурде.",
    "spirit_rite":"Клим уходит, услышав имена у воды. Тина просыпается. Сава кладёт пустой лист на поминальную книгу. Расследование той ночи пока остаётся делом нескольких свидетелей.",
    "spirit_defeated_public":"Звон прекратился, но Тина всё ещё не узнаёт Варю. После признания Гурды жители помогают семье и откладывают суд над старостой. Названные вслух имена не возвращают девочке голос.",
    "spirit_defeated":"Звон прекратился, но Тина не узнаёт Варю. Деревня винит героя, а на колодце наутро висит новый замок.",
    "hero_defeated_sluice":"Сторож оттесняет героя к воде. До Тины добраться не удалось. На открытом затворе вдруг слышен ещё один удар колокола.",
    "hero_defeated":"Клим скрывается в колодце. Звон возвращается, и на площади снова слышны босые шаги."
  },
  "messages":{
    "bell_rite":"Язык возвращён на ось. На последнем ударе на воде проступают шесть отражений и исчезают. С площади Варя зовёт героя к Тине.",
    "rite_cost":"Тина отвечает матери своим голосом, и Клим уходит, услышав имена. Отголосок обряда отнимает у героя один хит, если у него оставалось больше одного.",
    "rite_success":"После шестого имени Клим распускает цепь. Звон стихает. На площади Варя уже выводит Тину из часовни.",
    "rite_failed":"Часть имён глохнет в звоне. Клим ждёт у колодца, и обряд не завершён.",
    "door_open":"Кладовая открыта. Под половицей стоит сундук, рядом видны старые распоряжения.",
    "door_closed":"Замок выдержал. Кладовая по-прежнему закрыта."
  },
  "world_context": {
    "places": {
      "tavern":{"view":"Таверна у площади, запертые ставни.","npcs":[{"text":"Посыльный Юр у очага.","when":{"all":["met_yur"]}},{"text":"Незнакомец у очага.","when":{"none":["met_yur"]}}],"objects":[{"text":"На столе письмо Вари.","when":{"all":["letter_read"]}},{"text":"На столе запечатанное письмо.","when":{"none":["letter_read"]}}]},
      "square":{"view":"Пути к колодцу, часовне, дому Гурды и колокольне.","npcs":[{"text":"Варя ищет Тину.","when":{"none":["tina_safe"]}},{"text":"Варя вместе с Тиной на площади.","when":{"all":["curse_ended"]}}],"objects":[{"text":"У стены ящик с припасами."}]},
      "well":{"view":"Колодец и тропа к мельничному каналу.","objects":[{"text":"Именная бирка на верёвке.","when":{"all":["rope_clue"]}}],"npcs":[{"text":"Клим ждёт у воды.","when":{"all":["tina_safe","case_ready"],"none":["curse_ended"]}}]},
      "chapel":{"view":"Часовня над каналом, рядом мельничные мостки.","npcs":[{"text":"Сава у двери."},{"text":"Варя греет Тине руки.","when":{"all":["tina_safe"]}}],"objects":[{"text":"Поминальная книга на аналое."}]},
      "mill":{"view":"Настил над водой, решётка и рукоять заслонки.","npcs":[{"text":"Сторож преграждает путь к Тине.","when":{"none":["sluice_defeated"]}},{"text":"Тина за решёткой.","when":{"none":["tina_safe"]}}],"objects":[{"text":"Вода отведена в боковой жёлоб.","when":{"all":["gate_raised"]}}]},
      "gurda":{"view":"Крыльцо, кладовая с тайником под полом.","npcs":[{"text":"Гурда на крыльце.","when":{"none":["gurda_alarm"]}},{"text":"Гурда заперлась в доме.","when":{"all":["gurda_alarm"]}}],"objects":[{"text":"Кладовая заперта.","when":{"none":["storehouse_open"]}},{"text":"В открытой кладовой сундук и распоряжения.","when":{"all":["storehouse_open"],"none":["clapper_taken"]}},{"text":"Кладовая открыта, язык забран.","when":{"all":["clapper_taken"]}}]},
      "tower":{"view":"Колокол над площадью.","objects":[{"text":"Крепление цело, язык можно вернуть.","when":{"all":["bell_empty"],"none":["bell_restored"]}},{"text":"Язык на оси, колокол замолчал.","when":{"all":["bell_restored"]}}]}
    },
    "clues": [
      {"when":{"all":["rope_clue"]},"text":"У колодца найдены бирка звонаря Клима и следы Тины."},
      {"when":{"all":["tina_safe"]},"text":"Тина вытащена из затвора. Чужой голос требует назвать шесть имён."},
      {"when":{"all":["register_read"]},"text":"В книге шесть имён и запись Клима о снятом языке."},
      {"when":{"all":["miller_account"],"none":["gurda_confessed"]},"text":"Сава видел, как Гурда опустила на Клима ворот."},
      {"when":{"all":["gurda_confessed"]},"text":"Гурда утопила Клима во время мора, чтобы тот не ударил в набат."},
      {"when":{"all":["signed_testimony"]},"text":"Гурда подписала признание при Варе."},
      {"when":{"all":["orders_read"]},"text":"Найден приказ снять язык колокола и приписка Гурды о гибели Клима."}
    ],
    "issues": [
      {"when":{"all":["curse_ended","dawn_witnessed"]},"text":"Решить, что рассказать деревне о гибели Клима."},
      {"when":{"all":["curse_ended"],"none":["dawn_witnessed"]},"text":"Вернуться на площадь к Варе и Тине."},
      {"when":{"none":["rope_clue"]},"text":"Найти, куда ушла Тина. Варя видела её башмак у колодца."},
      {"when":{"all":["rope_clue"],"none":["mill_trail"]},"text":"Проследить путь Тины от колодца вдоль канала."},
      {"when":{"all":["mill_trail"],"none":["sluice_defeated"]},"text":"Добраться до Тины у мельничного затвора и одолеть Сторожа."},
      {"when":{"all":["sluice_defeated"],"none":["tina_safe"]},"text":"Вызволить Тину из решётки."},
      {"when":{"all":["tina_safe"],"none":["case_ready"]},"text":"Расспросить Саву или прочитать поминальную книгу в часовне."},
      {"when":{"all":["case_ready","tina_safe"],"none":["storehouse_open"]},"text":"Предъявить улики Гурде или найти способ открыть кладовую."},
      {"when":{"all":["storehouse_open"],"none":["clapper_taken"]},"text":"Забрать язык из тайника и узнать, что делать со звоном."},
      {"when":{"all":["clapper_taken"],"none":["curse_ended"]},"text":"Осмотреть колокол, вернуть язык и отпеть погибших."}
    ]
  },
  "narration_details": {
    "tavern":[{"id":"hearth_v5","text":"В очаге оседает полено, и по столу пробегает отсвет."}],
    "square":[{"id":"puddles_v5","text":"В лужах на площади отражаются ставни.","when":{"none":["curse_ended"]}},{"id":"dawn_v5","text":"В дальних окнах загорается свет.","when":{"all":["curse_ended"]}}],
    "well":[{"id":"rim_v5","text":"Камни по краю колодца темнее от воды."}],
    "chapel":[{"id":"wick_v5","text":"Фитиль на аналое осел в горячем воске."}],
    "mill":[{"id":"mill_runoff","text":"Под настилом скребутся ветки и сор.","when":{"none":["gate_raised","tina_safe"]}},{"id":"dry_beams","text":"С обнажившихся свай стекают полосы ила.","when":{"all":["gate_raised"]}}],
    "gurda":[{"id":"boards_v5","text":"Из-под крыльца тянет речной сыростью."}],
    "tower":[{"id":"tower_wind_v5","text":"Ветер тянет сквозь щели между досками."}]
  }
}
    $aspen$::jsonb
)
ON CONFLICT (id, version) DO NOTHING;
