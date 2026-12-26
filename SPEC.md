# Спецификация: transgui-fyne

## 1. Цель

Переписать `Transmission Remote GUI 5.18.0` (Lazarus/FreePascal, `transgui/`)
на **Go + Fyne v2**, с сохранением поведения десктопа и добавлением Android.

Клиент работает по Transmission JSON-RPC (`torrent-get`, `session-get`,
`torrent-add`, `torrent-start/stop/remove`, `torrent-set`, `session-stats`),
не заменяет демон Transmission.

## 2. Платформы

- Десктоп: Windows, Linux, macOS.
- Мобильная: Android (iOS — только если Fyne v2 на целевой версии это
  поддержит без отдельного кода; в первой версии не обещаем).
- Один кодовой базы: `main.go` + `internal/*`. Различия платформ — только
  в UI-слое (`internal/ui`) и сборке (`fyne package`).

## 3. Архитектура

```
main.go                  — точка входа, запуск Fyne-приложения
internal/rpc/            — HTTP JSON-RPC клиент: net/http, encoding/json,
                            gzip, x-transmission-session-id (409), таймауты,
                            только нужные поля torrent-get, format: table при RPC >= 16
internal/model/          — типизированная модель Torrent (без Variant),
                            дельта-синхронизация по id, сортировка, фильтр,
                            история скоростей (аналог StoreSpeed старого кода)
internal/store/          — настройки и состояние: сервер, логин/пароль,
                            интервал опроса, видимость/порядок колонок,
                            маппинг remote->local путей. Хранение через
                            fyne.Preferences + JSON-файл в app config dir
internal/ui/             — Fyne-интерфейс: десктопный грид и мобильный
                            список карточек, диалоги, tray (десктоп)
internal/i18n/            — локализация, старт: en, ru (языки старого transgui)
```

Фоновый опрос — отдельная горутина, UI обновляется через
`fyne.Do` / `app.Run` механизмы Fyne, сеть никогда не блокирует UI.

## 4. Производительность и грид

Проблема, ради которой делается переписывание: тысячи записей должны
оставаться быстрыми при опросе раз в 5 секунд.

Требования:

- Модель — типизированный `[]Torrent`, без `Variant` из старого `TVarList`.
  Индекс `id -> позиция` через `map[int64]int` (O(1), вместо бинарного
  `Find` старого кода).
- Опрос: `torrent-get` только с нужными полями, gzip, парсинг и дельта-
  сопоставление в фоновой горутине; в UI отдаётся только diff.
  Новые — `insert`, исчезнувшие — `delete`, остальные — обновление
  полей на месте. Сохраняются выделение и история скоростей.
- UI: виртуализированный `widget.Table` (десктоп) / `widget.List`
  (Android). Создаются только видимые ячейки, полный `Refresh()` —
  только при изменении множества; при точечных изменениях — обновление
  затронутых строк.
- Сортировка `O(n log n)` один раз за опрос, не на каждую строку.
- Бюджет: 1000 торрентов — парсинг + diff < 200 мс; цель — 10000 без
  просадки UI. Фильтр применяется в модели до отдачи в UI, скрытые
  торренты не попадают в грид.
- Десктоп: tray-иконка (Fyne systray), уведомления о завершении загрузки.
  Android: нет tray — уведомления + фоновый опрос через жизненный цикл
  приложения; интервал в фоне 15–30 с вместо 5 с, пауза при Doze/экране off
  по возможности.

##  г. Модель торрента

Поля, запрашиваемые в `torrent-get` (как в старом `GetTorrents`):
`id, name, status, errorString, announceResponse, recheckProgress,
sizeWhenDone, leftUntilDone, rateDownload, rateUpload, trackerStats,
metadataPercentComplete`, плюс настраиваемые: `totalSize,
downloadedEver, uploadedEver, peersSendingToUs, peersGettingFromUs,
seeders, leechers, eta, uploadRatio, addedDate, doneDate, activityDate,
bandwidthPriority, queuePosition, isPrivate, labels, downloadDir`
(последние два — лениво, как `RequestFullInfo` в старом коде).

Статусы отображаются как в старом клиенте: downloading / seeding /
stopped / checking / error, с иконкой состояния.

## 6. UI

Десктоп:

- Список фильтров (All / Downloading / Completed / Active / Inactive /
  Stopped / Error / Waiting, плюс группы по трекеру, пути и label).
- Таблица: Name, Status, Progress (с прогресс-баром), Down/Up speed,
  ETA, Seeds/Peers, Size, Ratio, Queue, Priority, Seeding time, Added.
  Сортировка по заголовкам, мультиселект, поиск по имени.
- Детали выбранного торрента: General, Peers, Files (дерево с
  приоритетом/желанностью), Trackers.
- Добавление по URL/magnet и по `.torrent` файлу, старт/стоп/удаление,
  переименование, перемещение, изменение приоритетов и лимитов.
- Настройки соединения и демона.

Android:

- Список карточек вместо таблицы: имя, статус, прогресс, скорость, ETA.
  Тап — детали, свайп/контекстное меню — старт/стоп/удаление.
  Фильтры — чипы. Нет tray и меню десктопа. Файловый выбор — через
  Fyne file dialog (SAF). Разрешения: `INTERNET`; хранилище — внутреннее.

## 7. Сеть и ошибки

- HTTP 1.1, `Accept-Encoding: gzip`, таймаут по умолчанию 30 с
  (настраивается), повтор при 409 (session id), 301 — переход на
  `/web/rpc`.
- Переподключение при потере соединения, статус в UI, `session-get`
  для определения RPC-версии.
- Ошибки парсинга и HTTP не роняют приложение — показывается статус,
  опрос продолжается.

## 8. Настройки и безопасность

- Настройки: URL, порт, логин, пароль (не логируются), интервал опроса,
  видимость колонок, маппинг путей.
- Пароль и токены не хардкодятся. TLS — через Go `crypto/tls`, без
  внешнего OpenSSL (в отличие от Synapse).

## 9. Сборка и тесты

- Go 1.25+, C-компилятор (Fyne нужен cgo), `fyne.io/tools/cmd/fyne`
  для упаковки.
- Десктоп: `go build -o transgui-fyne .` / `fyne package`.
- Android: `fyne package -os android -app-id <id> -icon icon.png`
  (нужны Android SDK и NDK).
- Тесты: unit-тесты `internal/rpc` (session id, gzip, format: table),
  `internal/model` (дельта, сортировка, фильтр, история скоростей).
  UI — ручная проверка, автотестов UI в первой версии нет.

## 10. Этапы

- M0 — каркас: git, go.mod, Fyne-приложение-заглушка, эта спека. (готово)
- M1 — RPC-клиент + фоновый опрос + read-only таблица с дельта-обновлением.
- M2 — действия: add/start/stop/remove, фильтры, поиск.
- M3 — детали: peers, files, trackers, настройки демона.
- M4 — Android: мобильный UI, жизненный цикл, упаковка APK.
- M5 — полировка: i18n, tray/уведомления, тесты, релизы.

## 11. Открытые вопросы

- Имя модуля/remote: сейчас локальный модуль `transgui-fyne`, remote
  ещё не задан — при создании репозитория поменять `go.mod`.
- Лицензия: GPL (как у старого transgui).
- Fyne v3 — не используем, остаёмся на стабильном v2.
