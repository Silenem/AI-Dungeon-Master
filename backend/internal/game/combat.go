package game

import (
	items "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
)

type Opponent struct {
	ID                string
	Name              string
	Actor             Actor
	Reach             int
	Movement          int
	Damage            items.Dice
	DamageBonus       int
	StartingDistance  int
	WeaponID          string
	WeaponProficiency int
	Unarmed           bool
}

func (r Resolver) StartCombat(s *State, enemy Opponent) Result {
	if s.Mode == "combat" {
		return Rejected("already_in_combat", "Этот бой уже начался.")
	}
	if enemy.ID == s.HeroID || !ValidID(enemy.ID) || enemy.Actor.HP <= 0 {
		return Rejected("invalid_target", "Противник недоступен.")
	}
	if previous := s.World.Actors[enemy.ID]; previous != nil {
		if previous.HP <= 0 {
			return Rejected("invalid_target", "Противник больше не может сражаться.")
		}
		enemy.Actor = *previous
	}
	if s.World.Actors == nil {
		s.World.Actors = make(map[string]*Actor)
	}
	if s.World.DistanceFeet == nil {
		s.World.DistanceFeet = make(map[string]int)
	}
	s.Mode = "combat"
	s.World.Actors[enemy.ID] = &enemy.Actor
	s.Combat = &domain.Combat{Round: 1, DistanceZones: map[string]string{}}
	distance := enemy.StartingDistance
	if distance <= 0 {
		distance = 20
	}
	s.setCombatDistance(enemy.ID, distance)
	heroBonus := s.Hero.Attributes.Modifier(s.Hero.Dexterity)
	enemyBonus := enemy.Actor.Attributes.Modifier(enemy.Actor.Dexterity)
	heroRoll := r.dice("initiative", s.HeroID, items.Dice{Count: 1, Sides: 20}, []Modifier{{SourceID: "dexterity", Value: heroBonus}})
	enemyRoll := r.dice("initiative", enemy.ID, items.Dice{Count: 1, Sides: 20}, []Modifier{{SourceID: "dexterity", Value: enemyBonus}})
	result := Result{Status: StatusResolved, Outcome: "combat_started", Rolls: []Roll{heroRoll, enemyRoll}}
	if enemyRoll.Total > heroRoll.Total {
		s.Combat.InitiativeOrder = []string{enemy.ID, s.HeroID}
		r.opponentTurn(s, enemy, &result)
	} else {
		s.Combat.InitiativeOrder = []string{s.HeroID, enemy.ID}
	}
	s.beginHeroTurn()
	return result
}

func (r Resolver) MoveInCombat(s *State, enemyID string, toward bool) Result {
	if s.Combat == nil || s.Combat.ActiveActorID != s.HeroID || s.Combat.MovementLeft <= 0 {
		return Rejected("movement_unavailable", "На этом ходу движение недоступно.")
	}
	from, _ := s.distance(enemyID)
	to := from
	switch {
	case toward:
		to = max(5, from-s.Combat.MovementLeft)
	case from < 20:
		to = min(20, from+s.Combat.MovementLeft)
	default:
		to = min(60, from+s.Combat.MovementLeft)
	}
	travel := max(to-from, from-to)
	if travel == 0 {
		return Rejected("same_distance", "Позиция уже достигнута.")
	}
	s.Combat.MovementLeft -= travel
	s.setCombatDistance(enemyID, to)
	return Result{Status: StatusResolved, Outcome: "moved", Changes: []Change{{Kind: "distance", TargetID: enemyID, Amount: to}}}
}

func (r Resolver) EndCombatTurn(s *State, enemy Opponent) Result {
	if s.Combat == nil || s.Combat.ActiveActorID != s.HeroID {
		return Rejected("wrong_turn", "Ход героя уже завершён.")
	}
	result := Result{Status: StatusResolved, Outcome: "turn_ended"}
	r.opponentTurn(s, enemy, &result)
	s.Combat.Round++
	s.beginHeroTurn()
	return result
}

func (s *State) beginHeroTurn() {
	s.Combat.ActiveActorID = s.HeroID
	s.Combat.MovementLeft = 30
	s.Combat.ActionAvailable = s.Hero.HP > 0
	// No level-one class in this encounter has an available bonus action.
	s.Combat.BonusActionAvailable = false
}

func (r Resolver) opponentTurn(s *State, enemy Opponent, result *Result) {
	s.Combat.ActiveActorID = enemy.ID
	distance, _ := s.distance(enemy.ID)
	if distance > enemy.Reach {
		distance = max(enemy.Reach, distance-enemy.Movement)
		s.setCombatDistance(enemy.ID, distance)
		result.Changes = append(result.Changes, Change{Kind: "distance", TargetID: enemy.ID, Amount: distance})
	}
	if distance > enemy.Reach {
		result.Message = enemy.Name + " приближается, но пока не достаёт до героя."
		return
	}
	target, _ := s.vitals(s.HeroID)
	attack := r.opponentAttack(target, enemy)
	result.Rolls = append(result.Rolls, attack.Rolls...)
	result.Changes = append(result.Changes, attack.Changes...)
	strike := " атакует"
	if enemy.Unarmed {
		strike = " бьёт кулаком"
	}
	result.Message = enemy.Name + strike + " и промахивается."
	if attack.Outcome != "miss" {
		result.Message = enemy.Name + strike + " и попадает."
	}
}

func (r Resolver) opponentAttack(target vitals, enemy Opponent) Result {
	if enemy.Unarmed {
		return r.unarmedAttack(target, enemy.Actor.Attributes)
	}
	if item, ok := items.LookupItem(enemy.WeaponID); ok && item.Weapon != nil && item.Weapon.Melee {
		ability, bonus, valid := weaponBonus(&Hero{Attributes: enemy.Actor.Attributes}, item.ID, item.Weapon.AttackStats, "")
		if valid {
			return r.resolveAttack(target, ability,
				[]Modifier{{SourceID: ability, Value: bonus}, {SourceID: "proficiency", Value: enemy.WeaponProficiency}},
				[]Modifier{{SourceID: ability, Value: bonus}}, item.Weapon.Damage, item.Weapon.DamageType, false)
		}
	}
	strength := enemy.Actor.Attributes.Modifier(enemy.Actor.Strength)
	return r.resolveAttack(target, "strength",
		[]Modifier{{SourceID: enemy.ID, Value: strength}},
		[]Modifier{{SourceID: enemy.ID, Value: enemy.DamageBonus}}, enemy.Damage, "bludgeoning", false)
}

func (s *State) setCombatDistance(enemyID string, distance int) {
	key := s.HeroID + ":" + enemyID
	s.World.DistanceFeet[key] = distance
	zone := "far"
	switch {
	case distance <= 5:
		zone = "adjacent"
	case distance <= 30:
		zone = "near"
	}
	s.Combat.DistanceZones[key] = zone
}
