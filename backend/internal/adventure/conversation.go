package adventure

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

const talkNPC = "talk_npc"

type npcAnswer struct {
	NPCs    []string `json:"npcs"`
	Text    string   `json:"text"`
	Action  string   `json:"action"`
	Aliases []string `json:"aliases"`
}

// SpeechContext is assembled from a validated speaker and the resolved action.
// The main model's topic and brief describe the player's speech, not world facts.
type SpeechContext struct {
	SpeakerID string `json:"-"`
	Name      string `json:"name"`
	Role      string `json:"role,omitempty"`
	Attitude  string `json:"attitude,omitempty"`
	Topic     string `json:"topic,omitempty"`
	Brief     string `json:"brief,omitempty"`
	Canon     string `json:"confirmed,omitempty"`
}

func addressedSpeaker(speakers []SceneTarget, input string) string {
	var target string
	for _, npc := range speakers {
		found := containsAny(input, normalized(npc.Name))
		for _, alias := range npc.Aliases {
			found = found || containsAny(input, normalized(alias))
		}
		if !found {
			continue
		}
		if target != "" && target != npc.ID {
			return ""
		}
		target = npc.ID
	}
	return target
}

func (s *Story) resolveIntent(scene Scene, location string, decision Decision, input string) Decision {
	text := normalized(input)
	question := strings.Contains(input, "?") ||
		containsAny(text, "спрашива", "спросить", "расскажи", "скажите", "подскажи", "где ", "куда ", "почему ")
	routeQuestion := containsAny(text, "мельниц") && containsAny(text, "где ", "как дойти", "как пройти", "как попасть", "покажи дорогу")
	if _, known := s.NPCAnswers["mill"]; s.Metadata.ID == ID && routeQuestion && known {
		decision.Topic = "mill"
		if id := addressedSpeaker(scene.Speakers, text); id != "" {
			decision.TargetID = id
		} else if decision.TargetID == "" && location == "tavern" && !containsAny(text, "тин", "гурд", "варя", "варю", "клим", "сав") {
			decision.TargetID = "innkeeper"
		}
		if decision.TargetID != "" {
			decision.Action = talkNPC
			return decision
		}
	}
	if _, known := s.NPCAnswers["lodging"]; s.Metadata.ID == ID && known && location == "tavern" && question &&
		containsAny(text, "переночев", "ночлег", "комнат") {
		id := addressedSpeaker(scene.Speakers, text)
		if id == "" && containsAny(text, "хозяин", "комнат", "ночлег") {
			id = "innkeeper"
		}
		if id != "" {
			decision.Action, decision.TargetID, decision.Topic = talkNPC, id, "lodging"
			return decision
		}
	}
	if hasOption(scene, tavernDrink) && !IsAttackAction(decision.Action) {
		if action := beerIntent(text, question); action != "" {
			decision.Action = action
			if action == tavernStatus && containsAny(text, "трактирщик", "хозяин") {
				decision.TargetID = "innkeeper"
			}
			return decision
		}
	}
	if question && !hasOption(scene, decision.Action) && !IsAttackAction(decision.Action) {
		if id := addressedSpeaker(scene.Speakers, text); id != "" {
			decision.Action, decision.TargetID = talkNPC, id
		}
	}
	if decision.Action == talkNPC {
		if containsAny(text, "переночев", "ночлег", "комнат") {
			decision.Topic = "lodging"
		}
		for _, option := range scene.Options {
			for topic, answer := range s.NPCAnswers {
				if answer.Action == option.ID && slices.Contains(answer.NPCs, decision.TargetID) &&
					containsAny(text, answer.Aliases...) {
					decision.Action, decision.Topic = option.ID, topic
					return decision
				}
			}
		}
		return decision
	}
	if scene.Opponent != "" {
		return combatIntent(scene, decision, text)
	}
	if s.Metadata.ID == ID && hasOption(scene, "follow_mill") && !question &&
		!containsAny(text, "не иду", "не хочу идти", "не пойду", "отхожу от", "возвращаюсь от") &&
		containsAny(text, "мельниц", "к каналу", "вдоль канал", "по следам", "по нижней тропе", "на кашель") &&
		containsAny(text, "иду", "пойду", "ищу", "искать", "отправля", "направля", "следую", "спускаюсь", "шагаю") {
		if !hasOption(scene, decision.Action) || (decision.Action != "go_mill" && decision.Action != "trace_sluice") {
			decision.Action = "follow_mill"
		}
	}
	return decision
}

func containsAny(text string, options ...string) bool {
	return slices.ContainsFunc(options, func(option string) bool { return option != "" && strings.Contains(text, option) })
}

func (s *Story) speech(location string, state *game.State, decision Decision, canon string) *SpeechContext {
	for _, npc := range s.presentNPCs(location, state) {
		if decision.Action == talkNPC {
			if npc.ID != decision.TargetID {
				continue
			}
			if answer, ok := s.NPCAnswers[decision.Topic]; ok && slices.Contains(answer.NPCs, npc.ID) {
				canon = npc.Name + " говорит: «" + strings.TrimSuffix(answer.Text, ".") + "»."
			}
		} else if decision.Action == tavernStatus {
			if npc.ID != "innkeeper" || decision.TargetID != npc.ID {
				continue
			}
		} else if !slices.Contains(npc.Dialogue, decision.Action) ||
			(!strings.HasPrefix(decision.Action, "talk_") &&
				!slices.Contains([]string{"address_klim", "show_evidence", "write_testimony", "hear_vara"}, decision.Action)) {
			continue
		}
		attitude := ""
		if npc.ID == "innkeeper" && state.World.Facts["tavern_brawl"] {
			attitude = "После потасовки держится настороженно и отказывается наливать."
		}
		if state.Mode == "combat" {
			attitude = strings.TrimSpace(attitude + " В сцене идёт бой.")
		}
		return &SpeechContext{
			SpeakerID: npc.ID, Name: npc.Name, Role: npc.Role, Attitude: attitude,
			Topic: decision.Topic, Brief: decision.Address, Canon: canon,
		}
	}
	return nil
}

func ComposeSpeech(result Outcome, text string) Narration {
	speech := result.Speech
	text = strings.Trim(strings.TrimSpace(text), "«»\"")
	if text == "" || repeatsSpeech(speech.Canon, text) {
		if speech.Canon != "" {
			return Narration{Text: speech.Canon}
		}
		text = "Мне нечего добавить."
	}
	return Narration{Text: SpeechPrefix(*speech) + text + "»"}
}

func repeatsSpeech(canon, text string) bool {
	if canon == "" {
		return false
	}
	words := func(text string) []string {
		return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) })
	}
	known := words(canon)
	var overlap, total int
	for _, word := range words(text) {
		if utf8.RuneCountInString(word) >= 4 {
			total++
			if slices.Contains(known, word) {
				overlap++
			}
		}
	}
	return total >= 3 && overlap*4 >= total*3
}

func SpeechPrefix(speech SpeechContext) string {
	if speech.Canon != "" {
		return speech.Canon + "\n\n«"
	}
	return speech.Name + " говорит: «"
}
