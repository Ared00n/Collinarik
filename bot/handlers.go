package main

import (
    "fmt"
    "strconv"
    "strings"
    "time"

    tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func commandsKeyboard() tgbotapi.ReplyKeyboardMarkup {
    return tgbotapi.NewReplyKeyboard(
        tgbotapi.NewKeyboardButtonRow(
            tgbotapi.NewKeyboardButton("Помощь"),
        ),
    )
}

func saveHistory(chatID int64, s *Session, schedule string) {
    ts := time.Now().Format("2006-01-02 15:04:05")
    meta := fmt.Sprintf("Вес: %.1f кг, Рост: %.0f см, Пол: %s", s.WeightKg, s.HeightCm, s.Sex)
    entry := ts + "|" + meta + "|" + schedule
    history[chatID] = append(history[chatID], entry)
    if len(history[chatID]) > 20 {
        history[chatID] = history[chatID][len(history[chatID])-20:]
    }
}

// sendLongMessage разбивает длинный текст на чанки <=4000 символов и отправляет последовательно
func sendLongMessage(bot *tgbotapi.BotAPI, chatID int64, text string) {
    const max = 4000
    if len(text) <= max {
        if _, err := bot.Send(tgbotapi.NewMessage(chatID, text)); err != nil {
            // попытка уведомить пользователя об ошибке отправки
            bot.Send(tgbotapi.NewMessage(chatID, "Ошибка отправки сообщения: "+err.Error()))
        }
        return
    }
    // разбиваем по строкам чтобы не резать строки посередине
    lines := strings.Split(text, "\n")
    chunk := ""
    for _, ln := range lines {
        // если одна строка слишком длинная — режем её на подстроки
        if len(ln) > max {
            if chunk != "" {
                if _, err := bot.Send(tgbotapi.NewMessage(chatID, chunk)); err != nil {
                    bot.Send(tgbotapi.NewMessage(chatID, "Ошибка отправки сообщения: "+err.Error()))
                }
                chunk = ""
            }
            for i := 0; i < len(ln); i += max {
                end := i + max
                if end > len(ln) {
                    end = len(ln)
                }
                part := ln[i:end]
                if _, err := bot.Send(tgbotapi.NewMessage(chatID, part)); err != nil {
                    bot.Send(tgbotapi.NewMessage(chatID, "Ошибка отправки сообщения: "+err.Error()))
                }
            }
            continue
        }
        if len(chunk)+len(ln)+1 > max {
            if _, err := bot.Send(tgbotapi.NewMessage(chatID, chunk)); err != nil {
                bot.Send(tgbotapi.NewMessage(chatID, "Ошибка отправки сообщения: "+err.Error()))
            }
            chunk = ln + "\n"
        } else {
            chunk += ln + "\n"
        }
    }
    if chunk != "" {
        if _, err := bot.Send(tgbotapi.NewMessage(chatID, chunk)); err != nil {
            bot.Send(tgbotapi.NewMessage(chatID, "Ошибка отправки сообщения: "+err.Error()))
        }
    }
}

func handleUpdate(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
    if update.Message == nil {
        return
    }
    chatID := update.Message.Chat.ID
    text := strings.TrimSpace(update.Message.Text)

    // команды для категорий
    if strings.HasPrefix(text, "/categories") || text == "Категории" {
        bot.Send(tgbotapi.NewMessage(chatID, "Собираю список категорий, это займёт несколько секунд..."))
        cats, err := fetchCategories()
        if err != nil {
            bot.Send(tgbotapi.NewMessage(chatID, "Ошибка при получении категорий: "+err.Error()))
            return
        }
        names := make([]string, 0, len(cats))
        urls := make([]string, 0, len(cats))
        list := "Категории блюд:\n"
        for i, c := range cats {
            if i >= 20 {
                break
            }
            list += fmt.Sprintf("%d) %s\n", i+1, c.Name)
            names = append(names, c.Name)
            urls = append(urls, c.URL)
        }
        lastCategoryNames[chatID] = names
        lastCategoryURLs[chatID] = urls
        list += "\nОтправьте /category N чтобы получить блюда из категории (например: /category 1)."
        sendLongMessage(bot, chatID, list)
        return
    }

    if strings.HasPrefix(text, "/category") {
        parts := strings.Fields(text)
        if len(parts) < 2 {
            bot.Send(tgbotapi.NewMessage(chatID, "Укажите номер категории, например: /category 1"))
            return
        }
        n, err := strconv.Atoi(parts[1])
        if err != nil || n <= 0 {
            bot.Send(tgbotapi.NewMessage(chatID, "Неверный номер категории"))
            return
        }
        urls := lastCategoryURLs[chatID]
        names := lastCategoryNames[chatID]
        if n > len(urls) || n > len(names) {
            bot.Send(tgbotapi.NewMessage(chatID, "Номер вне диапазона. Сначала отправьте /categories"))
            return
        }
        selUrl := urls[n-1]
        bot.Send(tgbotapi.NewMessage(chatID, "Парсю категорию: "+names[n-1]))
        items, err := fetchCategoryItems(selUrl, 30)
        if err != nil {
            bot.Send(tgbotapi.NewMessage(chatID, "Ошибка при получении блюд: "+err.Error()))
            return
        }
        // сохраняем список блюд и ссылки
        dishNames := make([]string, 0, len(items))
        dishURLs := make([]string, 0, len(items))
        for _, it := range items {
            dishNames = append(dishNames, it.Name)
            dishURLs = append(dishURLs, it.URL)
        }
        lastDishNames[chatID] = dishNames
        lastDishURLs[chatID] = dishURLs
        // форматируем с ссылками, если есть
        list := formatDishes(items)
        list += "\nОтправьте /dish N чтобы получить рецепт и БЖУ (например: /dish 1)"
        sendLongMessage(bot, chatID, list)
        return
    }

    if strings.HasPrefix(text, "/dish") {
        parts := strings.Fields(text)
        if len(parts) < 2 {
            bot.Send(tgbotapi.NewMessage(chatID, "Укажите номер блюда, например: /dish 1"))
            return
        }
        n, err := strconv.Atoi(parts[1])
        if err != nil || n <= 0 {
            bot.Send(tgbotapi.NewMessage(chatID, "Неверный номер блюда"))
            return
        }
        urls := lastDishURLs[chatID]
        names := lastDishNames[chatID]
        if n > len(urls) || n > len(names) {
            bot.Send(tgbotapi.NewMessage(chatID, "Номер вне диапазона. Сначала отправьте /categories и /category N"))
            return
        }
        selUrl := urls[n-1]
        if selUrl == "" {
            bot.Send(tgbotapi.NewMessage(chatID, "Для этого блюда нет ссылки на рецепт."))
            return
        }
        bot.Send(tgbotapi.NewMessage(chatID, "Получаю рецепт и БЖУ..."))
        details, err := fetchDishDetails(selUrl)
        if err != nil {
            bot.Send(tgbotapi.NewMessage(chatID, "Ошибка получения страницы блюда: "+err.Error()))
            return
        }
        sendLongMessage(bot, chatID, details)
        return
    }

    if strings.HasPrefix(text, "/help") || strings.HasPrefix(text, "/commands") || text == "Помощь" {
        help := "/start — начать опрос\n/categories — получить список категорий блюд\n/category N — получить блюда из N-й категории (после /categories)\n/history — список сохранённых планов\n/history N — показать N-й последний план\n/help или /commands — показать это сообщение\n"
        msg := tgbotapi.NewMessage(chatID, help)
        msg.ReplyMarkup = commandsKeyboard()
        bot.Send(msg)
        return
    }

    if strings.HasPrefix(text, "/history") {
        parts := strings.Fields(text)
        h := history[chatID]
        if len(parts) == 1 {
            if len(h) == 0 {
                bot.Send(tgbotapi.NewMessage(chatID, "Нет сохранённых расписаний"))
            } else {
                list := "История расписаний:\n"
                // показываем старые записи первыми (1 = самая первая сохранённая)
                limit := len(h)
                if limit > 5 {
                    limit = 5
                }
                for i := 0; i < limit; i++ {
                    parts := strings.SplitN(h[i], "|", 3)
                    ts := parts[0]
                    meta := ""
                    if len(parts) >= 2 {
                        meta = parts[1]
                    }
                    idx := i + 1
                    list += fmt.Sprintf("%d) %s — %s\n", idx, ts, meta)
                }
                list += "\nОтправьте /history N чтобы получить N-й план (1 = самая первая запись)"
                bot.Send(tgbotapi.NewMessage(chatID, list))
            }
            return
        }
        n, err := strconv.Atoi(parts[1])
        if err != nil || n <= 0 {
            bot.Send(tgbotapi.NewMessage(chatID, "Неверный номер"))
            return
        }
        if n > len(h) {
            bot.Send(tgbotapi.NewMessage(chatID, "Номер вне диапазона"))
            return
        }
        entry := h[n-1] // N-й по порядку, где 1 = самая первая сохранённая
        partsEntry := strings.SplitN(entry, "|", 3)
        sched := ""
        if len(partsEntry) >= 3 {
            sched = partsEntry[2]
        } else if len(partsEntry) == 2 {
            sched = partsEntry[1]
        }
        bot.Send(tgbotapi.NewMessage(chatID, sched))
        return
    }

    

    if text == "/start" {
        sessions[chatID] = &Session{State: StateAwaitWeight}
        msg := tgbotapi.NewMessage(chatID, "Привет! Я бот-помощник по планированию питания: составлю дневной план калорий и БЖУ, помогу с целями. Чтобы начать, введите ваш вес в кг (пример: 72.5). Вы всегда можете нажать кнопку \"Помощь\" для команд.")
        msg.ReplyMarkup = commandsKeyboard()
        bot.Send(msg)
        return
    }

    sess, ok := sessions[chatID]
    if !ok {
        sessions[chatID] = &Session{State: StateAwaitWeight}
        msg := tgbotapi.NewMessage(chatID, "Пока нет данных. Введите ваш вес в кг (пример: 72.5)")
        msg.ReplyMarkup = commandsKeyboard()
        bot.Send(msg)
        return
    }

    switch sess.State {
    case StateAwaitWeight:
        v, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", "."), 64)
        if err != nil || v <= 0 {
            msg := tgbotapi.NewMessage(chatID, "Пожалуйста, введите корректный вес в кг (пример: 72.5)")
            msg.ReplyMarkup = commandsKeyboard()
            bot.Send(msg)
            return
        }
        sess.WeightKg = v
        sess.State = StateAwaitHeight
        msg := tgbotapi.NewMessage(chatID, "Отлично. Теперь введите ваш рост в см (пример: 175)")
        msg.ReplyMarkup = commandsKeyboard()
        bot.Send(msg)

    case StateAwaitHeight:
        v, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", "."), 64)
        if err != nil || v <= 0 {
            msg := tgbotapi.NewMessage(chatID, "Пожалуйста, введите корректный рост в см (пример: 175)")
            msg.ReplyMarkup = commandsKeyboard()
            bot.Send(msg)
            return
        }
        sess.HeightCm = v
        sess.State = StateAwaitAge
        msg := tgbotapi.NewMessage(chatID, "Хорошо. Укажите ваш возраст (целое число)")
        msg.ReplyMarkup = commandsKeyboard()
        bot.Send(msg)

    case StateAwaitAge:
        age, err := strconv.Atoi(text)
        if err != nil || age <= 0 || age > 120 {
            msg := tgbotapi.NewMessage(chatID, "Пожалуйста, введите корректный возраст (пример: 30)")
            msg.ReplyMarkup = commandsKeyboard()
            bot.Send(msg)
            return
        }
        sess.Age = age
        sess.State = StateAwaitSex
        keyboard := tgbotapi.NewReplyKeyboard(
            tgbotapi.NewKeyboardButtonRow(
                tgbotapi.NewKeyboardButton("Мужчина"),
                tgbotapi.NewKeyboardButton("Женщина"),
            ),
            tgbotapi.NewKeyboardButtonRow(
                tgbotapi.NewKeyboardButton("Помощь"),
            ),
        )
        msg := tgbotapi.NewMessage(chatID, "Укажите пол")
        msg.ReplyMarkup = keyboard
        bot.Send(msg)

    case StateAwaitSex:
        if text != "Мужчина" && text != "Женщина" {
            msg := tgbotapi.NewMessage(chatID, "Выберите вариант: Мужчина или Женщина")
            msg.ReplyMarkup = commandsKeyboard()
            bot.Send(msg)
            return
        }
        sess.Sex = text
        sess.State = StateAwaitActivity
        keyboard := tgbotapi.NewReplyKeyboard(
            tgbotapi.NewKeyboardButtonRow(
                tgbotapi.NewKeyboardButton("Сидячий (малоподвижный)"),
            ),
            tgbotapi.NewKeyboardButtonRow(
                tgbotapi.NewKeyboardButton("Лёгкая активность"),
                tgbotapi.NewKeyboardButton("Умеренная активность"),
            ),
            tgbotapi.NewKeyboardButtonRow(
                tgbotapi.NewKeyboardButton("Активный"),
            ),
            tgbotapi.NewKeyboardButtonRow(
                tgbotapi.NewKeyboardButton("Помощь"),
            ),
        )
        msg := tgbotapi.NewMessage(chatID, "Выберите уровень активности")
        msg.ReplyMarkup = keyboard
        bot.Send(msg)

    case StateAwaitActivity:
        valid := map[string]bool{
            "Сидячий (малоподвижный)": true,
            "Лёгкая активность":         true,
            "Умеренная активность":     true,
            "Активный":                 true,
        }
        if !valid[text] {
            bot.Send(tgbotapi.NewMessage(chatID, "Пожалуйста, выберите уровень активности из предложенных кнопок."))
            return
        }
        sess.Activity = text
        sess.State = StateAwaitGoal
        keyboard := tgbotapi.NewReplyKeyboard(
            tgbotapi.NewKeyboardButtonRow(
                tgbotapi.NewKeyboardButton("Похудеть"),
                tgbotapi.NewKeyboardButton("Набрать вес"),
                tgbotapi.NewKeyboardButton("Мышцы"),
            ),
            tgbotapi.NewKeyboardButtonRow(
                tgbotapi.NewKeyboardButton("Помощь"),
            ),
        )
        msg := tgbotapi.NewMessage(chatID, "Выберите цель: Похудеть, Набрать вес или Мышцы")
        msg.ReplyMarkup = keyboard
        bot.Send(msg)

    case StateAwaitGoal:
        if text != "Похудеть" && text != "Набрать вес" && text != "Мышцы" {
            bot.Send(tgbotapi.NewMessage(chatID, "Пожалуйста, выберите цель из кнопок: Похудеть, Набрать вес, Мышцы"))
            return
        }
        sess.Goal = text
        sess.State = StateDone
        schedule := buildSchedule(sess)
        msg := tgbotapi.NewMessage(chatID, schedule)
        msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
        bot.Send(msg)
        saveHistory(chatID, sess, schedule)
        delete(sessions, chatID)

    default:
        bot.Send(tgbotapi.NewMessage(chatID, "Напишите /start чтобы начать заново."))
    }
}
