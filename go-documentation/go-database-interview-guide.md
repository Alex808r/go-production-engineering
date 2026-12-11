# Базы Данных для Go-разработчика: Полное руководство к собеседованиям и продакшену

> [!TIP]
> 📚 **Связанные материалы базы знаний и практический код:**
> - 📖 **[README.md (Главное оглавление базы знаний по Go)](README.md)** — 6 томов: типы данных, конкурентность, память, рантайм и архитектура; краткая справка — [go-core-cheatsheet.md](go-core-cheatsheet.md).
> - 💻 **[go-livecoding-guide.md (Live-Coding на Go)](go-livecoding-guide.md)** — 52 задачи по многопоточности, структурам данных и алгоритмам в Go (Junior, Middle, Senior).
> - 🗄️ **[sql-livecoding-guide.md (Live SQL Задачник: 33 задачи)](sql-livecoding-guide.md)** — 33 практические задачи на SQL-запросы, JOINs, EXPLAIN ANALYZE, Consecutive Seats и оконные функции.
> - 🐧 **[go-os-and-linux-interview-guide.md (Гайд по ОС, Ядру Linux и Сетям)](go-os-and-linux-interview-guide.md)** — виртуальная память, сисколы, futex, файловые дескрипторы, OOM, процессы vs потоки, HTTP, балансировка и прокси.
> - 🏛️ **[go-system-design-guide.md (System Design для Go)](go-system-design-guide.md)** — 4-шаговый фреймворк, расчеты и 4 кейса архитектуры.
> - 🎯 **[homework-tasks.md (Практический задачник Goflex)](homework-tasks.md)** — постановка и детальный разбор всех 32 домашних заданий.
> - 🗺️ **[course-codebase-guide.md (Путеводитель по кодовой базе)](course-codebase-guide.md)** — сквозная карта курса, лекционные примеры (00–22), проекты GoSearch, Lynks и Wallet (1000+ RPS), ДЗ (homework-02–20).
> - 💻 **Код лекций:** [15-sql](../lessons/15-sql) (проектирование реляционных схем), [16-db-apps](../lessons/16-db-apps) (драйверы pgx/sql, репозитории), [20-NoSQL](../lessons/20-NoSQL) (Redis, кэширование).
> - 📁 **Решения ДЗ и проекты:** [homework-15](../lessons/15-sql/homework-15) (схема БД кинотеатра), [homework-16](../lessons/16-db-apps/homework-16) (PostgreSQL репозиторий фильмов), [homework-20](../lessons/20-NoSQL/homework-20) (проект Lynks: Postgres + Redis Cache-Aside), [wallet](../wallet) (High-Load сервис кошелька: pgxpool, транзакции, KeyLocker).

---

## 📑 Оглавление

