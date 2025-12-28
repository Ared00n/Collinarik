package main

import "fmt"

func activityFactor(activity string) float64 {
    switch activity {
    case "Сидячий (малоподвижный)":
        return 1.2
    case "Лёгкая активность":
        return 1.375
    case "Умеренная активность":
        return 1.55
    case "Активный":
        return 1.725
    default:
        return 1.2
    }
}

func buildSchedule(s *Session) string {
    w := s.WeightKg
    h := s.HeightCm
    age := s.Age
    sex := s.Sex

    var bmr float64
    if sex == "Мужчина" {
        bmr = 10*w + 6.25*h - 5*float64(age) + 5
    } else {
        bmr = 10*w + 6.25*h - 5*float64(age) - 161
    }

    tdee := bmr * activityFactor(s.Activity)

    var target float64
    switch s.Goal {
    case "Похудеть":
        target = tdee * 0.8
    case "Набрать вес":
        target = tdee * 1.15
    case "Мышцы":
        target = tdee * 1.10
    default:
        target = tdee
    }

    var proteinPerKg float64
    switch s.Goal {
    case "Похудеть":
        proteinPerKg = 2.0
    case "Набрать вес":
        proteinPerKg = 1.6
    case "Мышцы":
        proteinPerKg = 2.2
    default:
        proteinPerKg = 1.8
    }

    proteinGr := proteinPerKg * w
    proteinKcal := proteinGr * 4
    fatKcal := target * 0.25
    fatGr := fatKcal / 9
    carbKcal := target - proteinKcal - fatKcal
    if carbKcal < 0 {
        carbKcal = 0
    }
    carbGr := carbKcal / 4

    header := fmt.Sprintf("Ваши данные:\nВес: %.1f кг, Рост: %.0f см, Возраст: %d, Пол: %s, Активность: %s, Цель: %s\n\n",
        w, h, age, sex, s.Activity, s.Goal)

    summary := fmt.Sprintf("BMR: %.0f ккал, TDEE: %.0f ккал, Целевая калорийность: %.0f ккал\n",
        bmr, tdee, target)

    macroSummary := fmt.Sprintf("Дневно — Белки: %.0f г (%.0f ккал), Жиры: %.0f г (%.0f ккал), Углеводы: %.0f г (%.0f ккал)\n\n",
        proteinGr, proteinKcal, fatGr, fatKcal, carbGr, carbKcal)

    mealPerc := map[string]float64{
        "Завтрак (08:00)": 0.25,
        "Перекус 1 (10:30)": 0.10,
        "Обед (13:00)": 0.30,
        "Перекус 2 (16:00)": 0.10,
        "Ужин (19:00)": 0.25,
    }
    mealOrder := []string{"Завтрак (08:00)", "Перекус 1 (10:30)", "Обед (13:00)", "Перекус 2 (16:00)", "Ужин (19:00)"}

    mealPlan := "Подробное расписание по приёмам пищи:\n"
    for _, name := range mealOrder {
        perc := mealPerc[name]
        cal := target * perc
        p := proteinGr * perc
        f := fatGr * perc
        c := carbGr * perc
        mealPlan += fmt.Sprintf("%s — %.0f ккал: Б %.0f г, Ж %.0f г, У %.0f г\n", name, cal, p, f, c)
    }

    week := "\nНедельный план (каждый день аналогичен):\n"
    for i := 1; i <= 7; i++ {
        week += fmt.Sprintf("День %d: %.0f ккал — Завтрак: %.0f ккал, Перекус1: %.0f ккал, Обед: %.0f ккал, Перекус2: %.0f ккал, Ужин: %.0f ккал\n",
            i, target,
            target*mealPerc["Завтрак (08:00)"],
            target*mealPerc["Перекус 1 (10:30)"],
            target*mealPerc["Обед (13:00)"],
            target*mealPerc["Перекус 2 (16:00)"],
            target*mealPerc["Ужин (19:00)"])
    }

    advice := "\nСоветы:\n- Следите за размером порций и пейте достаточно воды.\n- Для похудения используйте цель 0.8*TDEE, для набора +15%.\n"

    return header + summary + macroSummary + mealPlan + week + advice
}

func buildScheduleDays(s *Session, days int) string {
    single := buildSchedule(s)
    result := fmt.Sprintf("%s\n", single)
    result += "\nПолный план по дням:\n"
    for i := 1; i <= days; i++ {
        result += fmt.Sprintf("День %d:\n%s\n", i, single)
    }
    return result
}
