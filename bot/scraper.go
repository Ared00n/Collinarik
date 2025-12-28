package main

import (
    "fmt"
    "io"
    "net/http"
    "regexp"
    "strings"

    "github.com/PuerkitoBio/goquery"
)

type Dish struct {
    Name string
    Kcal string
    URL  string
}

type Category struct {
    Name string
    URL  string
}

// fetchCategories возвращает список пар (имя, url) категорий блюд
func fetchCategories() ([]Category, error) {
    res, err := http.Get("https://health-diet.ru/base_of_meals/")
    if err != nil {
        return nil, err
    }
    defer res.Body.Close()
    doc, err := goquery.NewDocumentFromReader(res.Body)
    if err != nil {
        return nil, err
    }
    var categories []Category
    doc.Find("a").Each(func(i int, s *goquery.Selection) {
        href, _ := s.Attr("href")
        text := strings.TrimSpace(s.Text())
        if href == "" || text == "" {
            return
        }
        // отбираем ссылки на разделы meals_
        if matched, _ := regexp.MatchString(`/base_of_meals/meals_`, href); matched {
            // нормализуем ссылку
            url := href
            if !strings.HasPrefix(url, "http") {
                url = "https://health-diet.ru" + url
            }
            categories = append(categories, Category{Name: text, URL: url})
        }
    })
    return categories, nil
}

// fetchCategoryItems парсит страницу категории и пытается извлечь названия блюд и их калорийность
func fetchCategoryItems(url string, limit int) ([]Dish, error) {
    res, err := http.Get(url)
    if err != nil {
        return nil, err
    }
    defer res.Body.Close()

    bodyBytes, err := io.ReadAll(res.Body)
    if err != nil {
        return nil, err
    }
    body := string(bodyBytes)

    var items []Dish

    // Сначала пытаемся парсить семантическую HTML-таблицу, если она есть
    doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
    if err == nil {
        found := false
        doc.Find("table").EachWithBreak(func(i int, tbl *goquery.Selection) bool {
            // проходим по строкам таблицы
            tbl.Find("tr").EachWithBreak(func(j int, tr *goquery.Selection) bool {
                if len(items) >= limit {
                    return false
                }
                tds := tr.Find("td")
                if tds.Length() >= 2 {
                    name := strings.TrimSpace(tds.Eq(0).Text())
                    kcalText := strings.TrimSpace(tds.Eq(1).Text())
                    if name != "" && kcalText != "" {
                        // ищем число в колонке калорий
                        if m := regexp.MustCompile(`` + "([0-9]+[\\.,]?[0-9]*)" + ``).FindStringSubmatch(kcalText); len(m) >= 2 {
                            kcal := strings.ReplaceAll(m[1], ",", ".") + " кКал"
                            items = append(items, Dish{Name: name, Kcal: kcal, URL: ""})
                            found = true
                        }
                    }
                }
                return true
            })
            // если что-то нашли в таблице — больше не ищем другие таблицы
            return !found
        })
    }

    // Если таблицы не дали результатов, пробуем искать через "| ... |" регэксп
    if len(items) == 0 {
        re := regexp.MustCompile(`\|\s*([^|]+?)\s*\|\s*([0-9]+[\.,]?[0-9]*)\s*[^\|]*\|`)
        matches := re.FindAllStringSubmatch(body, -1)
        for _, m := range matches {
            if len(items) >= limit {
                break
            }
            name := strings.TrimSpace(m[1])
            kcal := strings.ReplaceAll(m[2], ",", ".") + " кКал"
            items = append(items, Dish{Name: name, Kcal: kcal, URL: ""})
        }
    }
    // Если не нашли через таблицу, падаем обратно на простой парсинг через goquery (fallback)
    if len(items) == 0 {
        doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
        if err == nil {
            kcalRe := regexp.MustCompile(`\d+[\.,]?\d*`)
            doc.Find("a").EachWithBreak(func(i int, s *goquery.Selection) bool {
                if len(items) >= limit {
                    return false
                }
                href, _ := s.Attr("href")
                name := strings.TrimSpace(s.Text())
                if href == "" || name == "" {
                    return true
                }
                if regexp.MustCompile(`/people/|/recipe/|/base_of_meals`).MatchString(href) {
                    txt := s.Parent().Text()
                    kcal := "не указано"
                    if m := kcalRe.FindString(txt); m != "" {
                        kcal = m + " ккал"
                    }
                    // нормализуем URL
                    url := href
                    if !strings.HasPrefix(url, "http") {
                        url = "https://health-diet.ru" + url
                    }
                    items = append(items, Dish{Name: name, Kcal: kcal, URL: url})
                }
                return true
            })
        }
    }
    if len(items) > limit {
        items = items[:limit]
    }
    return items, nil
}

