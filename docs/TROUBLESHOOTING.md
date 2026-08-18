# Устранение неполадок

## Сервер не запускается

| Симптом | Причина | Решение |
|---|---|---|
| `bind: address already in use` | Порт 8080 занят другим процессом | Сменить порт: `-addr=:9090` или убить процесс (см. ниже) |
| Ошибка создания папки данных | Нет прав на запись | Указать `-data=...` на доступную папку |
| `index.html not found` | Не скопирован `frontend/dist` | `npm run build` + копия dist в `backend/internal/api/dist/` |
| UI не открывается, JSON вместо страницы | Пустой/старый embedded фронт | Пересобрать или запустить с `-dist=../frontend/dist` |

## Телефон не подключается

Пошаговая проверка:

1. **Тот же WiFi?** — SSID на ноуте и телефоне должны совпадать.
2. **Правильный IP?** — `ipconfig` (Windows) / `ifconfig` (Linux/macOS). Использовать IP WiFi-адаптера, не WSL/Hyper-V.
3. **Порт открыт?** — с ноута: `curl http://localhost:8080`. Если ок, а с телефона нет — фаервол/сеть (см. шаг 4).
4. **Фаервол?** — см. [docs/FIREWALL.md](FIREWALL.md).
5. **AP isolation?** — гостевая/мобильная WiFi часто блокирует клиент→клиент. Проверить: на телефоне включить «точку доступа» и подключить ноут к ней.
6. **VPN?** — корпоративный VPN на ноуте или телефоне. Отключить.
7. **Антивирус?** — добавить `mochikorov.exe` в исключения.
8. **Мобильные данные?** — на телефоне выключить «мобильный интернет» (иногда перебивает WiFi).

## Лобби не обновляется в реальном времени

| Причина | Решение |
|---|---|
| WebSocket не подключается | Проверить вкладку Network: `ws://...` (не `wss://`) |
| nginx proxy | Должны быть заголовки `Upgrade` / `Connection` и `proxy_http_version 1.1` (см. `frontend/nginx.conf`) |
| Сервер за прокси/HTTPS | WebSocket поверх HTTPS требует `wss://` и поддержку proxy |

UI дополнительно опрашивает лобби каждые 2 секунды (polling) — даже без WS состав игроков должен обновляться.

## Бросок кубиков / ход не работает

| Симптом | Причина |
|---|---|
| `not your turn` | Сейчас ходит другой игрок |
| `cannot roll now` | Уже наступила фаза income — нужно continue (collect) или end-turn |
| `cannot buy now` | Фаза buy уже прошла |
| `invalid token` | Локальный токен устарел (другое устройство/сессия) | 
| Бот «не отвечает» | Боты ходят автоматически на сервере при end-turn |

## Андроид: WebView показывает «Cleartext not permitted»

Активальный APK должен разрешать HTTP для `localhost` и частных IP (`network_security_config.xml`). Пересобрать:

```bash
cd android
./gradlew assembleDebug
adb install -r app/build/outputs/apk/debug/app-debug.apk
```

## Андроид: сервер «умирает» в фоне

- Settings → Apps → MochiKorov Host → Battery → **Unrestricted**.
- Отключить Adaptive Battery / Doze для приложения.
- Не использовать «убийц задач» (Task Killer) для этого приложения.

## Данные пропали после перезапуска

Проверить, что `-data` указывает на ту же папку:

- Windows: `%APPDATA%\mochikorov`
- Linux: `~/.config/mochikorov`
- macOS: `~/Library/Application Support/mochikorov`
- Docker: volume `mochikorov-data`

## Порт занят

**Windows:**

```powershell
netstat -ano | findstr :8080
taskkill /PID <pid> /F
```

**Linux / macOS:**

```bash
lsof -i :8080
kill <pid>
```
