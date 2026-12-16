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

	for {
		fmt.Print("Выберите класс персонажа\n\n")
		for i, v := range classes {
			fmt.Printf("[%d] %s\n", i+1, v)
		}
		fmt.Printf("\nВаш выбор: ")
		str, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		trimmedStr := strings.TrimSpace(str)
		if trimmedStr == "" {
			fmt.Println(character.ErrUnsupportedClass)
			continue
		}
		number, err := strconv.Atoi(trimmedStr)
		if err != nil {
			fmt.Println(err)
			continue
		}
		if number < 1 || number > len(classes) {
			fmt.Println(character.ErrUnsupportedClass)
			continue
		}
		return classes[number-1], nil
	}
}

func ReadCommand(reader *bufio.Reader) (Command, error) {
	for {
		fmt.Print("Введите команду: ")
		str, err := reader.ReadString('\n')
		if err != nil {
			return 0, err
		}
		trimmedStr := strings.TrimSpace(str)
		if trimmedStr == "" {
			fmt.Println(ErrUnsupportedCommand)
			continue
		}
		command, err := strconv.Atoi(trimmedStr)
		if err != nil {
			fmt.Println(err)
			continue
		}
		if command < int(Exit) || command > int(Explore) {
			fmt.Println(ErrUnsupportedCommand)
			continue
		}
		return Command(command), nil
	}
}