// fetchDishDetails получает рецепт и питательную информацию со страницы блюда
func fetchDishDetails(url string) (string, error) {
    res, err := http.Get(url)
    if err != nil {
        return "", err
    }
    defer res.Body.Close()
    bodyBytes, err := io.ReadAll(res.Body)
    if err != nil {
        return "", err
    }
    body := string(bodyBytes)
    doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
    if err != nil {
        return "", err
    }

    // Заголовок
    title := strings.TrimSpace(doc.Find("h1").First().Text())

    // Вспомогательные сборщики
    var ingredients []string
    var steps []string
    kcal := ""
    proteins := ""
    fats := ""
    carbs := ""

    // Ищем секцию ингредиентов по заголовкам (h2..h4) с текстом 'ингредиент'
    doc.Find("h2,h3,h4").Each(func(i int, s *goquery.Selection) {
        txt := strings.ToLower(strings.TrimSpace(s.Text()))
        if strings.Contains(txt, "ингредиент") {
            // пробуем получить следующий список
            n := s.Next()
            for k := 0; k < 6 && n.Length() > 0; k++ {
                if n.Is("ul") || n.Is("ol") {
                    n.Find("li").Each(func(_ int, li *goquery.Selection) {
                        t := strings.TrimSpace(li.Text())
                        if t != "" {
                            ingredients = append(ingredients, t)
                        }
                    })
                    break
                }
                if strings.TrimSpace(n.Text()) != "" {
                    // если это параграф с перечислением через запятую
                    txt := strings.TrimSpace(n.Text())
                    if txt != "" {
                        // разбиваем по переносам или точкам с запятой
                        for _, line := range strings.Split(txt, "\n") {
                            line = strings.TrimSpace(line)
                            if line != "" {
                                ingredients = append(ingredients, line)
                            }
                        }
                    }
                }
                n = n.Next()
            }
        }
        if strings.Contains(txt, "приготовлен") || strings.Contains(txt, "приготовление") || strings.Contains(txt, "пошаг") || strings.Contains(txt, "способ") {
            n := s.Next()
            for k := 0; k < 8 && n.Length() > 0; k++ {
                if n.Is("ol") || n.Is("ul") {
                    n.Find("li").Each(func(_ int, li *goquery.Selection) {
                        t := strings.TrimSpace(li.Text())
                        if t != "" {
                            steps = append(steps, t)
                        }
                    })
                    break
                }
                if strings.TrimSpace(n.Text()) != "" {
                    // разбиваем по переносам
                    for _, line := range strings.Split(strings.TrimSpace(n.Text()), "\n") {
                        line = strings.TrimSpace(line)
                        if line != "" {
                            steps = append(steps, line)
                        }
                    }
                }
                n = n.Next()
            }
        }
    })

    // Попытки найти блоки по классам часто используемых селекторов
    if len(ingredients) == 0 {
        sel := doc.Find(".ingredients, .recipe-ingredients, .r-ingredients, .ingredient-list, .recipe__ingredients")
        sel.Each(func(i int, s *goquery.Selection) {
            s.Find("li").Each(func(_ int, li *goquery.Selection) {
                t := strings.TrimSpace(li.Text())
                if t != "" {
                    ingredients = append(ingredients, t)
                }
            })
            if len(ingredients) == 0 {
                // попробовать взять текст блока и разбить по строкам
                txt := strings.TrimSpace(s.Text())
                for _, line := range strings.Split(txt, "\n") {
                    line = strings.TrimSpace(line)
                    if line != "" {
                        ingredients = append(ingredients, line)
                    }
                }
            }
        })
    }

    if len(steps) == 0 {
        sel := doc.Find(".method, .steps, .instruction, .recipe-steps, .preparation")
        sel.Each(func(i int, s *goquery.Selection) {
            s.Find("li").Each(func(_ int, li *goquery.Selection) {
                t := strings.TrimSpace(li.Text())
                if t != "" {
                    steps = append(steps, t)
                }
            })
            if len(steps) == 0 {
                txt := strings.TrimSpace(s.Text())
                for _, line := range strings.Split(txt, "\n") {
                    line = strings.TrimSpace(line)
                    if line != "" {
                        steps = append(steps, line)
                    }
                }
            }
        })
    }

    // Попытка найти БЖУ и ккал по ключевым словам в тексте страницы
    // сначала ищем явные метки рядом с числами
    kcalRe := regexp.MustCompile(`(?i)([0-9]+[\.,]?[0-9]*)\s*(ккал|ккал|кCal|kcal)`) 
    protRe := regexp.MustCompile(`(?i)белк[аи]\s*[:\-]?\s*([0-9]+[\.,]?[0-9]*)`) 
    fatRe := regexp.MustCompile(`(?i)жир[ы]?\s*[:\-]?\s*([0-9]+[\.,]?[0-9]*)`) 
    carbRe := regexp.MustCompile(`(?i)(углевод[ы]?|угл)\s*[:\-]?\s*([0-9]+[\.,]?[0-9]*)`) 

    if m := kcalRe.FindStringSubmatch(body); len(m) >= 2 {
        kcal = strings.ReplaceAll(m[1], ",", ".") + " кКал"
    }
    if m := protRe.FindStringSubmatch(body); len(m) >= 2 {
        proteins = strings.ReplaceAll(m[1], ",", ".") + " г"
    }
    if m := fatRe.FindStringSubmatch(body); len(m) >= 2 {
        fats = strings.ReplaceAll(m[1], ",", ".") + " г"
    }
    if m := carbRe.FindStringSubmatch(body); len(m) >= 2 {
        carbs = strings.ReplaceAll(m[2], ",", ".") + " г"
    }

    // как запасной вариант, проверяем таблицы на наличие строк с названиями БЖУ
    if proteins == "" || fats == "" || carbs == "" {
        doc.Find("table").EachWithBreak(func(i int, tbl *goquery.Selection) bool {
            found := false
            tbl.Find("tr").EachWithBreak(func(j int, tr *goquery.Selection) bool {
                tds := tr.Find("td, th")
                if tds.Length() >= 2 {
                    key := strings.ToLower(strings.TrimSpace(tds.Eq(0).Text()))
                    val := strings.TrimSpace(tds.Eq(1).Text())
                    if strings.Contains(key, "белк") && proteins == "" {
                        if m := regexp.MustCompile(`[0-9]+[\.,]?[0-9]*`).FindString(val); m != "" {
                            proteins = strings.ReplaceAll(m, ",", ".") + " г"
                        }
                        found = true
                    }
                    if strings.Contains(key, "жир") && fats == "" {
                        if m := regexp.MustCompile(`[0-9]+[\.,]?[0-9]*`).FindString(val); m != "" {
                            fats = strings.ReplaceAll(m, ",", ".") + " г"
                        }
                        found = true
                    }
                    if (strings.Contains(key, "углев") || strings.Contains(key, "угл")) && carbs == "" {
                        if m := regexp.MustCompile(`[0-9]+[\.,]?[0-9]*`).FindString(val); m != "" {
                            carbs = strings.ReplaceAll(m, ",", ".") + " г"
                        }
                        found = true
                    }
                    if (strings.Contains(strings.ToLower(key), "ккал") || strings.Contains(strings.ToLower(val), "ккал")) && kcal == "" {
                        if m := regexp.MustCompile(`[0-9]+[\.,]?[0-9]*`).FindString(val); m != "" {
                            kcal = strings.ReplaceAll(m, ",", ".") + " кКал"
                        }
                        found = true
                    }
                }
                return true
            })
            return !found
        })
    }

    // Формируем вывод
    parts := make([]string, 0)
    if title != "" {
        parts = append(parts, fmt.Sprintf("%s", title))
    }
    nut := ""
    if kcal != "" {
        nut += kcal
    }
    if proteins != "" || fats != "" || carbs != "" {
        if nut != "" {
            nut += " — "
        }
        arr := make([]string, 0)
        if proteins != "" {
            arr = append(arr, "Белки: "+proteins)
        }
        if fats != "" {
            arr = append(arr, "Жиры: "+fats)
        }
        if carbs != "" {
            arr = append(arr, "Углеводы: "+carbs)
        }
        nut += strings.Join(arr, ", ")
    }
    if nut != "" {
        parts = append(parts, nut)
    }

    if len(ingredients) > 0 {
        parts = append(parts, "Ингредиенты:")
        for _, ing := range ingredients {
            parts = append(parts, "- "+ing)
        }
    }
    if len(steps) > 0 {
        parts = append(parts, "Приготовление:")
        for i, st := range steps {
            parts = append(parts, fmt.Sprintf("%d. %s", i+1, st))
        }
    }

    // Если ничего не найдено — вернуть сырой текст обрезанный
    if len(parts) == 0 {
        summary := strings.TrimSpace(body)
        if len(summary) > 4000 {
            summary = summary[:4000]
        }
        return summary, nil
    }

    out := strings.Join(parts, "\n\n")
    return out, nil
}

// helper to format list of dishes
func formatDishes(items []Dish) string {
    if len(items) == 0 {
        return "Не найдено блюд в этой категории."
    }
    out := ""
    for i, d := range items {
        line := fmt.Sprintf("%d) %s — %s", i+1, d.Name, d.Kcal)
        if d.URL != "" {
            line += " — " + d.URL
        }
        out += line + "\n"
    }
    return out
}
