package domain

import (
	"strings"

	"github.com/google/uuid"
)

type ItemInstance struct {
	InstanceID uuid.UUID `json:"instance_id"`
	ItemDefID  string    `json:"item_def_id"`
	Quantity   int       `json:"quantity"`
}

type StartingGear struct {
	Inventory []ItemInstance       `json:"inventory"`
	Equipment map[string]uuid.UUID `json:"equipment"`
}

type starterItem struct {
	id       string
	quantity int
	equipped bool
}

var starterItems = map[string][]starterItem{
	ClassFighter: {
		{id: "scale_mail", quantity: 1, equipped: true},
		{id: "spear", quantity: 1, equipped: true},
	},
	ClassRanger: {
		{id: "leather_armor", quantity: 1, equipped: true},
		{id: "longbow", quantity: 1, equipped: true},
		{id: "quiver", quantity: 1},
		{id: "arrow", quantity: 20},
		{id: "shortsword", quantity: 1},
	},
	ClassMystic: {
		{id: "common_clothes", quantity: 1, equipped: true},
		{id: "quarterstaff", quantity: 1, equipped: true},
	},
}

func newStartingGear(classID string) StartingGear {
	gear := StartingGear{Inventory: make([]ItemInstance, 0, len(starterItems[classID])), Equipment: make(map[string]uuid.UUID)}
	for _, item := range starterItems[classID] {
		id := uuid.New()
		gear.Inventory = append(gear.Inventory, ItemInstance{InstanceID: id, ItemDefID: item.id, Quantity: item.quantity})
		if def, ok := LookupItem(item.id); item.equipped && ok && def.Equipment != nil {
			gear.Equipment[def.Equipment.Slot] = id
		}
	}
	return gear
}

type ItemDisplay struct {
	ID       string `json:"item_def_id"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

func displayItem(id string, quantity int) ItemDisplay {
	name := strings.TrimPrefix(id, "legacy:")
	if def, ok := LookupItem(id); ok {
		name = def.Name
	}
	return ItemDisplay{ID: id, Name: name, Quantity: quantity}
}

func (g StartingGear) Display() []ItemDisplay {
	result := make([]ItemDisplay, 0, len(g.Inventory))
	for _, item := range g.Inventory {
		result = append(result, displayItem(item.ItemDefID, item.Quantity))
	}
	return result
}

type ClassPreview struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Stats        Attributes    `json:"stats"`
	MaxHP        int           `json:"max_hp"`
	ArmorClass   int           `json:"armor_class"`
	StartingGear []ItemDisplay `json:"starting_gear"`
}

func ClassName(id string) string {
	switch id {
	case ClassFighter:
		return "Боец"
	case ClassRanger:
		return "Следопыт"
	case ClassMystic:
		return "Мистик"
	default:
		return id
	}
}

func ClassCatalog() []ClassPreview {
	catalog := make([]ClassPreview, 0, 3)
	for _, id := range []string{ClassFighter, ClassRanger, ClassMystic} {
		stats, _ := defaultClassStats(id)
		c := Character{ClassID: id, Level: 1, Stats: stats}
		gear := make([]ItemDisplay, 0, len(starterItems[id]))
		for _, item := range starterItems[id] {
			gear = append(gear, displayItem(item.id, item.quantity))
		}
		catalog = append(catalog, ClassPreview{
			ID: id, Name: ClassName(id), Stats: stats, MaxHP: c.MaxHP(), ArmorClass: c.BaseAC(false), StartingGear: gear,
		})
	}
	return catalog
}
