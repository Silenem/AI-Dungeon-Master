INSERT INTO scenarios (id, version, title, opening, description, definition)
SELECT id, 3, title, opening, description,
       jsonb_set(definition, '{dialogue}', (definition->'dialogue') || (patch->'dialogue'))
       || jsonb_build_object('narration_details', patch->'narration_details')
FROM scenarios
CROSS JOIN (SELECT $voice$
{
  "narration_details": {
    "tavern": [
      {"id":"hearth","text":"В очаге оседает полено, и по столу пробегает отсвет."},
      {"id":"cloak","text":"С мокрого плаща незнакомца всё ещё капает на пол."},
      {"id":"rain","text":"За ставнями стучит дождь. В таверне слышно каждое слово."}
    ],
    "square": [
      {"id":"stone","text":"Глухой звон перекатывается по мокрым камням площади."},
      {"id":"lantern","text":"Свет из окон таверны быстро теряется на пустой площади."},
      {"id":"paths","text":"На перекрёстке дорожек сильнее всего слышен колокол."},
      {"id":"open_door","when":{"all":["storehouse_open","clapper_taken"]},"text":"У дома Гурды всё ещё открыта дверь кладовой."}
    ],
    "well": [
      {"id":"rim","text":"Камни по краю колодца темнее от воды.",
        "when":{"none":["klim_called"]}},
      {"id":"rope","text":"С мокрой верёвки срываются капли и отдаются эхом в глубине.",
        "when":{"none":["klim_called"]}},
      {"id":"scratches","text":"В глубоких царапинах на срубе ещё блестит вода.",
        "when":{"all":["rope_clue"],"none":["klim_called"]}},
      {"id":"echo","text":"Звон с колокольни глохнет в сыром воздухе у воды.",
        "when":{"none":["klim_called"]}},
      {"id":"chain","text":"Мокрые звенья цепи блестят в темноте.",
        "when":{"all":["klim_called"]}},
      {"id":"combat_ground","text":"Вокруг колодца скользкие мокрые камни.",
        "when":{"all":["klim_called"]}},
      {"id":"combat_ring","text":"Глухой звон ещё слышен сквозь шум схватки.",
        "when":{"all":["klim_called"]}}
    ],
    "gurda": [
      {"id":"threshold","text":"На нижней ступени крыльца стоит вода."},
      {"id":"silence","text":"В паузах слышен только звон с колокольни."},
      {"id":"boards","text":"Из приоткрытой кладовой тянет сыростью.",
        "when":{"all":["storehouse_open"]}},
      {"id":"latch","text":"На дужке висячего замка поблёскивают капли.",
        "when":{"none":["storehouse_open"]}}
    ],
    "tower": [
      {"id":"stairs","text":"Ступени поскрипывают, а в тёмных балках оседает пыль."},
      {"id":"beam","text":"У потолка видна пыль, поднятая дрожью колокола."},
      {"id":"axis","text":"При осмотре хорошо видны следы инструмента на оси.",
        "when":{"all":["bell_empty"]}}
    ]
  },
  "dialogue": {
    "talk_stranger":[{"text":"Незнакомец отвечает вполголоса: «Как ударит колокол, Тина опять пойдёт к воде. Прочти письмо. Я больше никого просить не могу»."}],
    "read_letter":[{"set":["letter_read"],"text":"В письме всего две строки: «После звона дети идут к колодцу. Пожалуйста, помогите Тине до следующего удара»."}],
    "talk_tina":[{"set":["tina_voice"],"text":"Тина отвечает голосом утопленника: «Девять. Десять. Их оставили без отпевания. Дозвони, слышишь?»"}],
    "talk_gurda":[
      {"when":{"all":["gurda_alarm"]},"text":"После взлома Гурда отказывается говорить."},
      {"when":{"all":["gurda_confessed"]},"text":"Гурда отступает от двери. «Я сказала, где искать. Верни им звон»."},
      {"text":"Гурда отвечает коротко: «Язык сплавили. В колодце одна вода. Детей уводи оттуда»."}
    ],
    "show_evidence":[
      {"when":{"all":["gurda_alarm"]},"text":"Гурда слышала, как выломали дверь, и перестала разговаривать. Кладовая открыта."},
      {"set":["evidence_presented"],"text":"Гурда отводит взгляд. «В мор он хотел ударить в набат. Я утопила Клима. Язык под половицей, в сундуке». Она отпирает кладовую."}
    ]
  }
}
$voice$::jsonb AS patch) AS additions
WHERE id = 'aspen-ford' AND version = 2
ON CONFLICT (id, version) DO NOTHING;
