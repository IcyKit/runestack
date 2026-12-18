package ui

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"terminal-rpg/internal/character"
)

func ReadName(reader *bufio.Reader) (string, error) {
	for {
		fmt.Print("Введите имя персонажа: ")
		str, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		trimmedStr := strings.TrimSpace(str)
		if trimmedStr == "" {
			fmt.Println(character.ErrUnsupportedName)
			continue
		}
		return trimmedStr, nil
	}
}

func ReadClass(reader *bufio.Reader) (character.Class, error) {
	classes := []character.Class{
		character.Warrior,
		character.Mage,
		character.Rogue,
	}
	fmt.Println("Выберите ваш класс")
	for i, v := range classes {
		fmt.Printf("[%d] %s\n", i+1, v)
	}
	class, err := readNumber(reader, "Введите число: ", 1, len(classes))
	if err != nil {
		return "", err
	}
	return classes[class-1], nil
}

func ReadCommand(reader *bufio.Reader) (Command, error) {
	command, err := readNumber(reader, "Введите команду: ", int(Exit), int(Rest))
	if err != nil {
		return Exit, err
	}
	return Command(command), nil
}

func readNumber(reader *bufio.Reader, prompt string, minValue, maxValue int) (int, error) {
	for {
		fmt.Print(prompt)
		str, err := reader.ReadString('\n')
		if err != nil {
			return 0, err
		}
		trimmedStr := strings.TrimSpace(str)
		if trimmedStr == "" {
			continue
		}
		number, err := strconv.Atoi(trimmedStr)
		if err != nil {
			continue
		}
		if number < minValue || number > maxValue {
			continue
		}
		return number, nil
	}
}

func ReadInventoryChoice(reader *bufio.Reader, itemCount int) (int, error) {
	return readNumber(reader, "Выберите предмет: ", 0, itemCount)
}

func ReadItemAction(reader *bufio.Reader) (ItemAction, error) {
	action, err := readNumber(reader, "Действие: ", int(Back), int(Drop))
	if err != nil {
		return 0, err
	}
	return ItemAction(action), nil
}
