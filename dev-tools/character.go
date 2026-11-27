package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type character struct {
	Name         string `json:"имя"`
	Class        string `json:"класс"`
	Level        int    `json:"уровень"`
	Strength     int    `json:"сила"`
	Dexterity    int    `json:"ловкость"`
	Will         int    `json:"воля"`
	Constitution int    `json:"телосложение"`
	HP           int    `json:"здоровье"`
	MaxHP        int    `json:"максимум здоровья"`
	Inventory    string `json:"инвентарь"`
}

func defaultCharacter() character {
	return character{
		Name: "Мира", Class: "Следопыт", Level: 1,
		Strength: 10, Dexterity: 10, Will: 10, Constitution: 10,
		HP: 10, MaxHP: 10, Inventory: "короткий лук, кинжал, плащ",
	}
}

func (c character) display() string {
	return fmt.Sprintf("%s · %s · уровень %d · здоровье %d/%d\n"+
		"Сила %d · Ловкость %d · Воля %d · Телосложение %d\nИнвентарь: %s",
		c.Name, c.Class, c.Level, c.HP, c.MaxHP,
		c.Strength, c.Dexterity, c.Will, c.Constitution, fallback(c.Inventory, "пусто"))
}

func (c *character) set(field, value string) error {
	switch field {
	case "name":
		c.Name = value
	case "class":
		c.Class = value
	case "inventory":
		c.Inventory = value
		if value == "-" {
			c.Inventory = ""
		}
	case "hp":
		current, maximum, ok := strings.Cut(value, "/")
		hp, hpErr := strconv.Atoi(current)
		maxHP, maxErr := strconv.Atoi(maximum)
		if !ok || hpErr != nil || maxErr != nil || hp < 0 || maxHP < 1 || hp > maxHP {
			return errors.New("здоровье задаётся как текущие/максимальные, например /set hp 7/10")
		}
		c.HP, c.MaxHP = hp, maxHP
	default:
		stats := map[string]*int{
			"level": &c.Level, "str": &c.Strength, "dex": &c.Dexterity,
			"will": &c.Will, "con": &c.Constitution,
		}
		stat, ok := stats[field]
		if !ok {
			return errors.New("неизвестное поле. Список полей — /help")
		}
		maximum := 30
		if field == "level" {
			maximum = 20
		}
		score, err := strconv.Atoi(value)
		if err != nil || score < 1 || score > maximum {
			return fmt.Errorf("%s: укажите целое число от 1 до %d", field, maximum)
		}
		*stat = score
	}
	return nil
}
