package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

const opening = "Ты добираешься до сторожки на старой дороге. Дверь приоткрыта, в траве лежит сломанный фонарь, а изнутри кто-то тихо зовёт на помощь. С наступлением темноты к сторожке подступает туман."

const instructions = `Веди одиночное фэнтезийное приключение на русском. Игрок свободно описывает свои действия. Отвечай короткими сценами, показывай последствия и реплики NPC, оставляй решение за игроком. Учитывай историю разговора. Актуальная карточка персонажа имеет приоритет над старыми сообщениями. Опиши последствия в сюжете, но не объявляй, что изменил карточку персонажа. Её редактирует игрок командами CLI. Не имитируй вызов игровых инструментов.`

const commands = `/character — показать карточку персонажа
/set <поле> <значение> — изменить карточку
  name, class, level, str, dex, will, con, hp, inventory
  Примеры: /set will 13, /set hp 7/10, /set inventory кинжал, верёвка
  /set inventory - очищает инвентарь
/reset — начать сцену заново с тем же персонажем
/exit — выйти`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, in io.Reader, out, diagnostics io.Writer) int {
	flags := flag.NewFlagSet("aidm-cli", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	envPath := flags.String("env", "", "путь к файлу настроек (по умолчанию .env)")
	mode := flags.String("mode", "", "local или api (переопределяет LLM_MODE)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(diagnostics, "Неизвестный позиционный аргумент. Справка — go run . -help")
		return 2
	}
	cfg, err := loadConfig(*envPath, *mode)
	if err != nil {
		fmt.Fprintln(diagnostics, err)
		return 2
	}
	if err := play(context.Background(), newModelClient(cfg), in, out); err != nil {
		fmt.Fprintln(diagnostics, err)
		return 1
	}
	return 0
}

func play(ctx context.Context, model modelClient, in io.Reader, out io.Writer) error {
	player := defaultCharacter()
	var history []message
	fmt.Fprintf(out, "AI Dungeon Master · %s · %s\n", model.mode, terminalText(model.model))
	fmt.Fprintln(out, "Опиши действие свободным текстом. Команды — /help.")
	fmt.Fprintln(out, "\n"+opening)
	scanner := bufio.NewScanner(in)
	for {
		fmt.Fprint(out, "\nТы > ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(terminalText(scanner.Text()))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "/") {
			fields := strings.Fields(line)
			switch fields[0] {
			case "/help":
				fmt.Fprintln(out, commands)
			case "/character":
				fmt.Fprintln(out, player.display())
			case "/set":
				if len(fields) < 3 {
					fmt.Fprintln(out, "Укажи поле и значение. Пример — /set hp 7/10")
				} else if err := player.set(fields[1], strings.Join(fields[2:], " ")); err != nil {
					fmt.Fprintln(out, err)
				} else {
					fmt.Fprintln(out, player.display())
				}
			case "/reset":
				history = nil
				fmt.Fprintln(out, opening)
			case "/exit":
				return nil
			default:
				fmt.Fprintln(out, "Неизвестная команда. Список команд — /help")
			}
			continue
		}

		card, err := json.Marshal(player)
		if err != nil {
			return fmt.Errorf("не удалось подготовить карточку персонажа: %w", err)
		}
		playerMessage := message{Role: "user", Content: line}
		messages := make([]message, 0, len(history)+2)
		messages = append(messages, message{
			Role: "system", Content: instructions + "\n\nСтартовая сцена\n" + opening +
				"\n\nАктуальная карточка персонажа\n" + string(card),
		})
		messages = append(messages, history...)
		messages = append(messages, playerMessage)
		fmt.Fprintln(out, "ИИ-Мастер думает…")
		reply, err := model.chat(ctx, messages)
		if err != nil {
			fmt.Fprintf(out, "Ошибка. %s. Действие можно ввести снова.\n", err)
			continue
		}
		fmt.Fprintf(out, "\nМастер > %s\n", reply)
		if model.historyTurns > 0 {
			history = append(history, playerMessage, message{Role: "assistant", Content: reply})
			if limit := 2 * model.historyTurns; len(history) > limit {
				history = history[len(history)-limit:]
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("не удалось прочитать ввод: %w", err)
	}
	return nil
}

func terminalText(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text)
}
