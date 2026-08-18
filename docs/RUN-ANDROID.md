# Запуск со смартфона (Android-APK как хост)

Телефон запускает сервер (foreground-service), ноутбук подключается по WiFi.

## Требования (для сборки APK)

- Go 1.22+, Node.js 18+.
- **JDK 17+** — проверить: `java -version`.
- **Android SDK** (API 34) — через Android Studio (SDK Manager → SDK Platforms) или `sdkmanager`.
- **Android NDK r26+** — переменная `ANDROID_NDK_HOME` (SDK Tools → NDK).
- **gomobile**:
  ```bash
  go install golang.org/x/mobile/cmd/gomobile@latest
  gomobile init
  ```
- Телефон **Android 8+ (API 26+)**.

> ⚠️ `gomobile bind` **не собирает Android на Windows без WSL**. Используйте WSL, Linux или macOS.

## 1. Сборка APK

```bash
cd $HOME/projects/MochiKorov   # или путь на WSL

# Фронт
cd frontend && npm install && npm run build
cp -r dist/* ../backend/internal/api/dist/
cd ..

# AAR через gomobile
cd backend
gomobile bind -target=android -o ../android/app/libs/mochikorov.aar ./mobile/
cd ..

# APK через Gradle
cd android
./gradlew assembleDebug

# Результат: app/build/outputs/apk/debug/app-debug.apk
```

## 2. Установка

1. На телефоне включить **«Установка из неизвестных источников»** (Settings → Security).
2. Скопировать `app-debug.apk` на телефон.
3. Открыть файл → установить.
4. Или через ADB: `adb install -r app/build/outputs/apk/debug/app-debug.apk`.

## 3. Первый запуск

1. Открыть приложение **«MochiKorov Host»**.
2. Разрешить **уведомления** (Android 13+).
3. **Отключить оптимизацию батареи**: Settings → Apps → MochiKorov Host → Battery → Unrestricted. Иначе Doze может усыпить WebSocket.
4. Сервер запустится как **foreground-service** на порту `8080`.

## 4. Экран приложения

- **«🌐 Открыть»** — WebView → `http://localhost:8080` (UI игры).
- **«⏹ Стоп»** — остановить сервер.
- Уведомление в шторке: «MochiKorov запущен • Порт 8080» + действие «Остановить».

## 5. Узнать LAN-IP телефона

1. «Открыть» → WebView → создать/войти → в лобби «📤 Поделиться» → QR с LAN-URL.
2. Или открыть в WebView: `http://localhost:8080/api/host-info` — JSON со всеми URL.

## 6. Подключить ноутбук

1. Ноутбук подключён к **тому же WiFi**.
2. Браузер → `http://192.168.x.x:8080` (IP телефона).
3. Войти или создать сессию.

## 7. Проверка

| Что проверить | Как |
|---|---|
| Foreground-сервис | Уведомление видно в шторке, кнопка «Остановить» работает |
| WebView | Открывается UI, можно создать сессию |
| Ноутбук | Видит сессию телефона по LAN-IP |
| Реал-тайм | Бросить кубики на ноуте → телефон обновляется через WebSocket |
| Сворачивание приложения | Сервер продолжает работать (уведомление остаётся) |
| Остановка | Кнопка «Остановить» корректно завершает сервер |

## Известные нюансы

- **WebView «Cleartext not permitted»** — пересобрать APK с актуальным `network_security_config.xml` (разрешает localhost + частные IP).
- **Батарея садится** — нормально для foreground-сервиса; при длительной игре держите телефон на зарядке.
- **WiFi засыпает** — отключить оптимизацию батареи (см. выше).

Если что-то не работает — см. [docs/TROUBLESHOOTING.md](TROUBLESHOOTING.md).