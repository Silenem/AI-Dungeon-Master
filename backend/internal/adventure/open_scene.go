package adventure

import (
	"slices"
	"strings"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

const Improvised = "improvised"

func addOpenSceneOptions(scene *Scene, location string) {
	switch location {
	case "tavern":
		scene.Options = append(scene.Options,
			Option{"tavern_drink", "Заказываю пиво и остаюсь в таверне"},
			Option{"tavern_brawl", "Затеваю драку в таверне"})
		if hasOption(*scene, "read_letter") {
			scene.Options = append(scene.Options, Option{"read_letter_brawl", "Открываю письмо, затем затеваю драку в таверне"})
		}
	case "square":
		scene.Options = append(scene.Options, Option{"call_tina", "Зову Тину на площади"})
	case "well":
		scene.Options = append(scene.Options, Option{"lower_rope", "Опускаю верёвку в колодец"})
	}
}

func hasOption(scene Scene, action string) bool {
	return slices.ContainsFunc(scene.Options, func(option Option) bool { return option.ID == action })
}

func localIntent(scene Scene, input string) string {
	has := func(terms ...string) bool {
		return slices.ContainsFunc(terms, func(term string) bool { return strings.Contains(input, term) })
	}
	brawl := has("драк", "бью", "ударяю", "ударить", "отобрать", "нападаю")
	read := has("письм") && has("открыва", "вскрыва", "чита") && !has("игнор", "не обращ", "не чита", "не вскрыв", "не открыв")
	switch {
	case read && brawl && hasOption(scene, "read_letter_brawl"):
		return "read_letter_brawl"
	case brawl && hasOption(scene, "tavern_brawl"):
		return "tavern_brawl"
	case hasOption(scene, "tavern_drink") && has("пиво", "пива", "эль", "набух", "напива", "напить", "выпить") &&
		!has("бочк", "выхожу", "ухожу", "не пью", "не пить", "не заказыва"):
		return "tavern_drink"
	case read && hasOption(scene, "read_letter"):
		return "read_letter"
	case hasOption(scene, "call_tina") && has("тин") && has("крич", "зову", "позвать", "крик"):
		return "call_tina"
	case hasOption(scene, "go_well") && has("колод") && has("иду", "идти", "направля", "подхож"):
		return "go_well"
	case hasOption(scene, "lower_rope") && has("верёв", "верев") && has("спуска", "опуска"):
		return "lower_rope"
	case hasOption(scene, "go_mill") && has("иду", "направля") && has("кашел", "кашл", "мельниц"):
		return "go_mill"
	case hasOption(scene, "attack_unarmed") && brawl && has("кулак", "без оружия", "пинаю"):
		return "attack_unarmed"
	}
	return ""
}

func (s *Story) applyOpenScene(state *game.State, progress *domain.AdventureProgress, resolver game.Resolver, action, input string) (game.Result, string, bool) {
	facts := state.World.Facts
	outcome := game.Result{Status: game.StatusResolved, Outcome: "applied"}
	switch action {
	case "tavern_drink":
		if npcDefeated(state, "innkeeper") {
			result, message := rejected("tavern_closed", "За стойкой сейчас некому налить пива.")
			return result, message, true
		}
		if facts["tavern_brawl"] {
			result, message := rejected("tavern_refusal", "После потасовки хозяин убирает кружку и отказывается наливать.")
			return result, message, true
		}
		if facts["tavern_drink"] {
			facts["tavern_lingered"] = true
			return outcome, "Хозяин подливает пива. Ты остаёшься у стойки; за окнами дождь становится сильнее.", true
		}
		facts["tavern_drink"] = true
		return outcome, "Хозяин ставит перед тобой кружку. Пиво горчит и пахнет дымом. Ты остаёшься у стойки.", true
	case "read_letter_brawl", "tavern_brawl":
		prefix := ""
		if action == "read_letter_brawl" {
			readResult, letter := s.apply(state, progress, resolver, "read_letter", input)
			if readResult.Status != game.StatusResolved {
				return readResult, letter, true
			}
			prefix = letter + "\n\n"
		}
		if facts["tavern_brawl"] {
			return outcome, prefix + "Посетители держатся на расстоянии, хозяин заслоняет проход к стойке. Незнакомец отступает к двери.", true
		}
		facts["tavern_brawl"] = true
		return outcome, prefix + "При попытке затеять драку скрипит отодвинутый стол. Незнакомец отшатывается, хозяин встаёт между вами и прекращает разливать пиво.", true
	case "call_tina":
		if facts["tina_safe"] {
			return outcome, "Твой голос слышен за площадью. Отсюда ответа нет.", true
		}
		if facts["square_called_tina"] {
			return outcome, "Ты зовёшь ещё раз. За приоткрытой ставней тихо; Тина не отзывается.", true
		}
		facts["square_called_tina"] = true
		return outcome, "Ты зовёшь Тину. За ближайшим окном приоткрывается ставня, но на зов никто не отзывается.", true
	case "lower_rope":
		if facts["well_rope_lowered"] {
			return outcome, "Ты подаёшь верёвку глубже. Она всё ещё свободна; с другого конца никто не тянет.", true
		}
		facts["well_rope_lowered"] = true
		return outcome, "Ты опускаешь верёвку. Снизу слышен всплеск, потом верёвка провисает. Сверху не видно, за что её можно зацепить.", true
	}
	return game.Result{}, "", false
}

func (s *Story) resolveUnlisted(state *game.State, location, action, input string) (game.Result, string) {
	message := s.Locations[location].describe(state.World.Facts)
	switch {
	case state.Mode == "combat":
		message = "Действие не получилось в текущем бою. Твоя очередь и доступные действия остались прежними."
	case strings.Contains(normalized(input), "бензин"):
		message = "Ничего похожего на бензин в этой сцене у тебя под рукой нет. " + message
	case location == "well" && strings.Contains(normalized(input), "девочк"):
		message = "У колодца девочки не видно. " + message
	case action == "improvise":
		switch {
		case strings.Contains(normalized(input), "осматри"):
			return game.Result{Status: game.StatusResolved, Outcome: Improvised}, message
		default:
			return game.Result{Status: game.StatusResolved, Outcome: Improvised}, "Обстановка пока не меняется. " + message
		}
	}
	return game.Clarify("scene_limit", message), message
}
