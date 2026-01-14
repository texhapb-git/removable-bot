package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"removable-bot/internal/config"
	"strconv"
	"strings"

	"github.com/go-telegram/bot"
)

func main() {
	ctx := context.Background()

	token := config.GetBotToken()
	if token == "" {
		log.Fatal("BOT_TOKEN не установлен")
	}

	b, err := bot.New(token)
	if err != nil {
		log.Fatal(err)
	}

	groups := config.GetGroups()

	// Цикл для обработки множественных запросов
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Введите ID пользователя для удаления (или 'exit' для выхода): ")
		input, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("Ошибка чтения ввода: %v", err)
			continue
		}

		input = strings.TrimSpace(input)
		
		// Проверка на выход
		if strings.ToLower(input) == "exit" {
			fmt.Println("Выход из программы...")
			break
		}

		// Парсинг ID пользователя
		userID, err := strconv.ParseInt(input, 10, 64)
		if err != nil {
			fmt.Printf("❌ Ошибка: неверный формат ID пользователя. Получено: %s\n\n", input)
			continue
		}

		// Удаляем пользователя из всех групп
		removeUserFromAllGroups(ctx, b, userID, groups)
		fmt.Println() // Пустая строка для разделения
	}
}

func removeUserFromAllGroups(ctx context.Context, b *bot.Bot, userID int64, groups []config.Group) {
	successCount := 0
	failCount := 0
	var errors []string

	fmt.Printf("\nНачинаю удаление пользователя %d из %d групп...\n\n", userID, len(groups))

	for _, group := range groups {
		fmt.Printf("Удаление из группы %d (%s)... ", group.ID, group.Title)
		err := removeUserFromGroup(ctx, b, group.ID, userID)
		if err != nil {
			failCount++
			errorMsg := fmt.Sprintf("Группа %d (%s): %v", group.ID, group.Title, err)
			errors = append(errors, errorMsg)
			fmt.Println("❌")
		} else {
			successCount++
			fmt.Println("✅")
		}
	}

	// Выводим итоговый результат
	separator := strings.Repeat("=", 50)
	fmt.Printf("\n%s\n", separator)
	fmt.Printf("Результат удаления пользователя %d:\n", userID)
	fmt.Printf("✅ Успешно: %d\n", successCount)
	fmt.Printf("❌ Ошибок: %d\n", failCount)
	if len(errors) > 0 {
		fmt.Println("\nОшибки:")
		for _, errMsg := range errors {
			fmt.Printf("  - %s\n", errMsg)
		}
	}
	fmt.Println(separator)
}

func removeUserFromGroup(ctx context.Context, b *bot.Bot, groupID, userID int64) error {
	// Сначала проверяем, существует ли чат и доступен ли он боту
	_, err := b.GetChat(ctx, &bot.GetChatParams{
		ChatID: groupID,
	})
	
	if err != nil {
		return fmt.Errorf("чат недоступен: %v", err)
	}

	_, err = b.BanChatMember(ctx, &bot.BanChatMemberParams{
		ChatID: groupID,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("не удалось удалить: %v", err)
	}

	// Сразу разбаниваем, чтобы пользователь мог быть добавлен обратно в будущем
	_, err = b.UnbanChatMember(ctx, &bot.UnbanChatMemberParams{
		ChatID: groupID,
		UserID: userID,
	})
	if err != nil {
		// Игнорируем ошибку разбана, главное что удалили
	}

	return nil
}