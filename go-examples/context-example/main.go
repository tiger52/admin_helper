package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Батьківський контекст з можливістю скасування
	parentCtx, parentCancel := context.WithCancel(context.Background())
	defer parentCancel()

	// Створюємо дочірній контекст з таймаутом (макс. 5 секунд)
	childCtx, childCancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer childCancel()

	go func() {
		// Імітуємо якусь подію, після якої хочемо скасувати всю роботу
		fmt.Println("⚠ Стартуємо go func", time.Now())
		time.Sleep(2 * time.Second)
		fmt.Println("⚠ Вийшов час виконання go func")
		parentCancel() // Скасовуємо батьківський контекст => дочірній також
	}()

	result := doWork(childCtx)
	fmt.Println("✅ Результат:", result)

	if err := childCtx.Err(); err != nil {
		fmt.Println("❌ Контекст завершено через:", err)
	} else {
		fmt.Println("✔ Контекст завершено без помилок.")
	}
}

func doWork(ctx context.Context) string {
	fmt.Println("🔧 Стартуємо довгу задачу... (Функція doWork)", time.Now())

	select {
	case <-time.After(10 * time.Second): // Імітація довгої задачі
		return "🔧 Функція doWork успішно завершена"
	case <-ctx.Done():
		return "🔧 Функція doWork перервана"
	}

}
