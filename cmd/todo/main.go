// Command todo — точка входа менеджера задач, сквозного проекта домашних
// заданий курса Go Basic.
package main

import (
	"bufio"
	"fmt"
	"os"
)

const size = 3

var (
	taskID     = [size]int{1, 2, 3}
	taskName   = [size]string{"Первая задача", "Вторая задача", "Третья задача"}
	taskStatus = [size]string{"новая", "в работе", "завершена"}
)

func printByStatus(scanner *bufio.Scanner) {
	// scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("Выберите статус задачи")
		if !scanner.Scan() {
			break
		}
		status := scanner.Text()
		switch status {
		case "новая":
			fmt.Println("---------------------------------------------------------------")
			fmt.Printf("%-4d %-20s %-20s\n", taskID[0], taskName[0], taskStatus[0])
			fmt.Println("---------------------------------------------------------------")
			return
		case "в работе":
			fmt.Println("---------------------------------------------------------------")
			fmt.Printf("%-4d %-20s %-20s\n", taskID[1], taskName[1], taskStatus[1])
			fmt.Println("---------------------------------------------------------------")
			return
		case "завершена":
			fmt.Println("---------------------------------------------------------------")
			fmt.Printf("%-4d %-20s %-20s\n", taskID[2], taskName[2], taskStatus[2])
			fmt.Println("---------------------------------------------------------------")
			return
		default:
			fmt.Printf("Неизвестный статус %q, посмотреть список возможных статусов можно в главном меню в списке всех задач\n", status)
			return
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("ошибка при чтении: %q\n", err)
	}
}

func printAllTasks() {
	fmt.Println("---------------------------------------------------------------")
	for i := range size {
		fmt.Printf("%-4d %-20s %-20s\n", taskID[i], taskName[i], taskStatus[i])
	}
	fmt.Println("---------------------------------------------------------------")
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("Выберите действие: 1 - показать все задачи, 2 - фильтровать задачи по статусу, 3 - выйти")
		if !scanner.Scan() {
			break
		}
		command := scanner.Text()
		switch command {
		case "1":
			printAllTasks()
		case "2":
			printByStatus(scanner)
		case "3":
			fmt.Println("Выход")
			return
		default:
			fmt.Printf("Неизвестная команда %q. Список возможных команд: 1, 2, 3\n", command)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("ошибка при чтении: %q\n", err)
	}
}
