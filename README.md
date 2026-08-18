# МАЧИ КОРО

Градостроительная карточная игра Machi Koro (IDW 2015, база + расширение Harbor).
Go-бэкенд + React-фронтенд. Режимы: **LAN-хост** (один бинарник), **Android-хост** (APK), **Docker** (сервер).

## Режим 1 — LAN-хост (Windows / macOS / Linux)

Игра запускается на одном устройстве, остальные играют в браузере по WiFi.

### Сборка

Требуется: Go 1.25+, Node 18+.

```bash
# Linux / macOS
./build-all.sh

# Windows (PowerShell)
.\build-all.ps1
```

Результат — бинарники в `dist-bin/`:
`mochikorov-windows-amd64.exe`, `mochikorov-linux-amd64`, `mochikorov-darwin-arm64` и т.д.

### Запуск

Запустите бинарник. В консоли появятся адреса:

```
Host on this device: http://localhost:8080
Share with devices on same WiFi: http://192.168.1.42:8080
```

1. Откройте `http://localhost:8080` — создайте комнату.
2. Нажмите «📤 Поделиться» в лобби — появится QR-код и ссылка.
3. Другие игроки в той же WiFi-сети сканируют QR или вводят ссылку — попадают в лобби и играют.

Данные сохраняются в папке конфигурации пользователя:
- Windows: `%APPDATA%\mochikorov`
- macOS: `~/Library/Application Support/mochikorov`
- Linux: `~/.config/mochikorov`

Флаги:
```bash
./mochikorov -addr :8080          # порт
./mochikorov -data ./my-data      # папка данных
./mochikorov -mode cli            # консольная игра (без сервера)
```

> Файрвол: при первом запуске Windows/macOS спросят разрешение на входящие подключения — разрешите.

## Режим 2 — Android-хост (APK)

Телефон/планшет выступает хостом. Другие игроки подключаются по WiFi через браузер.

### Требования
- Android SDK + NDK (для сборки).
- Go 1.25+, Node 18+.
- Linux/macOS для сборки (gomobile не собирает Android на Windows).

### Сборка APK

```bash
./build-apk.sh
```

Требуется один раз:
- установить Android SDK (переменная `ANDROID_HOME` / `local.properties`).
- выполнить `cd android && gradle wrapper` (создаёт `gradlew`), либо использовать системный `gradle`.

APK: `android/app/build/outputs/apk/debug/app-debug.apk`.

### Установка и использование
1. Установите APK (включите «Установка из неизвестных источников»).
2. Откройте приложение «MochiKorov Host» — появится встроенный браузер с игрой.
3. В фоне работает сервис (уведомление «MochiKorov Host»). Пока приложение открыто — другие игроки подключаются.
4. Нажмите «📤 Поделиться» в лобби — QR/ссылка для других устройств.
5. «Остановить» в уведомлении останавливает сервер.

> Ограничения: без Play Store (Google не публикует приложения с локальными серверами); сервер живёт пока запущен сервис (нельзя убивать приложение свайпом); iOS-хост не поддерживается.

## Режим 3 — Docker (сервер)

Для постоянного сервера с мониторингом (Postgres, Grafana, Prometheus, Loki).

```bash
docker compose up -d --build
```

- Приложение: `http://localhost:8080`
- Grafana: `http://localhost:8080/grafana/`
- Adminer (БД): `http://localhost:8081`

## Правила игры

- 15 предприятий + 5 достопримечательностей (база + расширение Harbor).
- Победа — 4 достопримечательности.
- Достопримечательности: ЖД вокзал (2 кубика), ТЦ (малл-бонус пекарне/кафе/семейному ресторану), Парк развлечений, Радиобашня (переброс), Порт (декоративная, входит в победу).
- Фиолетовые карты требуют выбора жертвы: Телестанция (кража 5), Деловой центр (обмен случайной картой).
- Боты заполняют свободные слоты при старте игры.

## Структура

```
backend/          Go-бэкенд (API, WebSocket, игровая логика)
  cmd/mochikorov/   основной сервер
  internal/api/     REST API + embed фронтенда (dist)
  internal/web/     игровые хендлеры + WebSocket
  internal/game/    игровая логика, state machine
  internal/store/   хранилище (file / postgres)
  mobile/           мобильный хост (gomobile bind)
frontend/         React (Vite) UI
android/          Android-обёртка (Kotlin + WebView)
build-all.sh      сборка desktop-бинарников
build-apk.sh      сборка Android APK
```

## WebSocket

- `GET /api/game/{id}/ws?token=<token>` — real-time обновления.
- После каждого действия сервер пушит персонализированный state всем подключённым.
- При «твоём ходе» заголовок вкладки мигает (🔔 ХОДИ!).