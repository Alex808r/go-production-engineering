# Go Tooling и карта стандартной библиотеки

Спутник к [Learning Go (Bodner) Ch.11–13](README.md#карта-learning-go-bodner-2e--энциклопедия). Канон деталей — в томах; здесь — единый тур «куда кликать».

> При расхождении деталей верьте тому энциклопедии (см. [канон↔гайды](README.md#канон-томов-vs-спутниковые-гайды)).

---

## 1. Tooling (что ставить и чем пользоваться)

| Инструмент | Зачем | Куда в каноне |
| :--- | :--- | :--- |
| `go` CLI (`build`, `test`, `mod`, `vet`) | Ежедневная сборка и модули | [§0.8](01-go-core-basics.md#08-структура-проекта-и-cli-команды-тулчейна-go), [§19](05-go-core-testing-arch.md#19-управление-зависимостями-go-modules-и-vendoring) |
| `go get` vs `go install` | `get` — правки `go.mod`; `install pkg@ver` — бинарник в `GOBIN` или `$(go env GOPATH)/bin` | [§19.1 TIP](05-go-core-testing-arch.md#191-ключевые-команды-go-mod) |
| `gofmt` / `go fmt` | Единый стиль; **до коммита** (Боднер гл. 1) | Effective Go; CI почти всегда |
| **goimports** | `gofmt` + сортировка/добавление импортов | `go install golang.org/x/tools/cmd/goimports@latest` → `goimports -l -w .` |
| `go vet` | Подозрительный код (базовый) | [§24.2](05-go-core-testing-arch.md#242-линтеры-и-статический-анализ-golangci-lint) |
| **staticcheck** | Один сторонний сканер (150+ checks) | [§24.2 TIP](05-go-core-testing-arch.md#242-линтеры-и-статический-анализ-golangci-lint) |
| **golangci-lint** | Мета-линтер «всё в одном» | [§24.2](05-go-core-testing-arch.md#242-линтеры-и-статический-анализ-golangci-lint), [§24.5](05-go-core-testing-arch.md#245-золотой-стандарт-конфигурации-golangciyml), [§35.3](06-go-core-algorithms-interview.md#353-настройка-golangci-lint-и-топ-10-линтеров) |
| `gopls` | Language server (IDE) | Документация gopls; не дублируем API здесь |
| `dlv` (Delve) | Отладчик | [§17.14](05-go-core-testing-arch.md#1714-отладка-программного-обеспечения-и-отладчик-delve-dlv) |
| `pprof` / `trace` | Профили CPU/heap/goroutine | [§17.12–17.15](05-go-core-testing-arch.md#1712-профилирование-бенчмарков--cpuprofile--memprofile) |
| `//go:embed`, `//go:generate`, `//go:build` | Встраивание, кодоген, теги | [§19.3–19.4](05-go-core-testing-arch.md#193-встраивание-файлов-в-бинарник-goembed-go-116) |
| `go work` / `GOPROXY` | Монорепо / прокси модулей | [§19.6](05-go-core-testing-arch.md#196-workspaces-gowork-публикация-модуля-и-goproxy) |

**Compatibility Promise:** компилятор Go гарантирует обратную совместимость языка и stdlib в пределах major (Go 1). Ломающие изменения — через `GODEBUG`, эксперименты или новый import path (`/v2`). На собесе достаточно: *«не ломаем старый код зря; миграции через tooling и minor-релизы»*.

Минимальный локальный набор:

```bash
go version
go env GOROOT GOPATH GOMODCACHE
go vet ./...
go install honnef.co/go/tools/cmd/staticcheck@latest && staticcheck ./...
# опционально: бинарник golangci-lint — https://golangci-lint.run/welcome/install/
```

`GOROOT`/`GOPATH` вручную обычно **не** задают — см. note в начале [§19](05-go-core-testing-arch.md#19-управление-зависимостями-go-modules-и-vendoring).

---

## 2. Карта стандартной библиотеки (куда смотреть)

| Пакет / область | Типичные задачи | Канон |
| :--- | :--- | :--- |
| `fmt`, `strconv`, `strings`, `bytes`, `unicode/utf8` | Текст, форматирование | [§0.7](01-go-core-basics.md#07-базовый-консольный-ввод-и-вывод-fmtprintln-fmtprintf-fmtscan), [§4](01-go-core-data-structures.md#4-строки-байты-и-руны-strings-bytes--runes), [std-collections](go-std-collections-guide.md) |
| `slices`, `maps`, `cmp` | Современные хелперы | [том 1.2](01-go-core-data-structures.md), [§33](06-go-core-algorithms-interview.md#33-эрудиция-go-разработчика-новинки-go-121-122-123-124-и-новее) |
| `errors` | `%w`, `Is`/`As`, `Join` | [§10](02-go-core-oop-methods.md#10-обработка-ошибок-error-handling) |
| `io`, `bufio`, `os`, `embed` | Потоки, файлы, FS | [§9.6–9.9](02-go-core-oop-methods.md#96-потоковый-ввод-вывод-интерфейсы-ioreader-и-iowriter), [§19.3](05-go-core-testing-arch.md#193-встраивание-файлов-в-бинарник-goembed-go-116) |
| `encoding/json`, `encoding/xml`, `encoding/gob` | Сериализация | [§8.8–8.9](01-go-core-data-structures.md#88-продвинутая-работа-с-json-encodingjson), [§9.10](02-go-core-oop-methods.md#910-бинарная-сериализация-gob-encodinggob-и-форматы-данных) |
| `flag`, `log/slog` | CLI, логи | [§9.9](02-go-core-oop-methods.md#99-консольный-ввод-osstdin-и-флаги-командной-строки-пакет-flag), [§18.2](05-go-core-testing-arch.md#182-структурированное-логирование-logslog-в-go-121) |
| `net`, `net/http`, `net/http/httptest` | Сеть и HTTP | [§12](04-go-core-backend-web.md#12-backend-web-разработка-и-http-nethttp), [§28](04-go-core-backend-web.md#28-сетевое-программирование-tcp-и-udp-сокеты-пакет-net), [§17.8](05-go-core-testing-arch.md#178-тестирование-http-хендлеров-nethttphttptest) |
| `html/template` vs `text/template` | SSR / текст (XSS-safe HTML) | [§12.12](04-go-core-backend-web.md#1212-традиционные-веб-приложения-и-ssr-шаблонизация-htmltemplate) |
| `context` | Отмена, дедлайны, values | [§11.6](03-go-core-concurrency.md#116-пакет-context-отмена-операций-таймауты-и-метаданные-contextcontext) |
| `sync`, `sync/atomic` | Примитивы | [§15](03-go-core-concurrency.md#15-продвинутая-синхронизация-и-паттерны-конкурентности) |
| `testing`, `testing/synctest` | Тесты | [§17](05-go-core-testing-arch.md#17-тестирование-бенчмарки-и-профилирование-testing--pprof) |
| `time` | Часы, таймеры, monotonic | [§29](04-go-core-backend-web.md#29-работа-со-временем-пакет-time) |
| `database/sql` | Абстракция SQL-драйверов | [том 4 §13](04-go-core-backend-web.md#13-работа-с-базами-данных-postgresql--pgxpool), [БД-гайд](go-database-interview-guide.md) |
| `container/heap`, `container/list`, `container/ring` | Классические DS | [§27](06-go-core-algorithms-interview.md#27-классические-структуры-данных-data-structures-в-go), канон heap — [§32](06-go-core-algorithms-interview.md#32-приоритетная-очередь-containerheap) |
| `reflect`, `unsafe` | Метапрограммирование | [§30–31](06-go-core-algorithms-interview.md#30-рефлексия-пакет-reflect) |
| `compress/*`, `archive/*`, `expvar` | Сжатие, архивы, экспонируемые метрики | Редко на Junior-скрине; смотрите pkg.go.dev при задаче |
| `crypto/*`, `encoding/base64` | JWT/HMAC/TLS вокруг | [§12.20](04-go-core-backend-web.md#1220-аутентификация-jwt-и-oauth2-в-go), [§28.5](04-go-core-backend-web.md#285-безопасность-сетевых-соединений-tls-и-mtls-в-go) |
| **`golang.org/x/...`** (не stdlib) | Полуофициальные расширения команды Go | `x/sync` (`errgroup`, `singleflight`, `semaphore`), `x/time/rate`, `x/tools`, `x/crypto`, `x/sys` — [errgroup](03-go-core-concurrency.md#1-errgroupgroup-golangorgxsyncerrgroup), [pkg.go.dev/golang.org/x](https://pkg.go.dev/golang.org/x) |

**Playground:** [go.dev/play](https://go.dev/play) — быстрые сниппеты без локального окружения; для модулей/`cgo`/файлов — локальный `go test`.

---

## 3. Docker / lint: где канон

| Тема | Канон | Спутник |
| :--- | :--- | :--- |
| Multi-stage Dockerfile | [§23.3](05-go-core-testing-arch.md#233-docker-multi-stage-build-для-go-приложений), [§35.1](06-go-core-algorithms-interview.md#351-идиоматичный-multi-stage-dockerfile-alpine---scratch-15-mb) | [docker-and-compose-starter-guide](docker-and-compose-starter-guide.md) |
| CI lint | [§24](05-go-core-testing-arch.md#24-production-экосистема-go-топ-сторонних-библиотек-и-инструментов), [§35.3](06-go-core-algorithms-interview.md#353-настройка-golangci-lint-и-топ-10-линтеров) | [go-production-backend-guide](go-production-backend-guide.md) |