1. [Архитектура работы с БД в Go: database/sql vs pgx](#1-архитектура-работы-с-бд-в-go-databasesql-vs-pgx)
   - [1.1. Внутреннее устройство пула соединений (Connection Pool)](#11-внутреннее-устройство-пула-соединений-connection-pool)
   - [1.2. Почему pgx быстрее database/sql: Бинарный протокол PostgreSQL](#12-почему-pgx-быстрее-databasesql-бинарный-протокол-postgresql)
   - [1.3. Тюнинг параметров пула в Production (MaxConns, IdleTime, Lifetime)](#13-тюнинг-параметров-пула-в-production-maxconns-idletime-lifetime)
   - [1.4. Типичные утечки соединений и памяти (Resource Leaks)](#14-типичные-утечки-соединений-и-памяти-resource-leaks)
2. [ACID, Транзакции и Конкурентность](#2-acid-транзакции-и-конкурентность)
   - [2.1. Анатомия транзакции в Go: Безопасный паттерн с defer Rollback](#21-анатомия-транзакции-в-go-безопасный-паттерн-с-defer-rollback)
   - [2.2. Уровни изоляции транзакций, аномалии данных и механика PostgreSQL](#22-уровни-изоляции-транзакций-аномалии-данных-и-механика-postgresql)
   - [2.3. Механизм MVCC в PostgreSQL: xmin, xmax, VACUUM и Bloat](#23-механизм-mvcc-в-postgresql-xmin-xmax-vacuum-и-bloat)
   - [2.4. Блокировки в PostgreSQL: Табличные локи, FOR UPDATE, SKIP LOCKED и Advisory Locks](#24-блокировки-в-postgresql-табличные-локи-for-update-skip-locked-и-advisory-locks)
   - [2.5. Оптимистические блокировки (Optimistic Concurrency Control)](#25-оптимистические-блокировки-optimistic-concurrency-control)
   - [2.6. Распределенные транзакции: 2PC, Saga и Transactional Outbox Pattern](#26-распределенные-транзакции-2pc-saga-и-transactional-outbox-pattern)
3. [Индексы и Внутреннее устройство СУБД](#3-индексы-и-внутреннее-устройство-субд)
   - [3.1. Устройство B-Tree индекса: Почему поиск работает за O(log N)](#31-устройство-b-tree-индекса-почему-поиск-работает-за-olog-n)
   - [3.2. Составные индексы и Правило левого префикса](#32-составные-индексы-и-правило-левого-префикса)
   - [3.3. Специализированные индексы: GIN, GiST, BRIN и HASH](#33-специализированные-индексы-gin-gist-brin-и-hash)
   - [3.4. Частичные индексы (Partial Index) и Покрывающие индексы (INCLUDE)](#34-частичные-индексы-partial-index-и-покрывающие-индексы-include)
4. [Анализ и Оптимизация запросов: EXPLAIN ANALYZE и JOINs](#4-анализ-и-оптимизация-запросов-explain-analyze-и-joins)
   - [4.1. Разница между EXPLAIN и EXPLAIN ANALYZE (Buffers, Cost)](#41-разница-между-explain-и-explain-analyze-buffers-cost)
   - [4.2. Анатомия реального вывода EXPLAIN (ANALYZE, BUFFERS): чтение плана](#42-анатомия-реального-вывода-explain-analyze-buffers-чтение-плана)
   - [4.3. Типы сканирования: Seq Scan, Index Scan, Index Only Scan, Bitmap Scan](#43-типы-сканирования-seq-scan-index-scan-index-only-scan-bitmap-scan)
   - [4.4. Все виды соединений (JOIN): Логические типы и физические алгоритмы](#44-все-виды-соединений-join-логические-типы-и-физические-алгоритмы)
   - [4.5. Коварная ловушка собеседований: ON vs WHERE при LEFT JOIN](#45-коварная-ловушка-собеседований-on-vs-where-при-left-join)
   - [4.6. Декартово произведение и искажение агрегатов при связях 1:N](#46-декартово-произведение-и-искажение-агрегатов-при-связях-1n)
   - [4.7. Статистика планировщика и почему индекс может игнорироваться](#47-статистика-планировщика-и-почему-индекс-может-игнорироваться)
   - [4.8. Практический кейс: Оптимизация запроса от А до Я (1200ms -> 0.4ms)](#48-практический-кейс-оптимизация-запроса-от-а-до-я-1200ms---04ms)
5. [Продвинутый SQL для Go-разработчика](#5-продвинутый-sql-для-go-разработчика)
   - [5.0. Фундамент SQL: порядок выполнения запроса, UNION vs UNION ALL, нормализация (1NF–3NF) и типы данных PostgreSQL](#50-фундамент-sql-порядок-выполнения-запроса-union-vs-union-all-нормализация-1nf3nf-и-типы-данных-postgresql)
   - [5.1. Оконные функции (Window Functions): нумерация, ранжирование, LAG и LEAD](#51-оконные-функции-window-functions-нумерация-ранжирование-lag-и-lead)
   - [5.2. CTE и Рекурсивные запросы (WITH RECURSIVE)](#52-cte-и-рекурсивные-запросы-with-recursive)
   - [5.3. Работа с JSONB: Индексация и операторы поиска в Go](#53-работа-с-jsonb-индексация-и-операторы-поиска-в-go)
   - [5.4. Партиционирование таблиц (Range, List, Hash Partitioning)](#54-партиционирование-таблиц-range-list-hash-partitioning)
6. [In-Memory БД и NoSQL: Redis & MongoDB](#6-in-memory-бд-и-nosql-redis--mongodb)
   - [6.0. Классификация NoSQL и ограничения реляционной модели](#60-классификация-nosql-и-ограничения-реляционной-модели)
   - [6.1. Структуры данных Redis и сценарии применения в Go](#61-структуры-данных-redis-и-сценарии-применения-в-go)
   - [6.2. Паттерны кэширования: Cache-Aside, Write-Through, Write-Behind](#62-паттерны-кэширования-cache-aside-write-through-write-behind)
   - [6.3. Аварии кэша: Cache Stampede (Thundering Herd), Avalanche, Penetration](#63-аварии-кэша-cache-stampede-thundering-herd-avalanche-penetration)
   - [6.4. Распределенные блокировки (Distributed Lock: SET NX EX и Redlock)](#64-распределенные-блокировки-distributed-lock-set-nx-ex-и-redlock)
   - [6.5. Ограничения горизонтального масштабирования реляционных СУБД: фундаментальные причины и архитектурные решения](#65-ограничения-горизонтального-масштабирования-реляционных-субд-фундаментальные-причины-и-архитектурные-решения)
7. [Миграции, Zero-Downtime и Библиотеки в Go](#7-миграции-zero-downtime-и-библиотеки-в-go)
   - [7.1. Сравнение инструментов: goose vs golang-migrate](#71-сравнение-инструментов-goose-vs-golang-migrate)
   - [7.2. Zero-Downtime миграции (Safe Schema Changes в Production)](#72-zero-downtime-миграции-safe-schema-changes-в-production)
   - [7.3. ORM в Go: что это, что используют и когда писать чистый SQL](#73-orm-в-go-что-это-что-используют-и-когда-писать-чистый-sql)
   - [7.4. Выбор драйвера и абстракций: pgx vs sqlc vs squirrel vs GORM](#74-выбор-драйвера-и-абстракций-pgx-vs-sqlc-vs-squirrel-vs-gorm)
   - [7.5. Безопасный датафикс в Highload: Обновление 10 млн строк в таблице на 1 млрд записей](#75-безопасный-датафикс-в-highload-обновление-10-млн-строк-в-таблице-на-1-млрд-записей)
8. [Колоночные СУБД: ClickHouse в экосистеме Go и Highload-батчинг](#8-колоночные-субд-clickhouse-в-экосистеме-go-и-highload-батчинг)
   - [8.1. Зачем Go-разработчику ClickHouse: OLTP vs OLAP](#81-зачем-go-разработчику-clickhouse-oltp-vs-olap)
   - [8.2. Главная ошибка новичков: Почему одиночные INSERT убивают ClickHouse](#82-главная-ошибка-новичков-почему-одиночные-insert-убивают-clickhouse)
   - [8.3. Паттерн Production Batcher в Go (clickhouse-go/v2)](#83-паттерн-production-batcher-в-go-clickhouse-gov2)
9. [Топ-30 вопросов с собеседований по Базам Данных (Junior, Middle, Senior)](#9-топ-30-вопросов-с-собеседований-по-базам-данных-junior-middle-senior)
   - [9.1. Вопросы уровня Junior](#91-вопросы-уровня-junior)
   - [9.2. Вопросы уровня Middle](#92-вопросы-уровня-middle)
   - [9.3. Вопросы уровня Senior и TechLead](#93-вопросы-уровня-senior-и-techlead)
10. [Внешний Connection Pooling (PgBouncer) и Полнотекстовый поиск (Elasticsearch / OpenSearch)](#10-внешний-connection-pooling-pgbouncer-и-полнотекстовый-поиск-elasticsearch--opensearch)
    - [10.1. PgBouncer: режимы пулинга и ловушка prepared statements в pgx](#101-pgbouncer-режимы-пулинга-и-ловушка-prepared-statements-в-pgx)
    - [10.2. Полнотекстовый поиск: PostgreSQL FTS vs Elasticsearch / OpenSearch](#102-полнотекстовый-поиск-postgresql-fts-vs-elasticsearch--opensearch)

---

## 1. Архитектура работы с БД в Go: database/sql vs pgx

Стандартный пакет `database/sql` в Go предоставляет обобщенный интерфейс поверх реляционных баз данных. Драйверы (например, `github.com/lib/pq` или `github.com/jackc/pgx/v5/stdlib`) регистрируются через `blank import`:

```go
import (
    "database/sql"
    _ "github.com/jackc/pgx/v5/stdlib"
)
```

Однако в современном production-коде на Go стандартом де-факто стал **`github.com/jackc/pgx/v5/pgxpool`** — нативный клиент PostgreSQL, работающий в обход абстракций `database/sql`.

---

### 1.1. Внутреннее устройство пула соединений (Connection Pool)

Взаимодействие с базой данных по TCP требует дорогостоящего рукопожатия (3-way handshake, аутентификация, SSL/TLS negotiation, чтение параметров сессии). Открывать соединение на каждый входящий HTTP-запрос — катастрофа для производительности.

**Пул соединений** держит заранее открытый набор физических сокетов и выдает их горутинам во временную аренду.

```mermaid
flowchart TD
    subgraph App ["Go Application (Goroutines)"]
        G1["Goroutine 1 (Handler)"]
        G2["Goroutine 2 (Handler)"]
        G3["Goroutine 3 (Handler)"]
    end

    subgraph Pool ["pgxpool.Pool"]
        Queue["Очередь ожидания (FIFO Context)"]
        subgraph Conns ["Соединения"]
            C1["Conn 1 (In Use)"]
            C2["Conn 2 (In Use)"]
            C3["Conn 3 (Idle)"]
        end
    end

    subgraph DB ["PostgreSQL Server"]
        P1["Postgres Backend Process 1"]
        P2["Postgres Backend Process 2"]
        P3["Postgres Backend Process 3"]
    end

    G1 -->|Acquire| C1
    G2 -->|Acquire| C2
    G3 -->|Ждет освобождения| Queue
    C1 <---> P1
    C2 <---> P2
    C3 <---> P3
```

#### Жизненный цикл соединения в пуле:
1. **`Acquire()`:** Горутина запрашивает соединение. Если есть свободное (`Idle`), оно отдаётся. Если все заняты, но лимит `MaxConns` не достигнут — пул открывает новый TCP-сокет. Если лимит достигнут — горутина засыпает в очереди до освобождения или истечения таймаута контекста (`ctx`).
2. **`Query() / Exec()`:** Выполнение SQL-запроса через арендованное соединение.
3. **`Release()`:** Соединение возвращается обратно в пул. **Сокет НЕ закрывается**, а помечается как `Idle` для следующей горутины.

---

### 1.2. Почему pgx быстрее database/sql: Бинарный протокол PostgreSQL

| Критерий | `database/sql` (`lib/pq`) | `pgx/v5` (`pgxpool`) |
| :--- | :--- | :--- |
| **Сетевой протокол** | Текстовый протокол (Text Format) | **Бинарный протокол (Binary Format)** |
| **Сериализация типов** | Все значения передаются строками (`"2026-09-09"` $\rightarrow$ парсинг в память) | Байтовое представление (`int32`, `timestamptz`, `uuid` передаются как сырые байты) |
| **Рефлексия (`reflect`)** | Интенсивное использование `reflect` при сканировании (`rows.Scan`) | Оптимизированные кодеки (`pgtype`) без аллокаций в куче |
| **Подготовленные выражения** | Нужно управлять вручную (`db.Prepare()` и повторное использование `*sql.Stmt`) | Автоматический кэш стейтментов (`Statement Cache`) включен по умолчанию |
| **Массивы и JSONB** | Требуют сторонних адаптеров (`pq.Array`) | Нативная поддержка массивов Go (`[]int64`, `[]string`) и `json.RawMessage` |
| **Производительность** | Базовая | Обычно выше (по бенчмаркам авторов pgx — заметно меньше аллокаций и выше пропускная способность; реальный выигрыш зависит от нагрузки, всегда измеряйте на своих запросах) |

---

### 1.3. Тюнинг параметров пула в Production (MaxConns, IdleTime, Lifetime)

```go
package main

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	// 1. Максимальное количество активных соединений (значение для примера; подбирайте по формуле ниже)
	config.MaxConns = 50

	// 2. Минимальное количество "прогретых" резервных соединений
	config.MinConns = 10

	// 3. Время жизни неактивного (idle) соединения до его уничтожения
	config.MaxConnIdleTime = 5 * time.Minute

	// 4. Максимальное время жизни соединения (защита от утечек памяти на стороне Postgres)
	config.MaxConnLifetime = 1 * time.Hour

	// 5. Джиттер для размазывания закрытия соединений по времени (защита от шторма переподключений)
	config.MaxConnLifetimeJitter = 5 * time.Minute

	// 6. Период фоновой проверки здоровья соединений в пуле
	// (а таймаут ожидания свободного соединения задаётся через context, переданный в Acquire/Query)
	config.HealthCheckPeriod = 1 * time.Minute

	return pgxpool.NewWithConfig(ctx, config)
}
```

> [!IMPORTANT]
> **Золотая формула расчета `MaxConns`:**  
> Часто новички ставят `MaxConns = 500`, надеясь ускорить API. Это приводит к деградации!
> Каждый процесс в PostgreSQL — это отдельный процесс ОС, потребляющий 5–10 МБ RAM и конкурирующий за ядра CPU.
> Эмпирическая формула, которую часто приводят со ссылкой на опыт сообщества PostgreSQL (например, в руководстве HikariCP по размеру пула):
> $$\text{Connections} = (\text{CPU Cores} \times 2) + \text{Spindle (число независимых дисков)}$$
> Для 8-ядерного сервера БД оптимально **16–30 соединений на инстанс**. Если сервисов несколько — суммарный пул не должен превышать лимит `max_connections` в `postgresql.conf` (за вычетом резерва суперпользователя).

---

### 1.4. Типичные утечки соединений и памяти (Resource Leaks)

#### Ловушка 1: Забытый `rows.Close()`
```go
// ❌ КАТАСТРОФА: Утечка соединения из пула!
rows, err := pool.Query(ctx, "SELECT id, name FROM movies")
if err != nil {
    return err
}
// Если функция завершится по ошибке внутри цикла, rows НЕ закроется, 
// и соединение НАВСЕГДА останется заблокированным в статусе "In Use".

// ✅ ПРАВИЛЬНО:
rows, err := pool.Query(ctx, "SELECT id, name FROM movies")
if err != nil {
    return err
}
defer rows.Close() // Гарантированный возврат соединения в пул!
```

#### Ловушка 2: Игнорирование `rows.Err()`
```go
for rows.Next() {
    if err := rows.Scan(&id, &name); err != nil {
        return err
    }
}
// ❌ ОШИБКА: Если сетевой сбой произошел в середине чтения строк, 
// цикл Next() просто вернет false! Вы вернете клиенту неполные данные без ошибки.

// ✅ ПРАВИЛЬНО:
if err := rows.Err(); err != nil {
    return fmt.Errorf("ошибка чтения потока строк: %w", err)
}
```

---

## 2. ACID, Транзакции и Конкурентность

ACID — это фундамент надежности транзакционных СУБД:
- **Atomicity (Атомарность):** Всё или ничего. Если одна операция упала, откатываются все.
- **Consistency (Согласованность):** Переход из одного валидного состояния в другое с соблюдением всех ограничений (`CHECK`, `FOREIGN KEY`, `UNIQUE`).
- **Isolation (Изолированность):** Параллельные транзакции не должны влиять на результат друг друга.
- **Durability (Надежность / Долговечность):** После `COMMIT` данные гарантированно сохранены в WAL-логе на диске даже при внезапном отключении питания.

> [!NOTE]
> `sync.Mutex` в процессе **не** защищает строки БД и не заменяет изоляцию транзакций: мьютекс виден только горутинам одного инстанса. Конкурентный доступ к данным во внешнем хранилище закрывают транзакции / row-lock’и СУБД, а не `Lock` вокруг `db.Exec`. См. правило Боднера в [шпаргалке chan vs Mutex](03-go-core-concurrency.md#шпаргалка-выбора-канал-или-мьютекс-learning-go).

---

### 2.1. Анатомия транзакции в Go: Безопасный паттерн с defer Rollback

В Go каноничный паттерн выполнения транзакции защищает код от паник и утечек:

```go
// amount — сумма в минимальных единицах (копейки/центы) в виде целого числа: float для денег использовать нельзя (см. Том 1, раздел 0.3)
func TransferMoney(ctx context.Context, pool *pgxpool.Pool, fromID, toID int64, amount int64) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("ошибка начала транзакции: %w", err)
	}
	// Золотое правило: defer Rollback безопасен!
	// Если дойдет до tx.Commit(), последующий Rollback вернет pgx.ErrTxClosed —
	// мы эту ошибку намеренно не проверяем, и она ни на что не влияет.
	defer tx.Rollback(ctx)

	// 1. Списание
	_, err = tx.Exec(ctx, "UPDATE accounts SET balance = balance - $1 WHERE id = $2", amount, fromID)
	if err != nil {
		return fmt.Errorf("ошибка списания: %w", err)
	}

	// 2. Зачисление
	_, err = tx.Exec(ctx, "UPDATE accounts SET balance = balance + $1 WHERE id = $2", amount, toID)
	if err != nil {
		return fmt.Errorf("ошибка зачисления: %w", err)
	}

	// 3. Фиксация транзакции:
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("ошибка коммита: %w", err)
	}

	return nil
}
```

> ⚠️ В боевом коде нужно ещё: (1) проверять, что на счёте достаточно средств (обычно `UPDATE ... WHERE id = $2 AND balance >= $1` и проверка `RowsAffected()`); (2) избегать взаимоблокировок при встречных переводах (A→B и B→A одновременно): блокируйте строки в **одном и том же порядке**, например по возрастанию `id` (`SELECT ... WHERE id IN ($1,$2) ORDER BY id FOR UPDATE`).

---

### 2.2. Уровни изоляции транзакций, аномалии данных и механика PostgreSQL

> [!IMPORTANT]
> 🎓 **Топ-вопрос для Middle+/Senior собеседований:**  
> *«Какие уровни изоляции транзакций определены стандартом SQL-92 и чем реализация в PostgreSQL отличается от стандарта? В какой момент создаётся Snapshot в Read Committed и Repeatable Read? Что такое Lost Update и Write Skew? Как правильно обрабатывать ошибку 40001 в Go?»*

---

#### 1. Матрица уровней изоляции: Стандарт SQL-92 vs Реальность PostgreSQL

Стандарт SQL-92 определил 4 классических уровня изоляции, ориентируясь на блокировочные СУБД (2PL — Two-Phase Locking). В современных СУБД на базе MVCC (PostgreSQL) гарантии существенно строже:

| Уровень изоляции | Грязное чтение (*Dirty Read*) | Потерянное обновление (*Lost Update*) | Неповторяемое чтение (*Non-Repeatable Read*) | Фантомное чтение (*Phantom Read*) | Перекос записи (*Write Skew*) | Аномалия сериализации (*Serialization Failure*) |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **Read Uncommitted** | ❌ Возможен *(по стандарту)*<br/>✅ **Защищен в PG** | ❌ Возможен | ❌ Возможен | ❌ Возможен | ❌ Возможен | ❌ Возможен |
| **Read Committed** *(дефолт в PostgreSQL)* | ✅ **Защищен** | ❌ **Возможен!** *(аномалия №1)* | ❌ **Возможен** | ❌ **Возможен** | ❌ **Возможен** | ❌ **Возможен** |
| **Repeatable Read** *(Snapshot Isolation в PG)* | ✅ **Защищен** | ✅ **Защищен** *(first-committer-wins)* | ✅ **Защищен** | ✅ **Защищен в PG!** *(в стандарте нет)* | ❌ **Возможен!** *(Write Skew)* | ❌ **Возможен** |
| **Serializable** *(SSI — Serializable Snapshot Isolation)* | ✅ **Защищен** | ✅ **Защищен** | ✅ **Защищен** | ✅ **Защищен** | ✅ **Защищен** | ✅ **Защищен** *(полная сериализуемость)* |

##### 💡 Две главные архитектурные ловушки PostgreSQL:
1. **`Read Uncommitted` в PostgreSQL физически работает как `Read Committed`:**  
   В архитектуре MVCC PostgreSQL строки никогда не перезаписываются на месте (создаются версии строк с метаданными `xmin`/`xmax`). Транзакция в принципе не может прочитать незакоммиченную версию чужой строки. Поэтому объявление `SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED` в PostgreSQL молча повышается до `Read Committed`.
2. **`Repeatable Read` в PostgreSQL строже стандарта SQL-92:**  
   По стандарту SQL-92 уровень `Repeatable Read` допускает фантомные строки (*Phantom Read*). Однако PostgreSQL реализует этот уровень через **Snapshot Isolation (изоляцию снимков)**: транзакция «замораживает» весь снимок базы данных на момент первого запроса. Поэтому в PostgreSQL на `Repeatable Read` **фантомных чтений быть не может**! Но остаётся коварная аномалия — **Write Skew**.

---

#### 2. Анатомия 5 аномалий данных

1. **Грязное чтение (Dirty Read / G1):**  
   Транзакция $A$ прочитала строку, которую изменила незакоммиченная транзакция $B$. Затем транзакция $B$ откатилась (`ROLLBACK`). Транзакция $A$ оперирует данными, которых никогда не существовало в базе данных.
2. **Неповторяемое чтение (Non-Repeatable Read / Fuzzy Read / G2a):**  
   Транзакция $A$ читает баланс клиента `SELECT balance FROM accounts WHERE id = 1` и видит `100`. В этот момент транзакция $B$ переводит баланс в `200` и коммитится (`COMMIT`). Транзакция $A$ повторно выполняет тот же `SELECT` и видит уже `200`. В рамках одной транзакции повторное чтение одной и той же строки вернуло разные результаты.
3. **Фантомное чтение (Phantom Read / G2b):**  
   Транзакция $A$ выполняет диапазонный запрос: `SELECT count(*) FROM users WHERE age > 18` и получает `10`. В этот момент транзакция $B$ вставляет новую строку `(name: "John", age: 20)` и коммитится. Повторный `SELECT` в транзакции $A$ возвращает уже `11`. Появилась «строка-фантом».
4. **Потерянное обновление (Lost Update / P4):**  
   Две транзакции одновременно читают одно значение, модифицируют его в памяти приложения и записывают обратно. Вторая транзакция перезаписывает изменения первой, бесследно уничтожая результат её работы.
5. **Перекос записи (Write Skew / G-skew):**  
   Две транзакции читают перекрывающиеся наборы данных, но модифицируют **разные непересекающиеся строки**, тем самым взаимно нарушая общий бизнес-инвариант системы.

---

#### 3. Механика создания снимков (Snapshot): Statement-level vs Transaction-level

Ключевой технический вопрос: *«Когда именно PostgreSQL фиксирует снимок видимости данных?»*

```mermaid
flowchart TD
    subgraph RC ["<b>Read Committed: Statement-Level Snapshot</b>"]
        direction TB
        RC_START["BEGIN TRANSACTION"] --> RC_S1["<b>SELECT #1:</b> Создаётся Snapshot 1"]
        RC_S1 --> RC_T2["<i>Транзакция B закоммитила изменения</i>"]
        RC_T2 --> RC_S2["<b>SELECT #2:</b> Создаётся НОВЫЙ Snapshot 2<br/>(видит изменения Транзакции B!)"]
    end

    subgraph RR ["<b>Repeatable Read: Transaction-Level Snapshot</b>"]
        direction TB
        RR_START["BEGIN TRANSACTION"] --> RR_S1["<b>SELECT #1:</b> Создаётся ЕДИНЫЙ Snapshot"]
        RR_S1 --> RR_T2["<i>Транзакция B закоммитила изменения</i>"]
        RR_T2 --> RR_S2["<b>SELECT #2:</b> Используется исходный Snapshot 1<br/>(изменения Транзакции B НЕ видны!)"]
    end

    style RC fill:#2c3e50,stroke:#34495e,stroke-width:2px,color:#fff
    style RR fill:#16a085,stroke:#1abc9c,stroke-width:2px,color:#fff
    style RC_S2 fill:#e74c3c,stroke:#c0392b,stroke-width:2px,color:#fff
    style RR_S2 fill:#27ae60,stroke:#229954,stroke-width:2px,color:#fff
```

* **В `Read Committed`:** новый снимок видимости строк создаётся **перед началом выполнения КАЖДОГО отдельного SQL-запроса (`statement`)**. Если между двумя запросами внутри одной транзакции в базу закоммитились другие данные, второй запрос их увидит.
* **В `Repeatable Read`:** снимок создаётся **один раз на первом запросе транзакции** (или при вызове `BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ`). Вся транзакция живёт в «замороженном» слепке времени.

---

#### 4. Аномалия Lost Update под микроскопом: Read Committed vs Repeatable Read

##### Сценарий в `Read Committed` (Тихая потеря денег):
```sql
-- Начальное состояние: balance = 100

-- Транзакция 1: начисление зарплаты +50
Tx1: BEGIN;
Tx1: SELECT balance FROM accounts WHERE id = 1; -- прочитал 100
-- Приложение рассчитывает в коде: newBalance = 100 + 50 = 150

-- В этот момент Транзакция 2 списывает абонентскую плату -30
Tx2: BEGIN;
Tx2: SELECT balance FROM accounts WHERE id = 1; -- прочитал 100
-- Приложение рассчитывает в коде: newBalance = 100 - 30 = 70

Tx1: UPDATE accounts SET balance = 150 WHERE id = 1;
Tx1: COMMIT; -- Баланс стал 150

Tx2: UPDATE accounts SET balance = 70 WHERE id = 1; -- Перетёр 150!
Tx2: COMMIT; -- Баланс стал 70! Пополнение на 50 БЕССЛЕДНО ПОТЕРЯНО!
```

##### Как бороться с Lost Update:
1. **Способ 1: Атомарный SQL без выноса логики в приложение (Best Practice для простых операций):**
   ```sql
   -- СУБД сама атомарно блокирует строку и обновляет актуальное значение:
   UPDATE accounts SET balance = balance + 50 WHERE id = 1;
   ```
2. **Способ 2: Пессимистическая блокировка `SELECT ... FOR UPDATE` (в Read Committed):**
   ```sql
   SELECT balance FROM accounts WHERE id = 1 FOR UPDATE; -- Tx2 будет ждать завершения Tx1
   ```
3. **Способ 3: Переход на `Repeatable Read` (First-Committer-Wins):**
   В PostgreSQL на уровне `Repeatable Read` при попытке второй транзакции обновить строку, изменённую параллельной транзакцией после старта снимка, PostgreSQL **мгновенно прерывает вторую транзакцию с ошибкой**:
   ```text
   ERROR: could not serialize access due to concurrent update (SQLSTATE 40001)
   ```
   Вторая транзакция не портит данные, а откатывается, позволяя приложению безопасно повторить операцию.

---

#### 5. Аномалия Write Skew под микроскопом (Задача «Дежурные врачи / Doctor on-call»)

> [!WARNING]
> ⚠️ **Главный парадокс Write Skew:**  
> Почему `Repeatable Read` **НЕ спасает** от Write Skew, хотя защищает от Lost Update?  
> Потому что транзакции изменяют **разные строки таблицы**! Блокировки строк не конфликтуют, но общее бизнес-ограничение (инвариант) нарушается.

```mermaid
sequenceDiagram
    autonumber
    actor Alice as Врач Алиса (Tx 1)
    participant DB as PostgreSQL (Repeatable Read)
    actor Bob as Врач Боб (Tx 2)

    Note over DB: Инвариант больницы: хотя бы 1 врач на смене!<br/>Врачи: Алиса (on_call=true), Боб (on_call=true)

    Alice->>DB: BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ
    Bob->>DB: BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ

    Alice->>DB: SELECT count(*) FROM doctors WHERE on_call = true;
    DB-->>Alice: 2 (Алиса видит: дежурят двое, значит можно сняться)

    Bob->>DB: SELECT count(*) FROM doctors WHERE on_call = true;
    DB-->>Bob: 2 (Боб видит: дежурят двое, значит можно сняться)

    Alice->>DB: UPDATE doctors SET on_call = false WHERE name = 'Alice';
    DB-->>Alice: OK (строка Алисы обновлена)

    Bob->>DB: UPDATE doctors SET on_call = false WHERE name = 'Bob';
    DB-->>Bob: OK (строка Боба обновлена — конфликта строк нет!)

    Alice->>DB: COMMIT;
    DB-->>Alice: OK

    Bob->>DB: COMMIT;
    DB-->>Bob: OK (Repeatable Read успешно фиксирует обе транзакции!)

    Note over DB: 🚨 КАТАСТРОФА: on_call = 0 врачей!<br/>В больнице не осталось ни одного врача!
```

##### Как решить Write Skew:
1. **Решение через `Serializable` (SSI — Serializable Snapshot Isolation):**  
   PostgreSQL использует предикатные блокировки памяти (**SIREAD locks**). База отслеживает зависимости чтения-записи ($rw$-antidependency). Когда Боб попытается сделать `COMMIT`, PostgreSQL обнаружит цикл зависимостей и прервёт транзакцию Боба:
   ```text
   ERROR: could not serialize access due to read/write dependencies among transactions (SQLSTATE 40001)
   ```
2. **Решение через явный `SELECT FOR UPDATE` в `Read Committed`:**
   ```sql
   -- Блокируем ВСЕХ дежурных врачей на время проверки:
   SELECT * FROM doctors WHERE on_call = true FOR UPDATE;
   ```

---

#### 6. Production Go Pattern: Transaction Retry Loop для ошибки `40001 (serialization_failure)`

> [!CAUTION]
> При использовании уровней `Repeatable Read` и `Serializable` отмена транзакций с ошибкой `40001 (serialization_failure)` — это **штатное поведение базы данных при конкуренции, а не аппаратный сбой**.  
> Если приложение на Go не реализует механизм повторных попыток (**Retry Loop**), сервис будет регулярно отвечать пользователям ошибками HTTP 500!

##### Идиоматичная реализация функции-обёртки на Go (`pgxpool`):

```go
package db

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RunInTxWithRetry выполняет транзакцию с автоматическим повтором при ошибках сериализации (40001)
// и дедлоках (40P01) с экспоненциальной задержкой и джиттером (Full Jitter).
func RunInTxWithRetry(
	ctx context.Context,
	pool *pgxpool.Pool,
	opts pgx.TxOptions,
	maxRetries int,
	baseDelay time.Duration,
	fn func(tx pgx.Tx) error,
) error {
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		// Проверяем контекст перед каждой попыткой:
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("контекст отменён до завершения попытки: %w", err)
		}

		err := runSingleTx(ctx, pool, opts, fn)
		if err == nil {
			return nil // Успешное выполнение
		}

		// Проверяем, является ли ошибка конфликтом сериализации (40001) или дедлоком (40P01):
		if isRetryableTxError(err) {
			lastErr = err

			// Экспоненциальная задержка: baseDelay * 2^attempt + jitter
			backoff := baseDelay * (1 << attempt)
			jitter := time.Duration(rand.Int64N(int64(backoff / 2)))
			sleepDuration := backoff + jitter

			select {
			case <-time.After(sleepDuration):
				continue // повторяем транзакцию
			case <-ctx.Done():
				return fmt.Errorf("контекст прерван во время ожидания retry: %w", ctx.Err())
			}
		}

		// Любая другая бизнес-ошибка (например, недостаток средств) повтору не подлежит:
		return err
	}

	return fmt.Errorf("превышено число попыток транзакции (%d): %w", maxRetries, lastErr)
}

func runSingleTx(ctx context.Context, pool *pgxpool.Pool, opts pgx.TxOptions, fn func(tx pgx.Tx) error) error {
	tx, err := pool.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("ошибка открытия транзакции: %w", err)
	}
	defer tx.Rollback(ctx) // Безопасный откат, если не было Commit

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("ошибка коммита транзакции: %w", err)
	}

	return nil
}

// isRetryableTxError проверяет SQLSTATE коды ошибок конкуренции PostgreSQL
func isRetryableTxError(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case pgerrcode.SerializationFailure: // "40001"
			return true
		case pgerrcode.DeadlockDetected: // "40P01"
			return true
		}
	}
	return false
}
```

---

#### 7. Тяжёлые аналитические отчёты: Режим `READ ONLY DEFERRABLE`

На уровне изоляции `Serializable` даже чисто читающие транзакции (`SELECT`) могут неожиданно прерываться с ошибкой `40001 serialization_failure`, если пересеклись с пишущими процессами.

Для длительных аналитических выгрузок (например, построение отчёта по миллиарду записей на 10 минут) в PostgreSQL предусмотрен специальный режим:

```sql
BEGIN TRANSACTION ISOLATION LEVEL SERIALIZABLE READ ONLY DEFERRABLE;
```

##### Как работает `DEFERRABLE`:
* Транзакция при старте **может подождать несколько миллисекунд** перед выполнением первого запроса, пока все конфликтующие пишущие транзакции зафиксируются.
* Как только безопасный снимок получен, PostgreSQL гарантирует: **эта транзакция НИКОГДА не завершится ошибкой `serialization_failure` и не будет принудительно прервана!**
* Она не мешает другим транзакциям и читает строго консистентный срез данных.

##### Как задать в Go через `pgx`:
```go
opts := pgx.TxOptions{
    IsoLevel:       pgx.Serializable,
    AccessMode:     pgx.ReadOnly,
    DeferrableMode: pgx.Deferrable,
}

tx, err := pool.BeginTx(ctx, opts)
if err != nil {
    return fmt.Errorf("ошибка открытия deferrable транзакции: %w", err)
}
defer tx.Rollback(ctx)
```

---

### 2.3. Механизм MVCC в PostgreSQL: xmin, xmax, VACUUM и Bloat

В отличие от СУБД, использующих тяжелые блокировки чтения (как ранние версии SQL Server), PostgreSQL использует **MVCC (Multi-Version Concurrency Control)**.

> **Главный девиз MVCC:**  
> *«Писатели не блокируют читателей, а читатели не блокируют писателей».*

Каждая строка (*tuple*) в PostgreSQL на диске содержит скрытые системные поля:
- **`xmin`:** ID транзакции, которая создала (INSERT) эту версию строки.
- **`xmax`:** ID транзакции, которая удалила или обновила (DELETE/UPDATE) эту версию строки (0, если строка жива).

```text
-- Когда выполняется UPDATE users SET balance = 200 WHERE id = 1:
PostgreSQL НЕ перезаписывает старую ячейку на диске!
1. Старая строка: [id=1, balance=100] -> xmax устанавливается в ID текущей транзакции (помечается мертвой).
2. Новая строка:  [id=1, balance=200] -> записывается в новое место диска с xmin = ID текущей транзакции.
```

```mermaid
graph TD
    subgraph TablePage ["Страница таблицы на диске (8 КБ)"]
        T1["Tuple 1 (xmin: 100, xmax: 105) ☠️ Мертвая строка"]
        T2["Tuple 2 (xmin: 105, xmax: 0) 🟢 Живая строка"]
    end
    VACUUM["VACUUM / AutoVacuum"] -.->|Очищает место для повторного использования| T1
```

#### Проблема Bloat (Раздувание таблиц) и роль `VACUUM`:
- Мертвые строки остаются на диске до тех пор, пока их видит хотя бы одна старая активная транзакция.
- Если в приложении зависает транзакция (`idle in transaction`), фоновый процесс `AutoVacuum` не может очистить мертвые строки. Таблица и индексы раздуваются в размерах (**Table Bloat**), запросы начинают тормозить.

---

### 2.4. Блокировки в PostgreSQL: Табличные локи, FOR UPDATE, SKIP LOCKED и Advisory Locks

Блокировки в PostgreSQL делятся на три уровня: **блокировки отношений (таблиц)**, **блокировки строк** и **пользовательские (рекомендательные) блокировки (Advisory Locks)**.

---

#### 1. Уровни блокировок таблиц (Table-Level Locks) и кто их захватывает

Каждая SQL-команда автоматически захватывает блокировку таблицы соответствующего уровня, чтобы предотвратить разрушение схемы данных параллельными операциями:

| Уровень блокировки таблицы | Команды, которые её захватывают | С кем конфликтует |
| :--- | :--- | :--- |
| **`ACCESS SHARE`** | `SELECT` | Только с `ACCESS EXCLUSIVE` |
| **`ROW SHARE`** | `SELECT ... FOR UPDATE / FOR SHARE` | `EXCLUSIVE`, `ACCESS EXCLUSIVE` |
| **`ROW EXCLUSIVE`** | `INSERT`, `UPDATE`, `DELETE` | `SHARE`, `SHARE ROW EXCLUSIVE`, `EXCLUSIVE`, `ACCESS EXCLUSIVE` |
| **`SHARE UPDATE EXCLUSIVE`** | `VACUUM` (без FULL), `ANALYZE`, `CREATE INDEX CONCURRENTLY` | Сам с собой и более строгими (`SHARE` и выше). Разрешает параллельный `INSERT/UPDATE/DELETE`! |
| **`SHARE`** | `CREATE INDEX` (без CONCURRENTLY) | `ROW EXCLUSIVE`, `SHARE ROW EXCLUSIVE`, `EXCLUSIVE`, `ACCESS EXCLUSIVE` (блокирует запись!) |
| **`SHARE ROW EXCLUSIVE`** | `CREATE TRIGGER` | Все, кроме `ACCESS SHARE` и `ROW SHARE` |
| **`EXCLUSIVE`** | `REFRESH MATERIALIZED VIEW` | Все, кроме `ACCESS SHARE` (блокирует даже чтение по `FOR UPDATE`) |
| **`ACCESS EXCLUSIVE`** | `ALTER TABLE`, `DROP TABLE`, `TRUNCATE`, `VACUUM FULL` | **Конфликтует СО ВСЕМИ**, включая обычный `SELECT`! |

```mermaid
graph TD
    subgraph NonBlocking ["Параллельно разрешено (Нет конфликта)"]
        S["SELECT<br/>(ACCESS SHARE)"] <--> W["INSERT / UPDATE / DELETE<br/>(ROW EXCLUSIVE)"]
    end
    subgraph Blocking ["Жесткий конфликт"]
        W2["INSERT / UPDATE / DELETE<br/>(ROW EXCLUSIVE)"] -- БЛОКИРУЕТСЯ И ЖДЕТ --> DDL["ALTER TABLE / TRUNCATE<br/>(ACCESS EXCLUSIVE)"]
        S2["SELECT<br/>(ACCESS SHARE)"] -- БЛОКИРУЕТСЯ И ЖДЕТ --> DDL
    end
```

> [!WARNING]
> 🚨 **Опасность очереди за `ACCESS EXCLUSIVE`:**  
> Если транзакция пытается сделать `ALTER TABLE users ADD COLUMN ...`, она встает в очередь за долгим `SELECT`. Но все последующие быстрые `SELECT` **встают в очередь за этим `ALTER TABLE`**! Вся база данных за секунды забивает `max_connections` и ложится.  
> **Решение:** всегда устанавливать короткий таймаут блокировки перед миграциями: `SET lock_timeout = '2s';`.

---

#### 2. Блокировки строк (Row-Level Locks)

Когда необходимо защитить критические финансовые данные от гонок на уровне базы данных:

```sql
-- Блокирует строку: другие транзакции встанут в очередь и будут ждать Commit/Rollback
SELECT balance FROM accounts WHERE id = 1 FOR UPDATE;
```

Виды строчных блокировок (от мягкой к строгой):
1. **`FOR KEY SHARE`:** блокирует только внешний ключ (гарантирует, что родительскую строку не удалят).
2. **`FOR SHARE`:** разделяемая блокировка (разрешает другим читать с `FOR SHARE`, но блокирует изменение).
3. **`FOR NO KEY UPDATE`:** блокирует обновление всех полей, кроме первичного ключа (используется при обычном `UPDATE` строк).
4. **`FOR UPDATE`:** эксклюзивная блокировка строки. Конфликтует со всеми другими `FOR UPDATE/SHARE`.

#### Модификаторы для очередей задач:
1. **`NOWAIT`:** Если строка уже кем-то заблокирована, запрос не висит в ожидании, а моментально падает с ошибкой `55P03 (lock_not_available)`.
2. **`SKIP LOCKED`:** Идеально для паттерна **Worker Pool / Message Queue на PostgreSQL**. Воркер пропускает заблокированные строки и забирает следующую свободную задачу без конкуренции:

```sql
-- Воркер забирает строго 1 задачу, которую еще никто не обрабатывает
-- (выполняется ВНУТРИ транзакции: блокировка держится до её COMMIT/ROLLBACK):
SELECT id, payload 
FROM task_queue 
WHERE status = 'PENDING' 
ORDER BY priority DESC 
LIMIT 1 
FOR UPDATE SKIP LOCKED;
```

---

#### 3. Пользовательские рекомендательные блокировки (Advisory Locks)

**Advisory Locks** — это блокировки на уровне приложения, управляемые ядром PostgreSQL (`pg_locks`), которые **не привязаны к конкретным строкам или таблицам**.  
Они идентифицируются произвольным 64-битным числом (или парой 32-битных чисел) и освобождаются либо вручную, либо автоматически при завершении сессии/транзакции.

##### Сценарий применения:
Когда в микросервисной архитектуре требуется распределенный мьютекс (например, запуск строго одного экземпляра фонового крона или синхронизация пересчета баланса), но нет возможности или желания разворачивать Redis / ZooKeeper / etcd.

```go
// Захват блокировки на время транзакции в Go:
func RunCronOnce(ctx context.Context, pool *pgxpool.Pool, cronID int64) (bool, error) {
    var acquired bool
    // pg_try_advisory_xact_lock моментально возвращает true/false без ожидания
    err := pool.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock($1)", cronID).Scan(&acquired)
    if err != nil {
        return false, err
    }
    if !acquired {
        return false, nil // Другой инстанс сервиса уже выполняет эту работу
    }
    // Выполняем эксклюзивную задачу... Блокировка снимется автоматически при завершении транзакции!
    return true, nil
}
```

---

### 2.5. Оптимистические блокировки (Optimistic Concurrency Control)

Применяется, когда конфликты редки, а блокировать базу через `FOR UPDATE` дорого (высокий RPS).  
Реализуется через версионирование (`version` или `updated_at`):

```sql
-- Таблица имеет поле version INT DEFAULT 1
-- 1. Считываем данные в приложении:
SELECT id, balance, version FROM accounts WHERE id = 1; -- Получили version = 3

-- 2. Обновляем со строгим условием:
UPDATE accounts 
SET balance = 500, version = version + 1 
WHERE id = 1 AND version = 3;
```

В коде на Go проверяется количество затронутых строк (`RowsAffected()`):
```go
tag, err := pool.Exec(ctx, "UPDATE accounts SET balance = $1, version = version + 1 WHERE id = $2 AND version = $3", newBalance, id, oldVersion)
if err != nil {
    return err
}
if tag.RowsAffected() == 0 {
    // Конфликт! Кто-то успел обновить запись раньше нас.
    return ErrOptimisticLockConflict // Повторяем операцию (Retry)
}
```

---

### 2.6. Распределенные транзакции: 2PC, Saga и Transactional Outbox Pattern

В микросервисной архитектуре одна бизнес-операция затрагивает несколько независимых БД.

#### 1. Двухфазный коммит (2PC - Two-Phase Commit)
- Координатор опрашивает узлы: *«Готовы закоммитить?» (Prepare)*. Если все сказали «Да» $\rightarrow$ отправляет команду *«Коммитьте» (Commit)*.
- **Минусы:** Блокирующий протокол, единая точка отказа, крайне медленный для современных распределенных систем.

#### 2. Паттерн Saga (Хореография и Оркестрация)
Серия локальных транзакций. Если один из шагов упал, запускается цепочка **компенсирующих транзакций (Compensating Transactions)**:
- *Пример:* 1. Списали деньги $\rightarrow$ 2. Не удалось забронировать билет $\rightarrow$ Компенсация: возвращаем деньги на счет.

#### 3. Паттерн Transactional Outbox (Решение Dual Write)
Гарантия надежной отправки события в Kafka/RabbitMQ при сохранении в PostgreSQL в рамках **одной локальной транзакции**:

```mermaid
sequenceDiagram
    participant API as Order Service
    participant DB as PostgreSQL (ACID)
    participant Relay as Debezium / Worker
    participant Broker as Kafka

    API->>DB: BEGIN TRANSACTION
    API->>DB: INSERT INTO orders (...)
    API->>DB: INSERT INTO outbox (event_type, payload)
    API->>DB: COMMIT (Атомарно!)
    
    loop Фоновый опрос или CDC
        Relay->>DB: SELECT * FROM outbox WHERE status = 'PENDING'
        Relay->>Broker: Publish Event
        Relay->>DB: UPDATE outbox SET status = 'PROCESSED'
    end
```

---

## 3. Индексы и Внутреннее устройство СУБД

Индекс — это отдельная от таблицы структура данных на диске, ускоряющая поиск за счет поддержания элементов в отсортированном порядке, ценой замедления операций записи (`INSERT`, `UPDATE`, `DELETE`).

---

### 3.1. Устройство B-Tree индекса: Почему поиск работает за O(log N)

Стандартным индексом в PostgreSQL является **B-Tree (сбалансированное дерево)**:

```mermaid
flowchart TD
    Root["Root Page (Корневая страница)"] --> N1["Internal Page (10..50)"]
    Root --> N2["Internal Page (60..100)"]
    N1 --> L1["Leaf Page: 10, 20 (TID: 0x1, 0x2)"]
    N1 --> L2["Leaf Page: 30, 40 (TID: 0x3, 0x4)"]
    N2 --> L3["Leaf Page: 60, 70 (TID: 0x5, 0x6)"]
    N2 --> L4["Leaf Page: 80, 100 (TID: 0x7, 0x8)"]
    L1 <---> L2 <---> L3 <---> L4
```

- **Коэффициент ветвления (Fan-Out):** Каждая страница индекса (8 КБ) вмещает сотни ключей.
- **Глубина (Depth):** Даже при 100 миллионах записей глубина B-Tree дерева составляет всего **3–4 уровня**.
- Чтобы найти строку среди 100 000 000 записей, диску требуется выполнить всего **3–4 чтения страниц**!
- Листовые страницы (*Leaf Pages*) связаны между собой двусвязным списком, что делает сканирование диапазонов (`BETWEEN`, `>`, `<`) исключительно быстрым.

---

### 3.2. Составные индексы и Правило левого префикса

Составной индекс строится по нескольким столбцам:
```sql
CREATE INDEX idx_users_status_created ON users (status, created_at);
```

#### Как B-Tree сортирует данные:
Данные сначала сортируются строго по `status`. Внутри одинаковых значений `status` данные сортируются по `created_at`.

```text
(status, created_at)
('ACTIVE',   '2026-01-01')
('ACTIVE',   '2026-01-02')
('ACTIVE',   '2026-01-03')
('BLOCKED',  '2025-12-01')
```

#### Правило левого префикса:
1. `WHERE status = 'ACTIVE'` $\rightarrow$ ✅ **Индекс работает (Index Scan)**.
2. `WHERE status = 'ACTIVE' AND created_at > '2026-01-01'` $\rightarrow$ ✅ **Индекс работает максимально эффективно**.
3. `WHERE created_at > '2026-01-01'` $\rightarrow$ ❌ **Индекс, как правило, не помогает** (в лучшем случае планировщик выполнит неэффективный полный просмотр индекса), так как ведущий столбец `status` пропущен!

> [!TIP]
> **Порядок столбцов в составном индексе:**  
> Сначала столбцы, по которым в запросах есть условия **равенства** (`=`), затем столбец с диапазоном (`>`, `BETWEEN`) или сортировкой (`ORDER BY`). При прочих равных ставьте раньше столбец с большей селективностью (большим числом уникальных значений). Ориентируйтесь на реальные запросы и `EXPLAIN`, а не на одно универсальное правило.

---

### 3.3. Специализированные индексы: GIN, GiST, BRIN и HASH

| Тип индекса | Принцип работы | Сложность | Когда использовать |
| :--- | :--- | :--- | :--- |
| **B-Tree** | Сбалансированное дерево поиска | $O(\log N)$ | Числа, строки, даты, сравнения `=`, `<`, `>`, `BETWEEN`, `ORDER BY` |
| **HASH** | Динамическая хэш-таблица на диске | $O(1)$ | Только строгое равенство (`=`) по длинным ключам (UUID, токены, URL) |
| **GIN** *(Inverted Index)* | Список соответствий: «элемент $\rightarrow$ ID строк (TID)» | $O(\log N)$ | Массивы `int[]`, полнотекстовый поиск (FTS), документы `JSONB` |
| **GiST** | Обобщенное дерево поиска с иерархией пересечений | $O(\log N)$ | Геоданные (PostGIS), координаты, диапазоны дат (`daterange`) |
| **BRIN** | Хранит только `(MIN, MAX)` значения для блоков страниц | $O(\text{pages})$ | Огромные таблицы (логи, Time-Series), отсортированные по времени |

---

#### 1. Хеш-индекс (HASH Index)

##### Как устроен под капотом:
1. **Хеш-функция:** При вставке значения колонка пропускается через 32-битную хеш-функцию, вычисляя 4-байтный хеш-код.
2. **Бакеты (Buckets) и динамическое хеширование:** Индекс состоит из страниц-корзин (buckets). Номер бакета определяется младшими битами хеш-кода. При переполнении страниц бакета СУБД выделяет страницы переполнения (*overflow pages*). Используется алгоритм линейного хеширования: при росте таблицы корзины расщепляются по одной без блокировки всего индекса.
3. **Хранение данных:** В бакетах хранятся пары `(32-bit hash value, ItemPointer/TID)` — указатели на физическое положение строки в Heap.

```sql
-- Создание Hash-индекса в PostgreSQL:
CREATE INDEX idx_sessions_token ON user_sessions USING HASH (token);

-- Планировщик использует Bitmap Index Scan / Index Scan по равенству:
SELECT user_id, expires_at FROM user_sessions WHERE token = 'a8f9c2d1e0...long_token';
```

##### Преимущества перед B-Tree:
* **Компактность при длинных ключах:** В B-Tree на каждом уровне дерева хранится сам ключ (например, длинный URL или SHA-256 строка на 64+ байт). В Hash-индексе всегда хранится только 4-байтный хеш, поэтому для очень широких колонок Hash-индекс занимает заметно меньше места на диске и в буферном пуле RAM.
* **Константная скорость $O(1)$:** Время поиска не зависит от глубины дерева (в B-Tree это 3–4 чтения страниц, здесь в среднем 1–2).

##### Недостатки и почему на собеседованиях говорят «B-Tree почти всегда лучше»:
1. **Только операция равенства (`=`):** Не поддерживает `>`, `<`, `BETWEEN`, `LIKE 'abc%'`, `IS NULL`.
2. **Не поддерживает сортировку:** Хеш перемешивает данные случайным образом, поэтому `ORDER BY` всегда потребует отдельного узла `Sort` в памяти или на диске.
3. **Только одна колонка:** Нельзя создать составной индекс (`USING HASH (user_id, status)` вызовет синтаксическую ошибку).
4. **Не поддерживает Index Only Scan:** Из-за возможных коллизий 32-битного хеша (разные строки дают одинаковый хеш) СУБД **обязана** перейти в таблицу (Heap) и сверить оригинальное строковое значение.
5. **Исторический фактор (до PostgreSQL 10):** До 10-й версии Hash-индексы не писались в журнал предзаписи (WAL) — при падении сервера требовался полный `REINDEX`, а на Read-реплики такие индексы не передавались. С PG 10 поддержка WAL добавлена, но B-Tree остался стандартом де-факто.

---

#### 2. GIN-индекс (Generalized Inverted Index)
Хранит пары «элемент $\rightarrow$ список строк, где он встречается». Незаменим для поиска внутри `JSONB` и массивов:

```sql
CREATE INDEX idx_movies_metadata ON movies USING GIN (metadata jsonb_path_ops);

-- Запрос выполнится мгновенно через GIN индекс:
SELECT * FROM movies WHERE metadata @> '{"director": "Christopher Nolan"}';
```

---

#### 3. GiST и BRIN индексы
* **GiST (Generalized Search Tree):** Используется для пространственных данных (PostGIS) и исключающих ограничений (`EXCLUDE USING gist`) — например, проверка отсутствия пересекающихся бронирований отеля:
  ```sql
  -- Запрет пересечения интервалов дат для одного номера:
  ALTER TABLE bookings ADD CONSTRAINT no_overlap 
  EXCLUDE USING gist (room_id WITH =, booking_period WITH &&);
  ```
* **BRIN (Block Range Index):** Идеален для миллиардов строк временных рядов (Time-Series / логи), которые вставляются последовательно по `created_at`. Хранит только диапазон `[MIN, MAX]` для блока из 128 страниц таблицы, занимая в сотни раз меньше места, чем B-Tree.

---

### 3.4. Частичные индексы (Partial Index) и Покрывающие индексы (INCLUDE)

#### 1. Частичный индекс (Partial Index)
Индексирует не всю таблицу, а только ее часть с условием `WHERE`. Может существенно сэкономить место на диске и ускорить запись:

```sql
-- Индексируем только активных пользователей (которых в базе всего 2%):
CREATE INDEX idx_active_users ON users (email) WHERE is_active = true;
```

#### 2. Покрывающий индекс (Covering Index с `INCLUDE`)
Позволяет базе данных выполнить **Index Only Scan** — вернуть все запрошенные колонки прямо из самого индекса, вообще **не обращаясь к основной таблице (Heap)**:

```sql
CREATE INDEX idx_orders_user_date ON orders (user_id) INCLUDE (total_amount, status);

-- Запрос достанет total_amount и status прямо из индекса B-Tree:
SELECT user_id, total_amount, status FROM orders WHERE user_id = 42;
```

---

## 4. Анализ и Оптимизация запросов: EXPLAIN ANALYZE и JOINs

### 4.1. Разница между EXPLAIN и EXPLAIN ANALYZE (Buffers, Cost)

- **`EXPLAIN`:** Показывает теоретический план выполнения, рассчитанный оптимизатором на основе статистики распределения данных (запрос **не выполняется физически**). Безопасен для запуска на продакшене даже для `DELETE/UPDATE`.
- **`EXPLAIN (ANALYZE, BUFFERS)`:** **Реально выполняет запрос** на сервере, замеряет точное время каждого узла и считает чтение страниц памяти из системного кэша и диска.
  > [!CAUTION]
  > Никогда не запускайте `EXPLAIN ANALYZE DELETE FROM ...` на продакшене без транзакции с `ROLLBACK`, иначе данные будут реально удалены!

```sql
EXPLAIN (ANALYZE, BUFFERS, COSTS, VERBOSE, TIMING)
SELECT u.name, o.total_amount
FROM users u
JOIN orders o ON u.id = o.user_id
WHERE u.status = 'ACTIVE' AND o.created_at >= '2026-01-01';
```

---

### 4.2. Анатомия реального вывода EXPLAIN (ANALYZE, BUFFERS): чтение плана

План выполнения в PostgreSQL представляет собой **дерево узлов (Node Tree)**. Читать его нужно **снизу вверх (от самых глубоких отступов к корневому узлу)**: сначала выполняются дочерние операции (сканирование таблиц), затем промежуточные (сортировка, соединение), и в конце — результат.

#### Реальный листинг с медленного продакшен-запроса:
```text
Sort  (cost=42315.42..42318.92 rows=1400 width=72) (actual time=142.315..142.420 rows=1250 loops=1)
  Sort Key: o.created_at DESC
  Sort Method: quicksort  Memory: 185kB
  Buffers: shared hit=412 read=12408
  ->  Hash Join  (cost=1850.00..42240.50 rows=1400 width=72) (actual time=24.120..140.050 rows=1250 loops=1)
        Hash Cond: (o.user_id = u.id)
        Buffers: shared hit=412 read=12408
        ->  Seq Scan on orders o  (cost=0.00..38500.00 rows=15200 width=40) (actual time=0.045..128.850 rows=15000 loops=1)
              Filter: (created_at >= '2026-01-01'::date)
              Rows Removed by Filter: 985000
              Buffers: shared hit=102 read=12398
        ->  Hash  (cost=1600.00..1600.00 rows=20000 width=36) (actual time=23.850..23.850 rows=20000 loops=1)
              Buckets: 32768  Batches: 1  Memory Usage: 1350kB
              Buffers: shared hit=310 read=10
              ->  Index Scan using idx_users_status on users u  (cost=0.42..1600.00 rows=20000 width=36) (actual time=0.035..18.200 rows=20000 loops=1)
                    Index Cond: (status = 'ACTIVE'::text)
                    Buffers: shared hit=310 read=10
Planning Time: 0.354 ms
Execution Time: 142.580 ms
```

#### Расшифровка ключевых параметров:

| Параметр | Значение в примере | Что означает и как интерпретировать |
| :--- | :--- | :--- |
| **`cost=A..B`** | `cost=0.00..38500.00` | Оценка планировщика в условных единицах дискового ввода-вывода (`seq_page_cost = 1.0`). $A$ — цена получения первой строки, $B$ — цена завершения всего узла. |
| **`rows=1400`** | `rows=1400` | **Ожидаемое** число строк (по статистике). Если сильно отличается от `actual rows` — статистика устарела, нужен `ANALYZE`. |
| **`actual time=A..B`** | `0.045..128.850` | Реальное время в миллисекундах: старт узла и полное завершение. |
| **`actual rows=15000`** | `rows=15000` | **Фактическое** количество строк, возвращенных узлом. |
| **`loops=1`** | `loops=1` | Сколько раз узел выполнялся. **Внимание:** если `loops=100`, то реальное время узла равно $\text{actual time} \times 100$! |
| **`Rows Removed by Filter`** | **`985 000`** | 🚨 **Главное бутылочное горлышко!** База прочитала 1 000 000 строк и выкинула 985 000, потому что нет индекса по `created_at`. |
| **`Buffers: shared hit`** | `hit=412` | Страницы памяти размером 8 КБ, прочитанные из ОЗУ (`shared_buffers`). Время доступа ~100 наносекунд. |
| **`Buffers: shared read`** | **`read=12408`** | 🚨 Страницы, которых не было в `shared_buffers` и которые пришлось запросить у ОС (с диска или из кэша ОС) ($12408 \times 8\text{ КБ} \approx 97\text{ МБ}$). Это главная причина лагов запроса. |
| **`Sort Method`** | `quicksort Memory` | Сортировка уместилась в памяти (`work_mem`). Если там `external merge Disk` — запрос пишет во временные файлы на диск! |

---

### 4.3. Типы сканирования: Seq Scan, Index Scan, Index Only Scan, Bitmap Scan

```mermaid
graph TD
    subgraph Scans ["Иерархия скорости сканирования в PostgreSQL"]
        IOS["🟢 Index Only Scan (Идеально: чтение строго из B-Tree в RAM, без Heap)"]
        IS["🟡 Index Scan (Хорошо: поиск по индексу -> чтение строки из Heap)"]
        BIS["🟠 Bitmap Index / Heap Scan (Средне: пачка индексов -> битовая карта страниц -> чтение)"]
        SS["🔴 Seq Scan (Опасно: последовательное чтение всей таблицы от корки до корки)"]
    end
```

1. **`Seq Scan` (Sequential Scan):** Полное последовательное чтение всей таблицы с диска. Оправдано только для маленьких справочников (<1000 строк) или когда запрос выбирает >30-40% всех строк таблицы.
2. **`Index Scan`:** Поиск адреса строки (`ItemPointer` / `TID`: страница + смещение) по B-Tree индексу, после чего выполняется физическое чтение самой строки из таблицы (`Heap Table`).
3. **`Index Only Scan`:** Все запрашиваемые столбцы (`SELECT` и `WHERE`) уже содержатся в самом индексе (или добавлены через `INCLUDE`). Таблица на диске не читается вовсе (если `Visibility Map` подтверждает актуальность страниц).
4. **`Bitmap Index Scan` + `Bitmap Heap Scan`:** Применяется, когда строк много или комбинируются два разных индекса через `OR/AND`. Движок строит битовую карту номеров страниц в RAM, сортирует их по физическому порядку на диске и считывает страницы последовательно, избегая случайного скакания по диску.

---

### 4.4. Все виды соединений (JOIN): Логические типы и физические алгоритмы

#### 1. Логические типы JOIN:

```mermaid
flowchart LR
    subgraph LJ ["Логические соединения SQL"]
        direction TB
        IJ["INNER JOIN<br/>(Только пересечение A и B)"]
        LJ2["LEFT JOIN<br/>(Все из A + совпадения из B)"]
        RJ["RIGHT JOIN<br/>(Все из B + совпадения из A)"]
        FJ["FULL OUTER JOIN<br/>(Все из A и B + NULL)"]
        CJ["CROSS JOIN<br/>(Декартово произведение A x B)"]
        SJ["SEMI-JOIN (EXISTS / IN)<br/>(Строки из A, имеющие пару в B, без дублей)"]
        AJ["ANTI-JOIN (NOT EXISTS)<br/>(Строки из A, не имеющие пары в B)"]
    end
```

| Тип JOIN | Описание поведения | Результат при отсутствии пары |
| :--- | :--- | :--- |
| **`INNER JOIN`** | Возвращает строки, для которых условие соединения истинно в **обеих** таблицах. | Строка исключается из результата. |
| **`LEFT [OUTER] JOIN`** | Возвращает **все** строки из левой таблицы. Если в правой совпадений нет — заполняет её поля `NULL`. | Поля правой таблицы становятся `NULL`. |
| **`RIGHT [OUTER] JOIN`** | Зеркален к `LEFT JOIN` (на практике почти всегда заменяется на `LEFT JOIN` для читаемости). | Поля левой таблицы становятся `NULL`. |
| **`FULL [OUTER] JOIN`** | Возвращает все строки из обеих таблиц. Если совпадения нет с любой стороны — ставит `NULL`. | Поля отсутствующей стороны становятся `NULL`. |
| **`CROSS JOIN`** | Декартово произведение: каждая строка таблицы $A$ соединяется с каждой строкой таблицы $B$ ($N \times M$ строк). | Возвращает $N \times M$ строк (условие `ON` отсутствует). |
| **`SELF JOIN`** | Таблица соединяется сама с собой (например, сотрудник и его начальник через `manager_id`). | Зависит от используемого типа (`INNER` или `LEFT`). |
| **`SEMI-JOIN`** | Внутренняя оптимизация PostgreSQL для `WHERE EXISTS (...)` или `WHERE id IN (...)`. Возвращает строку левой таблицы при первом же совпадении и **не раздувает строки**. | Строка исключается. |
| **`ANTI-JOIN`** | Внутренняя оптимизация для `WHERE NOT EXISTS (...)`. Быстрее `NOT IN` и устойчива к `NULL`. | Возвращает только те строки левой таблицы, у которых нет пары. |

> [!NOTE]
> **Устаревший синтаксис через запятую (`FROM a, b`):** запись `SELECT * FROM a, b` без условия `WHERE` означает **`CROSS JOIN`** (декартово произведение), а при добавлении `WHERE a.id = b.a_id` превращается в **`INNER JOIN`**. Практические задачи (включая `NULLS LAST`, `string_agg` и конкурентное списание баланса через `EvalPlanQual`) — в [sql-livecoding-guide.md (Задачи 34–35)](sql-livecoding-guide.md#задача-34-корзины-и-клиенты-customers--carts--топ-10-coalescenulls-last-orphaned-rows-запятая-в-from-и-string_agg).

#### 2. Физические алгоритмы соединения движка:

| Алгоритм соединения | Принцип работы | Временная сложность | Когда выбирается оптимизатором |
| :--- | :--- | :--- | :--- |
| **Nested Loop** | Для каждой строки внешней таблицы ищется совпадение во внутренней (обычно по B-Tree индексу). | $O(N \cdot \log M)$ с индексом, $O(N \cdot M)$ без | Одна таблица очень маленькая (<100 строк), а у второй есть эффективный индекс. |
| **Hash Join** | По меньшей таблице строится хэш-таблица в памяти `work_mem`. Вторая таблица сканируется и сверяется по хэшу. | $O(N + M)$ | Обе таблицы средние/большие, условий по индексу нет, памяти `work_mem` хватает. |
| **Merge Join** | Обе таблицы предварительно сортируются по ключу соединения, после чего сливаются двумя бегущими указателями. | $O(N \log N + M \log M)$ или $O(N + M)$, если уже отсортированы | Большие таблицы, предварительно отсортированные по B-Tree индексам. |

---

### 4.5. Коварная ловушка собеседований: ON vs WHERE при LEFT JOIN

Это один из самых частых вопросов на Middle/Senior собеседованиях.

#### 🎯 В чем разница между:
```sql
-- Запрос 1: Условие в секции ON
SELECT u.id, u.name, o.id as order_id, o.status
FROM users u
LEFT JOIN orders o ON u.id = o.user_id AND o.status = 'COMPLETED';

-- Запрос 2: Условие перенесено в секцию WHERE
SELECT u.id, u.name, o.id as order_id, o.status
FROM users u
LEFT JOIN orders o ON u.id = o.user_id
WHERE o.status = 'COMPLETED';
```

#### 💥 В чем ловушка:
* **Запрос 1 (`AND o.status = 'COMPLETED'` в `ON`):**  
  Фильтрация применяется **до** объединения таблиц. Если у пользователя нет заказов со статусом `COMPLETED`, пользователь **всё равно попадет в итоговую выборку**, а поля `order_id` и `status` будут равны `NULL`. Это истинный `LEFT JOIN`.
* **Запрос 2 (`WHERE o.status = 'COMPLETED'`):**  
  Сначала выполняется `LEFT JOIN` (для пользователей без заказов генерируются строки с `o.status = NULL`). Затем срабатывает блок `WHERE`. Условие `NULL = 'COMPLETED'` возвращает `UNKNOWN` (ложь в булевой логике SQL), и **все пользователи без заказов отфильтровываются**!  
  👉 **Запрос 2 молча превратился в `INNER JOIN`**, сломав бизнес-логику!

---

### 4.6. Декартово произведение и искажение агрегатов при связях 1:N

Частая архитектурная ошибка при составлении отчетов — объединение одной сущности сразу с двумя независимыми дочерними таблицами «один-ко-многим».

#### Проблема (Fan-Out / Cartesian Explosion):
У пользователя 2 заказа (`orders`) и 3 привязанных адреса (`addresses`).
```sql
-- ❌ КАТАСТРОФА: Сумма заказа умножится на количество адресов!
SELECT u.id, SUM(o.amount) as total_spent, COUNT(a.id) as total_addresses
FROM users u
LEFT JOIN orders o ON u.id = o.user_id
LEFT JOIN addresses a ON u.id = a.user_id
GROUP BY u.id;
```
В результате `LEFT JOIN` сгенерирует $2 \times 3 = 6$ строк! `SUM(o.amount)` посчитает каждый заказ **трижды**, а `COUNT(a.id)` вернет 6 вместо 3.

#### ✅ Правильное решение (через предварительную агрегацию в CTE):
```sql
WITH UserOrders AS (
    SELECT user_id, SUM(amount) AS total_spent
    FROM orders
    GROUP BY user_id
),
UserAddresses AS (
    SELECT user_id, COUNT(*) AS total_addresses
    FROM addresses
    GROUP BY user_id
)
SELECT 
    u.id,
    COALESCE(uo.total_spent, 0) AS total_spent,
    COALESCE(ua.total_addresses, 0) AS total_addresses
FROM users u
LEFT JOIN UserOrders uo ON u.id = uo.user_id
LEFT JOIN UserAddresses ua ON u.id = ua.user_id;
```

---

### 4.7. Статистика планировщика и почему индекс может игнорироваться

Частая жалоба на собеседовании: *«Я создал индекс, а база всё равно делает Seq Scan. Почему?»*

#### 5 главных причин:
1. **Низкая селективность данных:** Если условию `WHERE status = 'ACTIVE'` соответствует >20-30% таблицы, PostgreSQL знает, что случайное чтение страниц по индексу будет медленнее, чем последовательное чтение всей таблицы (`Seq Scan`).
2. **Использование функций над колонками:**  
   `WHERE LOWER(email) = 'alex@example.com'` **НЕ использует** индекс на `email`. Нужен функциональный индекс: `CREATE INDEX ON users (LOWER(email))`.
3. **Несовпадение типов данных:**  
   Если тип условия не совпадает с типом колонки, СУБД может привести к нужному типу **значение колонки** (для каждой строки), и индекс перестанет использоваться. Классический пример в MySQL — `WHERE phone = 79991234567` для строкового поля `phone` (число сравнивается со строкой). В PostgreSQL такое сравнение `varchar` с числом вообще вызовет ошибку, но похожая проблема возникает, например, при сравнении `timestamp` с `timestamptz` или `int` с `numeric`, а также при неверном типе параметра, передаваемого драйвером.
4. **Устаревшая статистика планировщика:**  
   Планировщик строит предположения на основе гистограмм таблицы `pg_statistic`. Если в таблицу только что залили миллион строк, нужно выполнить команду: `ANALYZE users;`.
5. **Таблица слишком мала:**  
   Если таблица занимает меньше 10–20 страниц (до 1000 строк), планировщик всегда выберет `Seq Scan`, так как чтение индекса потребует лишних операций ввода-вывода.

---

### 4.8. Практический кейс: Оптимизация запроса от А до Я (1200ms -> 0.4ms)

#### Исходная задача:
В таблице `orders` (5 000 000 строк) нужно выбрать последние 10 оплаченных заказов клиента:
```sql
SELECT id, total_amount, created_at
FROM orders
WHERE user_id = 42 AND status = 'PAID'
ORDER BY created_at DESC
LIMIT 10;
```

#### Исходный план без индексов:
```text
Limit  (cost=105230.00..105230.03 rows=10 width=24) (actual time=1180.450..1180.455 rows=10 loops=1)
  ->  Sort  (cost=105230.00..105231.10 rows=440 width=24) (actual time=1180.448..1180.451 rows=10 loops=1)
        Sort Key: created_at DESC
        Sort Method: top-N heapsort  Memory: 26kB
        ->  Seq Scan on orders  (cost=0.00..102450.00 rows=440 width=24) (actual time=0.080..1175.200 rows=450 loops=1)
              Filter: ((user_id = 42) AND (status = 'PAID'::text))
              Rows Removed by Filter: 4999550
              Buffers: shared hit=1200 read=48500
Planning Time: 0.150 ms
Execution Time: 1180.520 ms
```
* **Диагноз:** `Seq Scan` по 5 млн строк, `Rows Removed by Filter: 4 999 550`, чтение 48 500 блоков с диска. Время: **1.18 секунды**.

#### Решение: Построение покрывающего составного индекса
Для идеального удовлетворения условий `WHERE`, `ORDER BY` и отсутствия обращения к Heap (`Index Only Scan`):
```sql
CREATE INDEX idx_orders_user_status_created 
ON orders (user_id, status, created_at DESC) 
INCLUDE (id, total_amount);
```

> `INCLUDE (id, total_amount)` нужен потому, что запрос выбирает `id, total_amount, created_at`: чтобы получился именно `Index Only Scan`, все выбираемые столбцы должны быть либо ключами индекса, либо в `INCLUDE`. (А чтобы `Heap Fetches` были равны 0, таблица должна быть недавно обработана `VACUUM`.)

#### Оптимизированный план `EXPLAIN (ANALYZE, BUFFERS)`:
```text
Limit  (cost=0.43..1.25 rows=10 width=24) (actual time=0.032..0.045 rows=10 loops=1)
  Buffers: shared hit=4 read=0
  ->  Index Only Scan using idx_orders_user_status_created on orders  (cost=0.43..36.50 rows=440 width=24) (actual time=0.031..0.042 rows=10 loops=1)
        Index Cond: ((user_id = 42) AND (status = 'PAID'::text))
        Heap Fetches: 0
        Buffers: shared hit=4 read=0
Planning Time: 0.120 ms
Execution Time: 0.065 ms
```

#### Результат оптимизации:
* Метод доступа сменился с `Seq Scan` на **`Index Only Scan`**.
* Доступ к таблице (`Heap Fetches`): **0**.
* Чтения с диска (`shared read`): сменились с 48 500 на **0** (всего 4 чтения страниц из буфера ОЗУ `shared hit=4`).
* Время выполнения: **снизилось с 1180 мс до 0.065 мс (ускорение более чем в 18 000 раз!)**.

---

## 5. Продвинутый SQL для Go-разработчика

### 5.0. Фундамент SQL: порядок выполнения запроса, `UNION` vs `UNION ALL`, нормализация (1NF–3NF) и типы данных PostgreSQL

#### 1. Логический порядок выполнения SQL-запроса

Хотя мы пишем запрос начиная с `SELECT`, СУБД логически исполняет его в другом порядке:

`FROM` / `JOIN` → `WHERE` → `GROUP BY` → `HAVING` → `SELECT` *(+ оконные функции)* → `DISTINCT` → `ORDER BY` → `LIMIT` / `OFFSET`

**4 практических следствия для собеседования и отладки:**
1. **`WHERE` выполняется до `GROUP BY`:** поэтому в `WHERE` нельзя использовать агрегатные функции (`SUM()`, `COUNT()`) — для этого существует `HAVING`.
2. **`WHERE` не видит алиасы из `SELECT`:** столбцы из `SELECT` ещё не вычислены на шаге `WHERE` (кроме обращений к исходным колонкам таблицы).
3. **`ORDER BY` выполняется после `SELECT`:** поэтому в `ORDER BY` можно ссылаться на алиасы из `SELECT` (например, `ORDER BY total_amount DESC`).
4. **Оконные функции выполняются на этапе `SELECT`:** т.е. уже *после* `WHERE`, `GROUP BY` и `HAVING`, поэтому фильтровать результат оконной функции (`WHERE rn = 1`) приходится через подзапрос или `CTE`.

#### 2. Операции над множествами: `UNION` vs `UNION ALL`, `INTERSECT`, `EXCEPT`

| Оператор | Поведение | Производительность и когда применять |
| :--- | :--- | :--- |
| **`UNION ALL`** | Склеивает два результата «как есть», сохраняя дубликаты. | $O(N)$ потоково, без сортировки и хэш-таблицы. **Выбор по умолчанию**, если дубликатов быть не может или они нужны. |
| **`UNION`** | Склеивает результаты и **удаляет дубликаты** (`Unique` / `HashAggregate`). | Дороже по CPU и памяти (`work_mem`). Используйте только тогда, когда дедупликация действительно нужна. |
| **`INTERSECT`** | Возвращает только строки, присутствующие в **обоих** запросах. | Аналог пересечения множеств (с дедупликацией; для сохранения повторов — `INTERSECT ALL`). |
| **`EXCEPT`** | Возвращает строки из первого запроса, которых **нет** во втором. | Удобно при сверке таблиц/реестров (`EXCEPT ALL` сохраняет кратность). |

*(Правило: количество и совместимость типов колонок в обеих частях должны совпадать; `ORDER BY` и `LIMIT` ставятся в самом конце для общего результата, либо оборачивают ветки в скобки.)*

#### 3. Нормализация (`1NF`–`BCNF`) и осознанная денормализация

| Нормальная форма | Суть требования | Типовое нарушение и пример исправления |
| :--- | :--- | :--- |
| **1NF** *(Первая)* | Атомарность значений (нет массивов/CSV-строк в одной ячейке для реляционных атрибутов), нет повторяющихся групп столбцов (`phone1, phone2, phone3`). | Вынести телефоны/теги в отдельную связанную таблицу `user_phones(user_id, phone)`. |
| **2NF** *(Вторая)* | Выполнена 1NF + **каждый неключевой столбец зависит от всего первичного ключа целиком**, а не от его части (актуально для составных ключей `(order_id, product_id)`). | Хранение `product_name` в таблице `order_items(order_id, product_id, qty)` → вынести `product_name` в `products(id, name)`. |
| **3NF** *(Третья)* | Выполнена 2NF + **нет транзитивных зависимостей** между неключевыми столбцами ($PK \to A \to B$). | В `orders(id, city_id, city_name)` `city_name` зависит от `city_id`, а не от `id` заказа → хранить `city_name` только в справочнике `cities`. |
| **BCNF** *(Бойса–Кодда)* | Усиленная 3NF: каждый детерминант (левая часть функциональной зависимости) является потенциальным ключом. | Решает редкие аномалии при нескольких перекрывающихся составных ключах. |

> [!TIP]
> **Когда в Highload осознанно нарушают 3NF (Денормализация):**
> 1. **Счётчики и агрегаты на чтение:** хранить `comments_count` в `posts` или `balance` в `wallets` рядом с историей `wallet_transactions`, чтобы не делать дорогой `COUNT(*)` / `SUM()` при каждом запросе.
> 2. **Снимки (Snapshots) исторических данных:** сохранять `price_at_purchase` в `order_items`, чтобы изменение цены товара в каталоге `products` не переписало сумму старых оплаченных заказов.
> **Цена:** усложнение записи — приложение обязано поддерживать консистентность денормализованных полей (в той же ACID-транзакции или асинхронно через Outbox/воркер).

#### 4. Шпаргалка по выбору типов данных в PostgreSQL

| Задача | Рекомендуемый тип | Почему и какие ловушки |
| :--- | :--- | :--- |
| **Первичный ключ (ID)** | `BIGINT` (`GENERATED ALWAYS AS IDENTITY`) или **`UUIDv7`** | Случайный **`UUIDv4`** при миллионах вставок фрагментирует B-Tree индекс (вставки идут в случайные листья), увеличивает размер WAL и вымывает page cache. Последовательный `BIGINT` или сортируемый по времени `UUIDv7` (Go 1.24+/внешние генераторы) пишут в правый край B-Tree. |
| **Дата и время** | **`TIMESTAMPTZ`** (`timestamp with time zone`) | Всегда хранит момент времени в UTC и корректно конвертируется клиентами. `TIMESTAMP` без часового пояса порождает тихие баги при смене TZ/переходе на летнее время. |
| **Строки** | **`TEXT`** *(при лимите — `TEXT` + `CHECK (char_length(col) <= N)`)* | В PostgreSQL `TEXT`, `VARCHAR` и `VARCHAR(N)` хранятся **одинаково** с одинаковой скоростью. Уменьшать лимит через `ALTER TABLE` проще в `CHECK`, чем менять `VARCHAR(N)`. |
| **Деньги** | **`BIGINT`** (в копейках/центах) или **`NUMERIC(18, 2)`** | `REAL` / `DOUBLE PRECISION` (`float64`) дают ошибки округления IEEE 754 (`0.1 + 0.2 != 0.3`). |
| **Полуструктурированные данные** | **`JSONB`** | `JSON` хранит сырой текст и парсится заново при каждом чтении; `JSONB` хранится в бинарном виде и поддерживает GIN-индексы. |

---

### 5.1. Оконные функции (Window Functions): нумерация, ранжирование, LAG и LEAD

Оконная функция выполняет вычисления над набором связанных строк **без группировки (`GROUP BY`) и без сжатия строк**.

#### Синтаксис:
$$\text{FUNCTION()} \quad \textbf{OVER} \quad (\textbf{PARTITION BY} \dots \quad \textbf{ORDER BY} \dots)$$

```sql
-- Задача: Получить Топ-3 самых кассовых фильма в каждом жанре:
WITH ranked_movies AS (
    SELECT 
        id,
        title,
        genre,
        box_office,
        ROW_NUMBER() OVER(PARTITION BY genre ORDER BY box_office DESC) as rank
    FROM movies
)
SELECT title, genre, box_office, rank 
FROM ranked_movies 
WHERE rank <= 3;
```

#### Популярные оконные функции:
* `ROW_NUMBER()`: Строгая сквозная нумерация (1, 2, 3, 4).
* `RANK()`: Одинаковые значения получают одинаковый ранг с пропуском последующих (1, 2, 2, 4).
* `DENSE_RANK()`: Одинаковые значения без пропуска рангов (1, 2, 2, 3).
* `LAG(col, 1)`: Значение из предыдущей строки (например, чтобы вычислить разницу с предыдущим месяцем).
* `LEAD(col, 1)`: Значение из следующей строки.

---

### 5.2. CTE и Рекурсивные запросы (WITH RECURSIVE)

Обычный CTE (*Common Table Expression*) повышает читаемость сложных запросов.  
А с `WITH RECURSIVE` можно обходить иерархии (деревья категорий, организационные структуры, комментарии с ответами):

```sql
-- Рекурсивный обход дерева категорий сверху вниз:
WITH RECURSIVE category_tree AS (
    -- Базовая часть (Anchor member): корень дерева
    SELECT id, name, parent_id, 1 as level
    FROM categories
    WHERE parent_id IS NULL

    UNION ALL

    -- Рекурсивная часть (Recursive member): присоединяем дочерние узлы
    SELECT c.id, c.name, c.parent_id, ct.level + 1
    FROM categories c
    JOIN category_tree ct ON c.parent_id = ct.id
)
SELECT * FROM category_tree ORDER BY level, name;
```

---

### 5.3. Работа с JSONB: Индексация и операторы поиска в Go

PostgreSQL поддерживает `JSONB` — декомпозированный бинарный формат хранения JSON с поддержкой быстрой индексации:

```sql
-- Оператор @> (содержит ли JSON заданную пару ключ-значение):
SELECT * FROM users WHERE settings @> '{"theme": "dark"}';

-- Извлечение скалярного значения оператором ->> (текст):
SELECT settings->>'language' FROM users WHERE id = 1;
```

#### Обработка JSONB в Go:
```go
type UserSettings struct {
	Theme    string `json:"theme"`
	Language string `json:"language"`
}

var settings UserSettings
err := pool.QueryRow(ctx, "SELECT settings FROM users WHERE id = $1", userID).Scan(&settings)
// pgx автоматически сериализует/десериализует структуры в JSONB поля!
```

---

### 5.4. Партиционирование таблиц (Range, List, Hash Partitioning)

Когда таблица превышает сотни гигабайт или миллиарды строк, B-Tree перестает помещаться в оперативную память.  
Решение: **Декларативное секционирование (Partitioning)**.

```mermaid
graph TD
    Main["Таблица audit_logs (Партиционирована по дате)"]
    Main --> P1["audit_logs_2026_01 (1 янв - 31 янв)"]
    Main --> P2["audit_logs_2026_02 (1 фев - 28 фев)"]
    Main --> P3["audit_logs_2026_03 (1 мар - 31 мар)"]
```

```sql
CREATE TABLE audit_logs (
    id BIGINT GENERATED ALWAYS AS IDENTITY,
    created_at TIMESTAMPTZ NOT NULL,
    payload TEXT,
    PRIMARY KEY (id, created_at) -- в партиционированной таблице ключ обязан содержать столбец партиционирования
) PARTITION BY RANGE (created_at);

-- Дочерняя секция за Январь 2026:
CREATE TABLE audit_logs_2026_01 PARTITION OF audit_logs
    FOR VALUES FROM ('2026-01-01') TO ('2026-02-01');
```

> [!NOTE]
> **Partition Pruning:**  
> Если запрос содержит `WHERE created_at >= '2026-01-10' AND created_at < '2026-01-20'`, PostgreSQL на этапе планирования исключит все остальные секции и будет читать строго одну партицию `audit_logs_2026_01`.

---

## 6. In-Memory БД и NoSQL: Redis & MongoDB

### 6.0. Классификация NoSQL и ограничения реляционной модели

> [!NOTE]
> **Ограничения табличной реляционной модели:**
> 1. **Разреженность данных (Sparse Data):** В e-commerce каталогах с тысячами разнородных товаров (электроника, одежда, книги) реляционная модель вынуждает создавать сотни столбцов, большинство из которых заполнены `NULL`.
> 2. **Негибкость схемы (Schema Rigidity):** Добавление новых динамических атрибутов требует миграции `ALTER TABLE`, что на терабайтных базах приводит к блокировкам.
> 3. **Горизонтальное масштабирование:** Строгие ACID-гарантии (особенно распределенные транзакции) крайне сложно и дорого масштабировать горизонтально на сотни узлов шардинга.

#### Основные классы NoSQL баз данных:

| Тип NoSQL | Принцип организации данных | Типовое применение | Представители |
| :--- | :--- | :--- | :--- |
| **Документные (Document)** | Слабоструктурированные иерархические документы (JSON/BSON) | Каталоги товаров, профили пользователей, CMS, блоги | **MongoDB**, CouchDB |
| **Ключ-значение (Key-Value)** | Ассоциативный массив (хэш-таблица: ключ -> произвольное значение) | Кэш ответов, сессии, корзины покупок, токены | **Redis**, DynamoDB |
| **Колоночные OLAP (Columnar)** | Хранение данных на диске не по строкам, а по столбцам (векторное сканирование) | Аналитические агрегации (OLAP), события, метрики, логи | **ClickHouse** |
| **Ширококолоночные (Wide-Column / LSM-Tree)** | Секционирование строк по `Partition Key` и сортировка внутри партиции по `Clustering Key` | Высоконагруженная запись и последовательное чтение ленты (комментарии к посту, сообщения чата, IoT) | **Apache Cassandra**, ScyllaDB |
| **Графовые (Graph)** | Узлы (Nodes), ребра (Edges) и их свойства | Социальные графы, рекомендации, системы безопасности | **Neo4j**, OrientDB |

#### Соответствие терминов: PostgreSQL vs MongoDB

| Концепция RDBMS (PostgreSQL) | Концепция NoSQL (MongoDB) | Описание |
| :--- | :--- | :--- |
| База данных (`Database`) | База данных (`Database`) | Логическая группировка данных |
| Таблица (`Table`) | **Коллекция (`Collection`)** | Множество документов без жесткой фиксированной схемы |
| Строка (`Row`) | **Документ (`Document` в BSON)** | Самодостаточная запись со своими полями и типами |
| Столбец (`Column`) | **Ключ / Поле (`Field / Key`)** | Атрибут внутри документа |
| Индекс (`B-Tree Index`) | Индекс (`Index`) | Структура для быстрого поиска |
| Запрос `SELECT` | Метод `collection.Find()` | Поиск документов по фильтру-шаблону |
| `INSERT INTO` | `InsertOne()` / `InsertMany()` | Вставка документов |
| `UPDATE` | `UpdateOne()` / `UpdateMany()` | Модификация полей через операторы `$set`, `$inc` |
| `DELETE` | `DeleteOne()` / `DeleteMany()` | Удаление документов |

---

### 6.1. Структуры данных Redis и сценарии применения в Go

| Тип данных | Внутренняя структура | Сценарий применения в Go |
| :--- | :--- | :--- |
| **String** | SDS (Simple Dynamic String) | Кэш JSON-ответов, счетчики (`INCRBY`), JWT сессии с TTL |
| **Hash** | ListPack (ранее ZipList) / HashTable | Хранение профилей пользователей (доступ к отдельному полю `HGET user:1 name`) |
| **List** | QuickList (двусвязный список компактных блоков listpack) | Очередь сообщений (`LPUSH` / `RPOP`), лента событий |
| **Set** | IntSet / HashTable | Уникальные IP-адреса, теги, проверка членства (`SISMEMBER`) |
| **Sorted Set (ZSET)** | **SkipList (Список с пропусками) + Hash** | Лидерборды игроков, Rate Limiter со скользящим окном |
| **Bitmap** | Битовые массивы | Учет ежедневного онлайна (1 бит на ID пользователя: 10 млн пользователей = 1.2 МБ RAM) |

---

### 6.2. Паттерны кэширования: Cache-Aside, Write-Through, Write-Behind

```mermaid
sequenceDiagram
    autonumber
    participant App as Go Service
    participant Cache as Redis
    participant DB as PostgreSQL

    Note over App,DB: Паттерн Cache-Aside (Lazy Loading)
    App->>Cache: GET movie:42
    alt Cache Hit (Попадание)
        Cache-->>App: Возврат данных
    else Cache Miss (Промах)
        Cache-->>App: nil (Не найдено)
        App->>DB: SELECT * FROM movies WHERE id = 42
        DB-->>App: Данные из таблицы
        App->>Cache: SET movie:42 (TTL 10m)
        App-->>App: Возврат клиенту
    end
```

1. **Cache-Aside (Самый популярный):** Сервис сам проверяет кэш. При промахе читает БД и заполняет кэш.
2. **Write-Through:** Сервис пишет в кэш, а кэш синхронно записывает в БД.
3. **Write-Behind (Write-Back):** Сервис пишет в кэш с подтверждением за 1 мс, а фоновый воркер асинхронно пачками сбрасывает данные в PostgreSQL.

---

### 6.3. Аварии кэша: Cache Stampede (Thundering Herd), Avalanche, Penetration

#### 1. Cache Stampede / Thundering Herd (Шторм промахов)
* **Сценарий:** Кэш популярного фильма с высоким трафиком (10 000 RPS) истек по TTL.
* **Катастрофа:** Все 10 000 параллельных горутин одновременно получили промах и пошли делать тяжелый запрос в PostgreSQL. База падает от перегрузки CPU.
* **Решение:** Библиотека `singleflight` (`golang.org/x/sync/singleflight`) в Go «схлопывает» параллельные запросы к одному ключу:

```go
import "golang.org/x/sync/singleflight"

var g singleflight.Group

func GetMovie(ctx context.Context, id int64) (*Movie, error) {
    key := fmt.Sprintf("movie:%d", id)
    
    // Пробуем взять из кэша
    if m, err := getFromRedis(ctx, key); err == nil {
        return m, nil
    }

    // singleflight гарантирует: только ОДНА горутина пойдет в БД,
    // остальные 9 999 подождут ее результата и разделят его!
    // (Нюанс: функция выполняется с ctx первого вызвавшего — если он отменится, ошибку получат и все ожидающие;
    // поэтому для загрузки в кэш иногда берут отдельный контекст с таймаутом.)
    data, err, _ := g.Do(key, func() (any, error) {
        m, err := getFromPostgres(ctx, id)
        if err != nil {
            return nil, err
        }
        _ = saveToRedis(ctx, key, m, 10*time.Minute)
        return m, nil
    })

    if err != nil {
        return nil, err
    }
    return data.(*Movie), nil
}
```

#### 2. Cache Avalanche (Лавина кэша)
* **Сценарий:** 1 000 000 ключей кэша были записаны ночью одновременно с одинаковым TTL в 1 час. Через ровно 1 час все они одномоментно удаляются.
* **Решение:** **Рандомизация TTL (Jitter)**: `ttl := baseTTL + time.Duration(rand.Intn(300)) * time.Second`.

#### 3. Cache Penetration (Пробитие кэша)
* **Сценарий:** Злоумышленник целенаправленно запрашивает несуществующие ID (`id = -99999`). Кэш пуст, база тоже ничего не находит, каждый запрос бьет в диск.
* **Решение:** 1. Кэшировать пустой результат на 1 минуту (`SET key "nil" EX 60`). 2. Фильтр Блума (*Bloom Filter*) перед базой.

---

### 6.4. Распределенные блокировки (Distributed Lock: SET NX EX и Redlock)

Когда у сервиса 10 реплик в Kubernetes, обычный `sync.Mutex` работает только внутри одного пода. Для межсервисной блокировки используют Redis:

```go
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Locker struct {
	rdb *redis.Client
}

// Захват блокировки:
func (l *Locker) AcquireLock(ctx context.Context, key string, ttl time.Duration) (string, bool, error) {
	// Генерируем уникальный random token владельца блокировки
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", false, fmt.Errorf("ошибка генерации токена: %w", err)
	}
	token := hex.EncodeToString(b)

	// SET key token NX EX ttl (Атомарно: только если ключа не было)
	ok, err := l.rdb.SetNX(ctx, key, token, ttl).Result()
	return token, ok, err
}

// Безопасный релиз через Lua-скрипт (Атомарная проверка, что токен наш):
const releaseScript = `
if redis.call("get", KEYS[1]) == ARGV[1] then
    return redis.call("del", KEYS[1])
else
    return 0
end
`

func (l *Locker) ReleaseLock(ctx context.Context, key, token string) error {
	return l.rdb.Eval(ctx, releaseScript, []string{key}, token).Err()
}
```

> [!CAUTION]
> **Почему нельзя просто вызвать `DEL key` без Lua?**  
> Если операция выполнялась дольше TTL, блокировка истекла, и ее захватил *Сервис B*. Если *Сервис A* вызовет `DEL`, он снимет **чужую блокировку**, что приведет к состоянию гонки!

#### Redlock и границы применимости

Блокировка `SET NX EX` на **одном** экземпляре Redis теряет гарантии при его отказе (реплика может не успеть получить ключ, и лок будет выдан дважды). **Redlock** — алгоритм из документации Redis: клиент пытается захватить лок на **N ≥ 3 (обычно 5) независимых** узлах и считает лок полученным, только если захвачено большинство узлов за время, меньшее TTL. В Go его реализует библиотека `github.com/go-redsync/redsync`.

У Redlock есть известная критика (Мартин Клеппман): он зависит от предположений о часах и паузах процессов, и **не даёт гарантии взаимного исключения** при задержках (GC, сеть). Если нарушение взаимного исключения приведёт к порче данных, а не просто к лишней работе, используют **fencing token** (растущий номер, который проверяет само защищаемое хранилище), либо блокировки в самой БД (`pg_advisory_lock`), либо консенсус-системы (etcd, ZooKeeper).

---

### 6.5. Ограничения горизонтального масштабирования реляционных СУБД: фундаментальные причины и архитектурные решения

> [!IMPORTANT]
> **Классический вопрос Senior/Lead собеседования:**  
> *«Почему реляционные базы данных (PostgreSQL, MySQL) не могут масштабироваться горизонтально без ограничений, как это делают Cassandra или Kafka? В какие физические и теоретические пределы они упираются и как эти проблемы решаются на практике?»*

#### 1. Фундаментальные причины, почему реляционные БД не масштабируются горизонтально «из коробки»:

```mermaid
mindmap
  root((Пределы горизонтального масштабирования РСУБД))
    Теорема CAP и PACELC
      Сетевые разделения P
      Задержка синхронизации L vs C
      Строгая консистентность CP
    Распределенный ACID и 2PC
      Двухфазный коммит Prepare + Commit
      Блокировка строк на время сетевого RTT
      Лавина дедлоков и падение Throughput
    Межшардовые операции
      Cross-Shard JOINs
      Пересылка гигабайт данных по сети
      Распределенные GROUP BY и сортировки
    Глобальная целостность
      Проверка UNIQUE по всем узлам
      Foreign Keys между шардами
      Единые последовательности SERIAL / Sequences
```

##### 1. Теорема CAP и компромисс PACELC:
- **CAP-теорема:** в любой распределенной системе при разделении сети (**P**artition Tolerance) необходимо жертвовать либо доступностью (**A**vailability), либо строгой согласованностью (**C**onsistency). Традиционные РСУБД спроектированы для одиночных серверов как строгие $CA$-системы, а в кластере становятся $CP$. Для сохранения строгой консистентности кластер обязан отклонять запись, если связь между узлами нарушена.
- **PACELC-теорема:** расширяет CAP, утверждая: если есть разделение сети ($P$), выбираем между $A$ и $C$; **иначе ($E$ - Else)**, когда сеть в порядке, выбираем между **задержкой ($L$ - Latency)** и **согласованностью ($C$ - Consistency)**. Чтобы несколько реплик гарантированно имели абсолютно идентичные данные в один момент времени, запись на Master блокируется до подтверждения от всех реплик. Каждая миллисекунда сетевого $RTT$ между датацентрами напрямую увеличивает задержку любого `INSERT/UPDATE`.

##### 2. Сверхвысокая стоимость распределенного ACID и протокол 2PC (Two-Phase Commit):
- На одном сервере ACID обеспечивается локальным журналом упреждающей записи (WAL), легковесными блокировками строк и защелками (Latches) в RAM за микросекунды ($< 0.5\text{ ms}$).
- При распределении одной транзакции на $N$ шардов требуется двухфазный коммит (**2PC**):
  1. *Фаза 1 (Prepare):* Координатор опрашивает все узлы: «Готовы зафиксировать данные?». Узлы блокируют строки, пишут в локальный лог и отвечают «Да».
  2. *Фаза 2 (Commit):* Координатор получает все ответы и шлет команду «Коммитьте!».
- **Почему это ломает горизонтальное масштабирование:**
  - Время удержания блокировок на строки удлиняется на **несколько сетевых раундов** ($10-100\text{ ms}$).
  - В сотни раз возрастает вероятность взаимоблокировок (**Deadlocks**).
  - Если координатор падает посреди фазы коммита — все шарды остаются заблокированными на неопределенный срок.
  - Пропускная способность (Throughput) при росте числа узлов $N$ не растет, а **катастрофически падает**.

##### 3. Межшардовые операции (Cross-Shard JOINs и Агрегации):
- В рамках одного сервера `JOIN` выполняется эффективно в RAM через Nested Loop, Hash Join или Merge Join с доступом к индексам.
- Если таблицы распределены по разным серверам (например, `users` на Шарде 1, а `orders` на Шарде 2), выполнение `SELECT u.name, o.total FROM users u JOIN orders o ON ...` требует пересылки гигабайтов строк по локальной сети между серверами для слияния. Сеть мгновенно становится узким местом (Network I/O Bottleneck).

##### 4. Глобальные ограничения целостности (Global Constraints & Foreign Keys):
- Проверка `UNIQUE(email)` на одном сервере занимает $O(\log N)$ времени через локальное B-Tree дерево.
- В горизонтально распределенной БД при вставке новой записи сервер вынужден выполнять синхронный опрос всех остальных $N-1$ шардов, чтобы убедиться в уникальности email, что делает запись экстремально медленной.
- Внешние ключи (`FOREIGN KEY`) требуют блокировки родительской строки на удаленном шарде при каждой вставке в дочернюю таблицу.

##### 5. Глобальные автоинкременты и генераторы последовательностей:
- `SERIAL` / `AUTO_INCREMENT` требуют централизованного счетчика. Один сервер генерации последовательностей становится единой точкой отказа (SPOF) и бутылочным горлышком при десятках тысяч вставок в секунду.

---

#### 2. Как эти ограничения решаются на практике (Архитектурные паттерны):

| Проблема | Архитектурное решение | Компромисс / Цена решения |
| :--- | :--- | :--- |
| **Высокая нагрузка на чтение** | **Read-Реплики** (Streaming Replication, CQRS) | **Replication Lag:** возможность прочитать устаревшие данные («чтение собственного изменения»). |
| **Высокая нагрузка на запись** | **Шардирование** (Citus, Vitess, Application-level) | Необходимость выбора идеального Shard Key; отказ от кросс-шардовых JOIN. |
| **Cross-Shard JOINs** | **Co-located Tables & Денормализация** | Дублирование данных; таблицы шардируются по одному ключу (напр. `user_id` и все его заказы на одном узле). |
| **Foreign Keys / Уникальность** | **Co-location по шард-ключу + перенос части проверок на уровень приложения** | Внешние ключи работают только внутри шарда; глобальную уникальность (например, email) обеспечивают отдельной таблицей-справочником `email → user_id`, шардированной по самому email, либо сервисом уникальности. Проверка «через Redis перед записью» ненадёжна без атомарности с записью в БД. |
| **2PC в распределенных транзакциях** | **Eventual Consistency: Saga Pattern & Outbox** | Отказ от строгой мгновенной консистентности в пользу гарантированной доставки в конечном счете. |
| **Глобальные ID** | **UUIDv4 / UUIDv7 / Snowflake ID** | ID занимают 16 байт вместо 4/8 байт; UUIDv7 сохраняет сортируемость по времени. |
| **Полноценный горизонтальный SQL** | **NewSQL СУБД (CockroachDB, YugabyteDB, Spanner)** | Высокие аппаратные требования; задержки записи выше, чем у одиночного PostgreSQL. |

##### Подробный разбор ключевых решений:

1. **Масштабирование чтения: Master-Replica + CQRS:**
   - Сервис разделяет пулы соединений: запись идет строго на Master, тяжелые аналитические и пользовательские выборки — на Read-реплики.
   - Для борьбы с Replication Lag: критические операции (например, показ созданного профиля сразу после регистрации) читаются с Master, либо клиент проверяет LSN (Log Sequence Number).
2. **Шардирование на уровне приложения (Application-Level Sharding):**
   - Простейший способ выбора шарда — хэш по модулю: $\text{ShardID} = \text{CRC32}(\text{user\_id}) \pmod N$. Его недостаток — при изменении $N$ почти все ключи переезжают на другие шарды; поэтому в реальных системах применяют **консистентное хэширование** либо заранее создают много логических шардов (например, 1024) и распределяют их по физическим узлам.
   - **Co-location:** связанные таблицы (`users`, `user_settings`, `orders`) физически хранятся на одном и том же шарде, что позволяет выполнять внутри шардовые `JOIN` с максимальной скоростью.
3. **Паттерн Saga вместо распределенного 2PC:**
   - Бизнес-транзакция разбивается на цепочку локальных транзакций в каждом микросервисе/шарде.
   - Взаимодействие происходит асинхронно через брокеры сообщений (Kafka). При сбое на промежуточном этапе инициируются **компенсирующие транзакции** (откат денег, снятие брони).
4. **NewSQL базы данных нового поколения:**
   - **CockroachDB / YugabyteDB:** автоматический шардинг на диапазоны (Ranges размером порядка сотен мегабайт), репликация консенсусом **Raft** на уровне каждого диапазона, поддержка стандартного протокола PostgreSQL wire protocol.
   - **Google Cloud Spanner:** глобально распределенная реляционная СУБД со строгой сериализуемостью (External Consistency) за счет использования атомных часов и GPS-приемников в датацентрах (**TrueTime API**), исключающих рассинхронизацию времени.

---

## 7. Миграции, Zero-Downtime и Библиотеки в Go

### 7.1. Сравнение инструментов: goose vs golang-migrate

| Критерий | `pressly/goose` | `golang-migrate/migrate` |
| :--- | :--- | :--- |
| **Формат файлов** | **Один файл** с секциями `-- +goose Up` и `-- +goose Down` | **2 отдельных файла**: `.up.sql` и `.down.sql` |
| **Миграции на Go** | ✅ Поддерживает чистый Go-код для сложной трансформации данных | ❌ Только SQL файлы |
| **Популярность** | 🌟 Стандарт современного русскоязычного и мирового Go-сообщества | Исторический стандарт, много звезд |
| **Встраивание (`embed`)** | Отличная поддержка `//go:embed` | Требует отдельного драйвера `iofs` |

---

### 7.2. Zero-Downtime миграции (Safe Schema Changes в Production)

В Highload-сервисах недопустимо вешать блокировку на всю таблицу при накате миграции (`ACCESS EXCLUSIVE LOCK`), так как это остановит весь бизнес.

#### 3 Золотых правила безопасных миграций:

1. **Создание индексов — ТОЛЬКО `CONCURRENTLY`:**
   ```sql
   -- ❌ ОПАСНО: Заблокирует всю таблицу на запись на несколько минут/часов!
   CREATE INDEX idx_users_email ON users(email);

   -- ✅ БЕЗОПАСНО: Строит индекс в фоновом режиме без блокировки входящих записей
   CREATE INDEX CONCURRENTLY idx_users_email ON users(email);
   ```
   ⚠️ `CREATE INDEX CONCURRENTLY` **нельзя выполнять внутри транзакции**, а инструменты миграций по умолчанию оборачивают каждую миграцию в транзакцию. Для `goose` добавьте в файл `-- +goose NO TRANSACTION`, для `golang-migrate` — размещайте такую команду в отдельном файле миграции без явных `BEGIN`/`COMMIT` (в зависимости от драйвера).
2. **Добавление столбцов с дефолтным значением:**
   - Начиная с **PostgreSQL 11**, `ALTER TABLE ADD COLUMN col INT DEFAULT 0;` для **non-volatile** default выполняется почти мгновенно (значение в каталоге, без rewrite строк). Volatile default вроде `DEFAULT random()` или `DEFAULT clock_timestamp()` может вызвать полный rewrite. У `now()`/`CURRENT_TIMESTAMP` volatility **STABLE** — для иллюстрации rewrite лучше приводить `random()` / `clock_timestamp()`, а не `now()`.
   - В старых версиях PostgreSQL это приводило к полной перезаписи таблицы.
3. **Удаление столбцов в 3 этапа (Expand and Contract):**
   - *Этап 1:* Выкатываем Go-код, который больше не читает и не пишет в старую колонку.
   - *Этап 2:* Убеждаемся по мониторингу и логам, что никакой сервис (включая старые версии, отчёты и фоновые задачи) больше не обращается к колонке.
   - *Этап 3:* Удаляем колонку через `DROP COLUMN`.

---

### 7.3. ORM в Go: что это, что используют и когда писать чистый SQL

> ❓ **Типичный вопрос вакансии / собеса:**  
> *«Знаете SQL? Когда пишете чистый SQL, а когда ORM? Какой ORM в Go стандартный?»*

#### Что такое ORM (коротко)
**ORM (Object-Relational Mapping)** — слой, который отображает таблицы/строки БД на объекты языка (структуры Go) и позволяет читать/писать данные через API вроде `Create`/`Find`/`Save`, а не через ручной SQL. Под капотом ORM всё равно генерирует SQL; вопрос — **видите ли вы этот SQL**, можете ли предсказать план и стоимость.

Смежные, но **не** полные ORM:
- **`database/sql` / `pgx`** — драйвер и пул, SQL пишете вы.
- **`sqlx`** — тонкая надстройка: `StructScan`, named params; SQL всё ещё ваш.
- **Query Builder (`squirrel`, `go-jet`, …)** — собираете SQL в коде типобезопасно; это не ActiveRecord.
- **`sqlc`** — вы пишете SQL в `.sql`, генератор делает Go-методы; это **type-safe SQL**, не классический ORM.

#### Есть ли «стандарт» ORM в Go?
**Нет.** В экосистеме Go нет аналога Hibernate / Eloquent / Django ORM как де-факто стандарта. Идиоматика ближе к **явному SQL** + тонким обёрткам. На собеседовании сильный ответ: *«ORM в Go не стандарт; в продакшене чаще `pgx` + чистый SQL или `sqlc`; GORM/Ent — осознанный выбор под CRUD/админки, не дефолт для highload»*.

| Подход | Примеры | Роль |
| :--- | :--- | :--- |
| Драйвер + raw SQL | `pgx`, `database/sql` | Максимальный контроль, `EXPLAIN`, high RPS |
| Type-safe SQL | **`sqlc`** | Чистый SQL + сгенерированный типобезопасный Go |
| Query builder | `squirrel`, `go-jet` | Динамические `WHERE`/фильтры без склейки строк |
| Thin mapping | `sqlx` | Сканирование в структуры без полного ORM |
| Full ORM | **GORM**, **Ent**, реже bun | CRUD через API объектов; SQL скрыт или генерится |

#### GORM vs Ent (что реально используют)
| | **GORM** | **Ent** (Facebook/Meta) |
| :--- | :--- | :--- |
| Стиль | Ближе к ActiveRecord: теги на структурах, `db.Find`, `Preload` | Schema-as-code → кодоген клиента; граф рёбер (`edges`) |
| Плюсы | Быстрый старт, много плагинов, знакомый CRUD | Строгая типизация сгенерированного API, удобные связи |
| Минусы | Рефлексия/магия, скрытый SQL, риск N+1 при **поштучной** загрузке связей (не путать с batched `Preload`) | Кривая обучения, генерация в CI/репо, менее «привычный» CRUD |
| Когда уместен | Админки, внутренние CRUD, прототипы, простые домены | Сервисы, где схема и связи стабильны и важна типобезопасность API к БД |

#### Когда чистый SQL / `sqlc`, когда ORM
**Чистый SQL (или `sqlc` + `pgx`) лучше, когда:**
- нужны предсказуемые планы (`EXPLAIN ANALYZE`), индексы, джойны, окна, CTE;
- highload / финансовый домен / сложные отчёты;
- важны транзакции, блокировки (`FOR UPDATE`, `SKIP LOCKED`), батчи;
- репозиторий в Clean Architecture не должен тащить «магию» ORM в домен.

**Query builder уместен, когда:**
- в API 10+ опциональных фильтров и сортировок — собирать SQL руками больно и опасно.

**ORM уместен, когда:**
- много однотипного CRUD, прототип/админка, команда быстрее двигается с GORM/Ent;
- сложность запросов низкая (PK lookup, простые `WHERE`), N+1 под контролем (`Preload` осознанно / dataloader).

**Плохой ответ на собесе:** «всегда ORM» или «ORM никогда». Хороший: критерии выше + готовность читать SQL, который реально уходит в БД.

#### Чеклист ответа на вакансию
1. SQL знаю: джойны, индексы, транзакции, `EXPLAIN` (см. разделы 2–4 этого гайда и [sql-livecoding-guide](sql-livecoding-guide.md)).
2. В Go «стандарт» — не ORM, а **явный SQL**; де-факто сильный стек: **`pgx` + `sqlc`** (см. [§7.4](#74-выбор-драйвера-и-абстракций-pgx-vs-sqlc-vs-squirrel-vs-gorm)).
3. ORM (GORM/Ent) — инструмент для CRUD, не замена пониманию БД.
4. Умею объяснить N+1, разницу `Preload` vs руками `JOIN`, и когда ORM станет узким местом.
5. В этом репозитории практика ближе к raw/`pgx`: [wallet](../wallet), [lessons/16-db-apps](../lessons/16-db-apps), краткий обзор в [томе 4](04-go-core-backend-web.md#135-миграции-баз-данных-golang-migrate-vs-goose-и-генераторы-кода).

---

### 7.4. Выбор драйвера и абстракций: pgx vs sqlc vs squirrel vs GORM

```mermaid
graph LR
    subgraph LowLevel ["Низкий уровень (Высокий контроль и RPS)"]
        PGX["jackc/pgx (Native Pool и Raw SQL)"]
        SQLC["sqlc (Компилятор: SQL -> строго типизированный Go)"]
    end
    subgraph MiddleLevel ["Средний уровень"]
        SQ["Masterminds/squirrel (Query Builder)"]
    end
    subgraph HighLevel ["ORM (Высокая абстракция)"]
        GORM["GORM / Ent"]
    end
```

> Развёрнутый intro «что такое ORM / GORM vs Ent / когда SQL» — в [§7.3](#73-orm-в-go-что-это-что-используют-и-когда-писать-чистый-sql).

#### Рекомендация для собеседования:
* **`sqlc` + `pgx`:** **Выбор №1 в современной Enterprise-разработке на Go.** Вы пишете чистый SQL в `.sql` файлах, компилятор `sqlc` проверяет синтаксис против схемы БД и генерирует типобезопасные структуры без опечаток и без тяжелой рефлексии.
* **`squirrel`:** Незаменим, когда в API есть сложные динамические фильтры с 15 опциональными полями.
* **Почему осторожны с `GORM` в Highload:** скрытый SQL, аллокации, сложнее `EXPLAIN`. **N+1** — когда связь грузят **отдельным запросом на каждую строку**; штатный `Preload` обычно делает batched `WHERE fk IN (...)` (это не классический N+1). У GORM есть и generics API — «только `interface{}`» устарело.

---

### 7.5. Безопасный датафикс в Highload: Обновление 10 млн строк в таблице на 1 млрд записей

> ❓ **Классический кейс собеседования (Ozon / Avito Highload):**  
> *«В продакшене есть таблица на 1 миллиард записей, которая непрерывно обслуживает тысячи RPS пользователей. Обнаружен баг в данных, из-за которого нужно обновить 10 миллионов строк. Как вы спроектируете и проведете такой датафикс?»*

#### Почему наивный `UPDATE ... WHERE condition;` гарантированно уронит продакшен:
1. **Катастрофические блокировки строк:** один запрос попытается заблокировать 10 000 000 строк. Любые пользовательские транзакции, пытающиеся обновить или прочитать (`FOR UPDATE`) эти же строки, зависнут в ожидании, забьют пул соединений и уронят API.
2. **Взрывной рост WAL и лаг репликации (Replication Lag):** модификация 10 млн строк сгенерирует десятки гигабайт журнала предзаписи (**WAL**). Основной мастер мгновенно перегрузит дисковую подсистему, а реплики отстанут на часы, отдавая пользователям протухшие данные или отваливаясь по таймаутам.
3. **Раздувание таблицы (Table Bloat):** в PostgreSQL из-за MVCC `UPDATE` не перезаписывает данные на месте, а создает 10 млн новых версий строк и помечает старые мертвыми. Таблица мгновенно распухает на десятки гигабайт, автовакуум не успевает зачищать мусор.

```mermaid
flowchart TD
    subgraph BadApproach ["Наивный путь: авария"]
        BadScript["Скрипт"] -->|"UPDATE 10M строк в одной транзакции"| DBMaster["PostgreSQL Master"]
        DBMaster -->|"Гигантский WAL"| Lag["Реплика отстает на 3 часа<br/>Пул соединений исчерпан<br/>Deadlocks"]
    end

    subgraph SafeApproach ["Production-паттерн: батчинг и реплика"]
        Replica["Read Replica (Слейв)"] -->|"Выборка ID без нагрузки на мастер"| Script["Go-скрипт датафикса"]
        Script -->|"Сохранение ID в файл/буфер"| File["IDs File (chunks of 5000)"]
        File -->|"UPDATE пачками по 5000 по PK"| Master["PostgreSQL Master"]
        Master -.->|"Проверка replay_lag"| Script
    end
```

#### Пошаговый production-алгоритм безопасного датафикса:

1. **Анализ временного среза (быстрый путь):**  
   Чаще всего баг затронул строки только за последние часы или дни (например, после утреннего релиза). Если есть индекс по дате (`created_at`), мы локализуем срез до нескольких сотен тысяч строк, не сканируя всю таблицу.
2. **Сбор ID со слейва (Read Replica):**  
   Если индекс по условию бага отсутствует, нельзя делать полный скан (`Seq Scan`) на мастере под нагрузкой.  
   Go-скрипт подключается к **Read-реплике**, небольшими порциями (через курсор или пагинацию по ID) находит все целевые `id` и сохраняет их во временный файл на диске.
3. **Накат пачками на мастер (Batching by Primary Key):**  
   Скрипт читает файл с ID порциями по **1 000 – 5 000 идентификаторов** и выполняет точечный `UPDATE` на мастере по первичному ключу:
   ```sql
   UPDATE orders 
   SET status = 'PROCESSED', fixed_at = NOW() 
   WHERE id IN (1001, 1002, 1003, ...); -- строго пачка из 2000 ID
   ```
4. **Троттлинг (Throttling) и контроль лага репликации:**  
   Между каждым батчем скрипт делает паузу (`time.Sleep(50 * time.Millisecond)`). Перед отправкой следующего батча скрипт опрашивает представление системной статистики:
   ```sql
   SELECT COALESCE(EXTRACT(EPOCH FROM (NOW() - pg_last_xact_replay_timestamp())), 0) AS lag_seconds;
   ```
   Если лаг репликации превышает безопасный порог (например, **5 секунд**), скрипт автоматически приостанавливает накат до тех пор, пока реплики не догонят мастер.
5. **Идемпотентность и возобновляемость:**  
   Скрипт должен сохранять прогресс (последний обработанный ID) в файл состояния. Если сетевое соединение оборвется на 4-м миллионе строк, скрипт должен мгновенно продолжить работу с места остановки без повторных апдейтов.

---

## 8. Колоночные СУБД: ClickHouse в экосистеме Go и Highload-батчинг

### 8.1. Зачем Go-разработчику ClickHouse: OLTP vs OLAP

Реляционные СУБД (PostgreSQL, MySQL) спроектированы для **OLTP (Online Transaction Processing)**:
- Данные хранятся построчно (Row-oriented).
- Быстрые точечные вставки, обновления и выборки отдельных записей по индексу (`WHERE id = 42`).
- При попытке выполнить аналитический запрос по 100 миллионам строк (`SELECT AVG(duration), count() WHERE event_date = ...`) сервер вынужден вычитывать с диска все поля каждой строки в память, упираясь в I/O диска.

**ClickHouse — это колоночная СУБД для OLAP (Online Analytical Processing):**
- Значения каждой колонки хранятся в отдельных сжатых файлах на диске (`LZ4`, `ZSTD`).
- Если запрос читает только 2 колонки из 50, ClickHouse физически считывает с диска **только эти 2 файла**.
- Векторизованный движок вычислений обрабатывает данные блоками с использованием инструкций процессора SIMD (SSE, AVX). Скорость агрегации достигает сотен миллионов строк в секунду на ядро.

```mermaid
flowchart LR
    subgraph RowOriented ["PostgreSQL: строковое хранилище"]
        R1["Строка 1: ID, User, Amount, Date"]
        R2["Строка 2: ID, User, Amount, Date"]
    end
    subgraph Columnar ["ClickHouse: колоночное хранилище"]
        C1["Файл ID: 1, 2, ..."]
        C2["Файл User: alice, bob, ..."]
        C3["Файл Amount: 100, 250, ... (сжатие LZ4)"]
        C4["Файл Date: 2026-09-01, ... (сжатие DoubleDelta)"]
    end
```

---

### 8.2. Главная ошибка новичков: Почему одиночные `INSERT` убивают ClickHouse

> [!CAUTION]
> **ClickHouse не предназначен для частых одиночных вставок (Single-row INSERTs)!**  
> Каждый `INSERT` создает на диске новую физическую директорию с партом данных (_Part_). Фоновый процесс _MergeTree_ фоново объединяет мелкие парты в крупные. Если ваше Go-приложение отправляет по 1000 одиночных INSERT в секунду, база мгновенно падает с ошибкой:  
> `Code: 252. DB::Exception: Too many parts in all data parts in table (300). Merges are processing significantly slower than inserts.`

#### Золотое правило работы с ClickHouse:
> **Вставлять данные строго пакетами (Batches) размером от 10 000 до 100 000 строк либо не чаще 1 раза в 1–2 секунды.**

---

### 8.3. Паттерн Production Batcher в Go (`clickhouse-go/v2`)

Для сбора аналитики, логов и метрик в памяти сервиса на Go организуют накопительный буфер с таймером сброса:

```go
package main

import (
    "context"
    "log/slog"
    "time"

    "github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type AnalyticsEvent struct {
    EventID   string
    UserID    uint64
    EventType string
    Duration  float64
    CreatedAt time.Time
}

type ClickHouseBatcher struct {
    conn      driver.Conn
    buffer    []AnalyticsEvent
    eventChan chan AnalyticsEvent
    batchSize int
    flushTick time.Duration
}

func NewBatcher(conn driver.Conn, batchSize int, flushTick time.Duration) *ClickHouseBatcher {
    return &ClickHouseBatcher{
        conn:      conn,
        buffer:    make([]AnalyticsEvent, 0, batchSize),
        eventChan: make(chan AnalyticsEvent, batchSize*2),
        batchSize: batchSize,
        flushTick: flushTick,
    }
}

// Push добавляет событие в очередь. Канал буферизован (2×batchSize), поэтому обычно вызов не блокируется,
// но при переполнении (ClickHouse не успевает) Push будет ждать — в проде здесь выбирают политику: блокировать, отбрасывать или считать метрику потерь.
func (b *ClickHouseBatcher) Push(event AnalyticsEvent) {
    b.eventChan <- event
}

// Start запускает фоновый воркер накопления и сброса пачки
func (b *ClickHouseBatcher) Start(ctx context.Context) {
    ticker := time.NewTicker(b.flushTick)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            // Сброс остатка при Graceful Shutdown (упрощённо: события, оставшиеся в eventChan,
            // в этом примере не вычитываются — в реальном коде их нужно вычитать перед выходом)
            b.flush()
            return

        case event := <-b.eventChan:
            b.buffer = append(b.buffer, event)
            if len(b.buffer) >= b.batchSize {
                b.flush()
                ticker.Reset(b.flushTick)
            }

        case <-ticker.C:
            if len(b.buffer) > 0 {
                b.flush()
            }
        }
    }
}

func (b *ClickHouseBatcher) flush() {
    if len(b.buffer) == 0 {
        return
    }

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    batch, err := b.conn.PrepareBatch(ctx, "INSERT INTO events (event_id, user_id, event_type, duration, created_at)")
    if err != nil {
        slog.Error("failed to prepare batch", "err", err)
        return
    }

    for _, e := range b.buffer {
        if err := batch.Append(e.EventID, e.UserID, e.EventType, e.Duration, e.CreatedAt); err != nil {
            slog.Error("failed to append to batch", "err", err)
        }
    }

    if err := batch.Send(); err != nil {
        slog.Error("failed to send batch to ClickHouse", "err", err)
        return
    }

    // Очищаем буфер, сохраняя выделенную емкость (Capacity) для предотвращения аллокаций:
    b.buffer = b.buffer[:0]
}
```

---

## 9. Топ-30 вопросов с собеседований по Базам Данных (Junior, Middle, Senior)

### 9.1. Вопросы уровня Junior

#### 1. В чем разница между `db.Query()` и `db.Exec()`?
> **Ответ:** `Query()` используется для запросов, возвращающих строки (`SELECT`), и возвращает объект `Rows`, который необходимо закрыть через `rows.Close()`. `Exec()` используется для команд, не возвращающих выборку данных (`INSERT`, `UPDATE`, `DELETE`), и возвращает `Result` со счетчиком затронутых строк (`RowsAffected`).

#### 2. Зачем нужен пул соединений? Почему нельзя открывать коннект на каждый запрос?
> **Ответ:** Установка TCP-соединения, SSL-рукопожатие и авторизация в БД занимают десятки миллисекунд и тратят процессорное время. Пул держит готовые соединения открытыми и переиспользует их между горутинами, обеспечивая минимальную задержку (Latency).

#### 3. Что произойдет, если забыть закрыть `rows.Close()`?
> **Ответ:** Соединение не вернется обратно в пул и останется заблокированным. При высоком трафике пул очень быстро исчерпает свободные соединения (`MaxConns`), и все последующие запросы приложения зависнут в ожидании таймаута.

#### 4. Что такое первичный ключ (Primary Key)?
> **Ответ:** Ограничение таблицы, уникально идентифицирующее каждую строку. Сочетает в себе `UNIQUE` и `NOT NULL`. По первичному ключу автоматически строится B-Tree индекс.

#### 5. Что такое внешний ключ (Foreign Key) и ON DELETE CASCADE?
> **Ответ:** Поле, ссылающееся на первичный ключ другой таблицы для поддержания ссылочной целостности. `ON DELETE CASCADE` означает, что при удалении родительской записи СУБД автоматически удалит все связанные дочерние записи.

#### 6. Как защититься от SQL-инъекций в Go?
> **Ответ:** Никогда не конкатенировать строки через `fmt.Sprintf("SELECT ... " + id)`. Всегда использовать параметризованные плейсхолдеры (`$1`, `$2` в PostgreSQL или `?` в MySQL): `pool.Query(ctx, "SELECT ... WHERE id = $1", id)`.

#### 7. Что такое транзакция простыми словами?
> **Ответ:** Группа SQL-команд, выполняющихся как единое неделимое целое. Если хотя бы одна команда падает, все изменения отменяются (`ROLLBACK`), гарантируя сохранность данных.

#### 8. В чем разница между `WHERE` и `HAVING`?
> **Ответ:** `WHERE` фильтрует строки **до** их группировки (`GROUP BY`). `HAVING` фильтрует результаты агрегации **после** группировки (например, `HAVING COUNT(*) > 5`).

#### 9. Что делает команда `COUNT(*)` vs `COUNT(column)`?
> **Ответ:** `COUNT(*)` считает общее количество строк в выборке (включая NULL). `COUNT(column)` считает количество строк, где значение указанной колонки **не равно NULL**.

#### 10. Зачем нужен `context.Context` в методах `pool.Query(ctx, ...)`?
> **Ответ:** Позволяет прервать выполнение тяжелого запроса на сервере БД, если клиент разорвал HTTP-соединение или истек таймаут (`context.WithTimeout`), предотвращая бессмысленную нагрузку на СУБД.

---

### 9.2. Вопросы уровня Middle

#### 11. Как устроен B-Tree индекс? Почему сложность поиска $O(\log N)$?
> **Ответ:** Это сбалансированное многолучевое дерево поиска с высоким коэффициентом ветвления. Каждая страница отсортирована. Переход от корня к листу отсекает подавляющее большинство вариантов на каждом шаге. Глубина дерева редко превышает 3–4 уровня даже на сотнях миллионов строк.

#### 12. Что такое правило левого префикса в составных индексах?
> **Ответ:** Данные в составном индексе `(A, B)` отсортированы по `A`, а внутри одинаковых `A` — по `B`. Поиск по `WHERE A = 1` или `WHERE A = 1 AND B = 2` использует индекс. Поиск только по `WHERE B = 2` индекс, как правило, эффективно использовать не может, так как без `A` порядок нарушен.

#### 13. Чем `Index Scan` отличается от `Index Only Scan`?
> **Ответ:** При `Index Scan` база находит адрес строки в индексе, а затем идет на страницу таблицы в памяти/диске (Heap), чтобы прочитать остальные поля. При `Index Only Scan` все запрашиваемые столбцы уже присутствуют в самом индексе, и обращение к Heap не требуется (самый быстрый сценарий).

#### 14. Как работает MVCC в PostgreSQL? Зачем нужен `VACUUM`?
> **Ответ:** При `UPDATE` старая версия строки помечается мертвой (`xmax = tx_id`), а новая записывается рядом (`xmin = tx_id`). Читатели видят снимок данных на момент старта транзакции. `VACUUM` очищает страницы от мертвых строк, освобождая место для новых записей, чтобы таблица не раздувалась (Bloat).

#### 15. Чем пессимистическая блокировка отличается от оптимистической?
> **Ответ:** Пессимистическая (`SELECT ... FOR UPDATE`) физически блокирует строки в БД, заставляя параллельные транзакции ждать. Оптимистическая не блокирует строки, а при обновлении проверяет инкремент поля `version` (`WHERE version = 3`). Если версия изменилась — транзакция откатывается и повторяется в приложении.

#### 16. Что такое аномалия фантомного чтения (Phantom Read)?
> **Ответ:** Ситуация, когда транзакция дважды выполняет запрос с фильтром по диапазону (`WHERE age > 18`), и во второй выборке появляются новые строки, которые только что вставила и закоммитила параллельная транзакция.

#### 17. Что такое `EXPLAIN (ANALYZE, BUFFERS)`? На что обращать внимание в плане?
> **Ответ:** Команда реального выполнения запроса с замером времени и страниц. Обращают внимание на: 1. Наличие `Seq Scan` на больших таблицах. 2. `Buffers read` (чтение с диска вместо кэша `hit`). 3. Сильное расхождение между расчетными (`rows=10`) и фактическими строками (`actual rows=100000`) — признак устаревшей статистики.

#### 18. Как устроен паттерн Singleflight и какую проблему кэша он решает?
> **Ответ:** Он решает проблему Cache Stampede (Thundering Herd). Когда ключ кэша истекает, тысячи одновременных запросов блокируются структурой `singleflight.Group`. Ровно одна горутина идет в БД, а остальные ждут ее завершения и получают копию ответа, защищая БД от падения.

#### 19. Как устроен Redis под капотом? Почему он однопоточный, но быстрый?
> **Ответ:** Исполнение команд выполняется в одном потоке (сетевой ввод-вывод в новых версиях Redis может обслуживаться дополнительными потоками) поверх неблокирующего мультиплексирования ввода-вывода (`epoll`/`kqueue`). Быстрота достигается за счет: 1. Все данные лежат в RAM. 2. Нет накладных расходов на переключение контекста потоков и захват мьютексов. 3. Оптимизированные структуры данных (SkipList, SDS, ListPack).

#### 20. Как безопасно реализовать распределенный лок в Redis?
> **Ответ:** Командой `SET resource_key token NX EX 10`. Снятие лока выполняется строго через Lua-скрипт, который атомарно проверяет `GET resource_key == token`, чтобы не снять блокировку, перехваченную другим сервисом после истечения TTL.

---

### 9.3. Вопросы уровня Senior и TechLead

#### 21. Как работает паттерн Transactional Outbox? Какую фундаментальную проблему он решает?
> **Ответ:** Решает проблему "Dual Write" (невозможность атомарно записать данные в PostgreSQL и опубликовать событие в Kafka без распределенных транзакций). Сервис в одной локальной транзакции сохраняет бизнес-сущность и событие в таблицу `outbox`. Отдельный процесс (Relay / Debezium CDC) вычитывает `outbox` и гарантированно отправляет события в брокер с семантикой At-Least-Once.

#### 22. Как выполнить Zero-Downtime миграцию по переименованию или удалению колонки?
> **Ответ:** Паттерном Expand-Contract (Параллельное сосуществование). 1. Добавить новую колонку. 2. Обновить приложение так, чтобы оно писало в обе колонки, но читало из старой. 3. Скриптом перелить исторические данные. 4. Переключить чтение на новую колонку. 5. Отключить запись в старую. 6. Удалить старую колонку.

#### 23. Почему `COUNT(*)` в PostgreSQL работает медленно на больших таблицах?
> **Ответ:** Из-за MVCC. PostgreSQL не хранит счетчик строк в заголовке таблицы, потому что в каждый момент времени разным транзакциям видно разное количество строк (часть удалена, часть еще не закоммичена). База вынуждена сканировать всю таблицу или индекс для проверки видимости каждой строки. Решение: триггерные счетчики, приблизительный подсчет через `reltuples` в `pg_class` или Redis.

#### 24. Что такое Write Skew в уровне изоляции Repeatable Read?
> **Ответ:** Аномалия конкурентности, при которой две транзакции одновременно читают пересекающиеся данные, но обновляют разные строки, нарушая общее бизнес-ограничение (например, дежурство врачей: хотя бы один врач должен оставаться на смене; оба одновременно смотрят, что на смене 2 врача, и оба уходят). Защищает уровень `Serializable` или явная блокировка через `FOR UPDATE`.

#### 25. Что такое SSI (Serializable Snapshot Isolation)?
> **Ответ:** Алгоритм реализации уровня `Serializable` в PostgreSQL без полной блокировки таблиц. База отслеживает зависимости чтения и записи (*rw-antidependencies*) между транзакциями (SIREAD locks). При обнаружении опасного цикла зависимостей транзакция-нарушитель принудительно прерывается с ошибкой `40001 (serialization_failure)`.

#### 26. Чем GIN отличается от GiST? Что использовать для JSONB и полнотекстового поиска?
> **Ответ:** GIN — это инвертированный индекс: он разбивает значение на элементы (ключи и значения JSONB, элементы массива, лексемы `tsvector`) и хранит для каждого список строк; идеален для поиска включений (`@>`), тегов и полнотекстового поиска, быстро читает, но медленнее обновляется. Для **JSONB** в ядре PostgreSQL штатно используется именно GIN (`jsonb_ops` или компактный `jsonb_path_ops`) — GiST-класса операторов для `jsonb` в ядре нет. GiST — это сбалансированное дерево для «пространственных» и «диапазонных» данных (геометрия PostGIS, `daterange`, поиск ближайших соседей); для `tsvector` он тоже возможен: обновляется быстрее GIN и занимает меньше места, но поиск медленнее и даёт ложноположительные срабатывания, требующие перепроверки строк в таблице.

#### 27. Что такое TOAST в PostgreSQL?
> **Ответ:** Механизм *The Oversized-Attribute Storage Technique*. Размер страницы в PostgreSQL фиксирован (8 КБ), и строка не может пересекать границы страницы. Если размер поля (например, длинный текст или `JSONB`) превышает ~2 КБ, PostgreSQL автоматически сжимает его и выносит в специальную скрытую таблицу TOAST, оставляя в основной строке лишь 18-байтный указатель.

#### 28. В каких случаях `CREATE INDEX CONCURRENTLY` может завершиться статусом `INVALID`? Что делать?
> **Ответ:** Если во время второй фазы построения индекса произошел сбой (дедлок, нарушение уникальности `UNIQUE`, отмена транзакции по таймауту). Индекс помечается как `INVALID` — он занимает место на диске и обновляется при вставках, но не используется планировщиком. Решение: удалить невалидный индекс `DROP INDEX CONCURRENTLY` и запустить команду заново.

#### 29. Как архитектурно организовать масштабирование базы данных на чтение и запись?
> **Ответ:**
> 1. **Чтение:** Настройка Read-реплик через асинхронную/полусинхронную потоковую репликацию (Streaming Replication). В коде на Go инициализируют 2 пула: `masterPool` для записи и `replicaPool` для чтения.
> 2. **Запись:** Вертикальное масштабирование (RAM/NVMe), шардирование данных (Application-level Sharding или Citus) по ключу шардирования (`tenant_id`, `user_id`), вынос тяжелых аналитических задач в колоночные СУБД (ClickHouse).

#### 30. Каковы компромиссы между согласованностью и задержкой при репликации в PostgreSQL?
> **Ответ:**
> - **Асинхронная репликация (`synchronous_commit = off/local`):** Максимальный RPS и минимальный Latency записи. Компромисс: риск потери последних транзакций (RPO > 0) при физической аварии мастера (Failover).
> - **Синхронная репликация (`synchronous_commit = on/remote_apply`):** Гарантия нулевой потери данных (RPO = 0). Компромисс: задержка каждого коммита увеличивается на время сетевого RTT до реплики, а при недоступности реплики мастер полностью останавливает прием любых записей.

---

## 10. Внешний Connection Pooling (PgBouncer) и Полнотекстовый поиск (Elasticsearch / OpenSearch)

### 10.1. PgBouncer: режимы пулинга и ловушка prepared statements в `pgx`

В PostgreSQL каждое клиентское соединение — это отдельный OS-процесс (`backend`), потребляющий ~5–10 МБ RAM и создающий нагрузку на планировщик ОС и таблицу `PGPROC`. При 50 подах Go-сервиса с `MaxConns = 30` в `pgxpool` база получит 1 500 соединений и начнёт деградировать. Решение в продакшене — легковесный прокси-пулер **PgBouncer** (или Odyssey) перед PostgreSQL.

| Режим PgBouncer | Когда серверное соединение возвращается в пул | Плюсы / Ограничения |
| :--- | :--- | :--- |
| **`session`** | Только после закрытия клиентского соединения | Работают все фичи Postgres (prepared statements, `SET`, temp tables, `LISTEN/NOTIFY`), но почти не экономит число соединений при живых пулах Go. |
| **`transaction`** *(стандарт в highload)* | Сразу после `COMMIT` / `ROLLBACK` | Тысячи клиентских коннектов мультиплексируются в 50–100 серверных. **Ограничения:** нельзя полагаться на состояние сессии (`SET`, временные таблицы, `LISTEN/NOTIFY`, session advisory locks, обычные prepared statements). |
| **`statement`** | После каждого отдельного SQL-запроса | Мультитранзакционные блоки (`BEGIN ... COMMIT`) запрещены. Используется крайне редко. |

**Главная ловушка Go + PgBouncer (`transaction` pooling):**
По умолчанию `pgx/v5` кэширует prepared statements (`QueryExecModeCacheStatement`) на уровне клиентского соединения. В режиме `transaction pooling` следующий запрос клиента может попасть на *другой* серверный бэкенд Postgres, где этого statement нет → ошибка **`ERROR: prepared statement "stmtcache_..." does not exist (SQLSTATE 26000)`** или **`already exists`**.

**Решение в `pgx/v5`:**
```go
cfg, err := pgxpool.ParseConfig(dsn)
if err != nil {
    return err
}
// Вариант 1 (рекомендуемый для PgBouncer < 1.21): кэширует только метаданные типов (Describe),
// не создавая именованные prepared statements на сервере; сохраняет бинарный протокол.
cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheDescribe

// Вариант 2: простой текстовый протокол (меньше совместимости с бинарными типами, но работает везде):
// cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
```
*(Примечание: начиная с PgBouncer 1.21+ появилась экспериментальная/базовая поддержка `max_prepared_statements` в `transaction` mode, но на собеседованиях важно знать саму механику проблемы и настройку `DefaultQueryExecMode` в `pgx`.)*

### 10.2. Полнотекстовый поиск: PostgreSQL FTS vs Elasticsearch / OpenSearch

На собеседованиях часто спрашивают: «Нужен поиск по каталогу товаров/документов с опечатками и фасетами — PostgreSQL или Elasticsearch?»

- **Когда хватает PostgreSQL (`tsvector` + `GIN` индекс + `pg_trgm`):**
  - Объём данных до миллионов строк, поиск по 1–2 таблицам, нет сложных фасетных агрегаций, синонимов, кастомного скоринга (BM25) и нечёткого поиска по десяткам полей.
  - Главный плюс: **сильная консистентность** (данные и индекс обновляются в одной ACID-транзакции, нет дублирования инфраструктуры).
- **Когда нужен Elasticsearch / OpenSearch:**
  - Десятки миллионов+ документов, сложная релевантность (**BM25**), морфология, опечатки (fuzzy / **расстояние Левенштейна** — edit distance), автодополнение (edge n-gram), быстрые фасетные агрегации (фильтры «цена/бренд/рейтинг» с подсчётом количества).
- **Архитектура под капотом (что спрашивают):**
  - Данные разбиты на **Primary Shards** (горизонтальное масштабирование записи/хранения) и **Replica Shards** (отказоустойчивость и масштабирование чтения).
  - Каждый шард — это экземпляр **Apache Lucene**, состоящий из неизменяемых **сегментов** (инвертированный индекс + doc values). Запись попадает в in-memory buffer + translog, а становится доступной для поиска после `refresh` (по умолчанию раз в 1 с → **Near Real-Time, NRT**).
  - **Синхронизация с PostgreSQL:** Elasticsearch не является первичным хранилищем (source of truth). Изменения из Postgres доставляют асинхронно через **Transactional Outbox** или **CDC (Debezium → Kafka → Go-индексатор)** с идемпотентным `bulk`-обновлением по `doc_id` и версионированием (`external_gte`), чтобы старое событие не перезаписало новое.
