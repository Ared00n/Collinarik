# Запуск бота

1. Установите переменную окружения с токеном бота (замените <TOKEN>):

PowerShell:

```powershell
$env:TG_BOT_TOKEN = "<TOKEN>"
```

CMD:

```cmd
set TG_BOT_TOKEN=<TOKEN>
```

2. Инициализируйте модуль и соберите проект (в папке проекта):

```powershell
if (-not (Test-Path go.mod)) { go mod init bot }
go get github.com/go-telegram-bot-api/telegram-bot-api/v5@latest
go get github.com/PuerkitoBio/goquery@latest
go build
```

3. Запуск (или `go run .`):

```powershell
go run .
```

Примеры доступных команд в чате: `/start`, `/history`, `/help`. 