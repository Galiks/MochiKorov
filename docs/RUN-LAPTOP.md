# Запуск с ноутбука (ноутбук — хост)

Ноутбук запускает сервер, смартфон подключается по WiFi.

## Требования

- Windows 10/11, macOS или Linux.
- Go 1.25+, Node.js 18+ (для сборки).
- WiFi, к которому подключатся другие устройства.

## 1. Сборка бинарника

**Windows (PowerShell):**

```powershell
cd C:\Users\Pavel\Desktop\Projects\MochiKorov

cd frontend
npm install      # только первый раз
npm run build
Copy-Item -Recurse -Force .\dist\* ..\backend\internal\api\dist\
cd ..

cd backend
go build -o ..\mochikorov.exe .\cmd\mochikorov
cd ..
```

**Linux / macOS:**

```bash
cd frontend && npm install && npm run build
cp -r dist/* ../backend/internal/api/dist/
cd ../backend && go build -o ../mochikorov ./cmd/mochikorov
```

**Кросс-сборка для всех платформ сразу:**

```powershell
.\build-all.ps1    # Windows
./build-all.sh     # Linux/macOS
```

Бинарники появятся в `dist-bin/`.

## 2. Открыть порт в брандмауэре

См. [docs/FIREWALL.md](FIREWALL.md). Если пропустить — смартфон не сможет подключиться.

## 3. Запуск

```powershell
.\mochikorov.exe -addr=:8080 -data=C:\MochiKorovData
```

Флаги:

| Флаг | Описание | По умолчанию |
|---|---|---|
| `-addr` | Адрес прослушивания | `:8080` |
| `-data` | Папка для данных (сессий) | `%APPDATA%\mochikorov` (Win), `~/Library/Application Support/mochikorov` (macOS), `~/.config/mochikorov` (Linux) |
| `-dist` | Путь к `frontend/dist` | Встроен в бинарник (`//go:embed`) |

## 4. Вывод в консоли

```
Local URL (this device):  http://localhost:8080
Share URL (same WiFi):    http://192.168.x.x:8080
```

Если `Share URL` пустой — нет активного LAN-интерфейса (например, только Ethernet/Loopback). Не критично.

## 5. Открыть на ноутбуке

1. Браузер → `http://localhost:8080`.
2. «Создать» → ввести ID (например `room1`) и имя игрока → «Создать».
3. Сохранить токен (показывается один раз — для входа создателя).

## 6. Подключить смартфон

1. Смартфон подключён к **тому же WiFi**.
2. Камера → навести на QR-код (кнопка «📤 Поделиться» в лобби), **или**
3. Вручную ввести `http://192.168.x.x:8080` (или `http://192.168.x.x:8080?session=room1` для авто-входа).

## 7. Проверка

| Что проверить | Как |
|---|---|
| Лобби на смартфоне | Видны оба игрока |
| Бот в UI | «🤖 Добавить бота» (только создатель) |
| Реал-тайм | Бросить кубики на ноуте → смартфон обновится мгновенно (WebSocket) |
| Уведомления | Свернуть вкладку смартфона → заголовок мигает «🎲 Твой ход!» |
| Сохранение | `Ctrl+C` → запустить снова → сессии на месте |

## Вариант: Docker

```powershell
# Требования: Docker Desktop
cd C:\Users\Pavel\Desktop\Projects\MochiKorov
docker compose up --build
```

`docker-compose.yml` собирает backend со встроенным фронтом. Порт 8080 публикуется на хост.

Изменить порт:

```yaml
services:
  mochikorov:
    ports:
      - "9090:8080"
```

Данные сохраняются в docker volume `mochikorov-data`.

Остановка: `Ctrl+C` или `docker compose down`.

## Проблемы

Если что-то не работает — см. [docs/TROUBLESHOOTING.md](TROUBLESHOOTING.md).