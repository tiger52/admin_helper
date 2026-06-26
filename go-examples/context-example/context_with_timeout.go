package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func main() {
	// Створюємо контекст з таймаутом і причиною
	ctx, cancel := context.WithTimeoutCause(context.Background(), 2*time.Second, errors.New("операція зайняла занадто багато часу"))
	defer cancel()

	fmt.Println("🔄 Починаємо виконання задачі...")

	// Запускаємо задачу
	result := doWork(ctx)

	fmt.Println("✅ Завершено:", result)

	// Друкуємо причину завершення контексту
	if err := context.Cause(ctx); err != nil {
		fmt.Println("❌ Причина завершення:", err)
	} else {
		fmt.Println("✔ Контекст завершено без помилок.")
	}
}

func doWork(ctx context.Context) string {
	select {
	case <-time.After(5 * time.Second): // імітація довгої задачі
		return "Задача виконана успішно"
	case <-ctx.Done(): // завершено через таймаут або відміну
		return "Задача перервана"
	}
}

