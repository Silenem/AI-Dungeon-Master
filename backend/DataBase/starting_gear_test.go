package domain

import "testing"

func TestStartingGearUsesItemDefinitions(t *testing.T) {
	kits := []struct {
		class, body, mainHand string
	}{
		{ClassFighter, "scale_mail", "spear"},
		{ClassRanger, "leather_armor", "longbow"},
		{ClassMystic, "common_clothes", "quarterstaff"},
	}
	for _, kit := range kits {
		t.Run(kit.class, func(t *testing.T) {
			gear := newStartingGear(kit.class)
			items := make(map[string]ItemInstance)
			for _, item := range gear.Inventory {
				def, ok := LookupItem(item.ItemDefID)
				if !ok || def.ID != item.ItemDefID || def.Name == "" {
					t.Fatalf("item %q has no definition", item.ItemDefID)
				}
				items[item.ItemDefID] = item
			}
			if len(gear.Equipment) != 2 || gear.Equipment["body"] != items[kit.body].InstanceID ||
				gear.Equipment["main_hand"] != items[kit.mainHand].InstanceID {
				t.Fatalf("unexpected starting equipment: %+v", gear)
			}
			if kit.class == ClassRanger && items["arrow"].Quantity != 20 {
				t.Fatalf("ranger arrows = %d, want 20", items["arrow"].Quantity)
			}
		})
	}
}

func TestDisplayLegacyItemWithoutDefinition(t *testing.T) {
	item := displayItem("legacy:Старинный компас", 1)
	if item.Name != "Старинный компас" || item.ID != "legacy:Старинный компас" || item.Quantity != 1 {
		t.Fatalf("legacy item changed on display: %+v", item)
	}
}
