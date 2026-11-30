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
	id, slot string
	quantity int
}

var starterItems = map[string][]starterItem{
	ClassFighter: {{"scale_mail", "body", 1}, {"spear", "main_hand", 1}},
	ClassRanger:  {{"leather_armor", "body", 1}, {"longbow", "main_hand", 1}, {"quiver", "", 1}, {"arrow", "", 20}, {"shortsword", "", 1}},
	ClassMystic:  {{"common_clothes", "body", 1}, {"quarterstaff", "main_hand", 1}},
}

var itemNames = map[string]string{
	"scale_mail": "Чешуйчатый доспех", "spear": "Копьё",
	"leather_armor": "Кожаный доспех", "longbow": "Длинный лук",
	"arrow": "Стрелы", "quiver": "Колчан", "shortsword": "Короткий меч",
	"common_clothes": "Обычная одежда", "quarterstaff": "Боевой посох",
}

func newStartingGear(classID string) StartingGear {
	gear := StartingGear{Inventory: make([]ItemInstance, 0, len(starterItems[classID])), Equipment: make(map[string]uuid.UUID)}
	for _, item := range starterItems[classID] {
		id := uuid.New()
		gear.Inventory = append(gear.Inventory, ItemInstance{InstanceID: id, ItemDefID: item.id, Quantity: item.quantity})
		if item.slot != "" {
			gear.Equipment[item.slot] = id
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
	name := itemNames[id]
	if name == "" {
		name = strings.TrimPrefix(id, "legacy:")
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
