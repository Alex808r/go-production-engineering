// Package sync provides striped per-key mutual exclusion for high-concurrency wallet operations.
package sync

import (
	"sync"

	"github.com/google/uuid"
)

const (
	// FNV-1a 32-bit constants (RFC / Fowler-Noll-Vo) для вычисления хеша без аллокаций.
	fnvOffset32 uint32 = 2166136261
	fnvPrime32  uint32 = 16777619
)

// defaultStripeCount определяет число независимых полос (мьютексов) по умолчанию.
// 4096 шардов обеспечивают вероятность коллизии для разных кошельков всего ~0.024%.
const defaultStripeCount = 4096

// KeyLocker реализует паттерн Striped Locking (шардированная блокировка по ключу).
// -----------------------------------------------------------------------------
// Зачем это нужно для решения проблемы 1000 RPS по одному кошельку:
//  1. Если 1000 запросов одновременно пойдут в базу данных, они займут все соединения
//     пула pgxpool и создадут критическую очередь блокировок строк (tuple lock) в ядре Postgres.
//     Это приведет к таймаутам и каскадным ошибкам 500.
//  2. KeyLocker сериализует запросы к ОДНОМУ кошельку в оперативной памяти рантайма Go.
//     Ожидающие горутины паркуются планировщиком Go в userspace (не тратя системных потоков ОС
//     и не занимая соединений с БД).
//  3. Запросы к РАЗНЫМ кошелькам попадают на разные шарды и выполняются абсолютно параллельно.
//  4. Доступ к мьютексу работает за O(1) с нулевыми аллокациями памяти (Zero Allocations).
//
// -----------------------------------------------------------------------------
type KeyLocker struct {
	stripes []sync.Mutex // Массив независимых мьютексов
	mask    uint32       // Битовая маска для быстрой замены дорогого деления с остатком (%) на побитовое И (&)
}

// NewKeyLocker инициализирует локер с количеством полос, округленным до степени двойки.
func NewKeyLocker(stripes ...int) *KeyLocker {
	count := defaultStripeCount
	if len(stripes) > 0 && stripes[0] > 0 {
		count = stripes[0]
	}

	// Округляем до ближайшей степени двойки (например, 4096)
	// Это необходимо, чтобы применять операцию битового маскирования: (hash & (power - 1))
	power := 1
	for power < count {
		power <<= 1
	}

	return &KeyLocker{
		stripes: make([]sync.Mutex, power),
		mask:    uint32(power - 1),
	}
}

// Lock захватывает мьютекс, соответствующий конкретному UUID кошелька.
func (kl *KeyLocker) Lock(id uuid.UUID) {
	idx := kl.hash(id) & kl.mask
	kl.stripes[idx].Lock()
}

// Unlock освобождает мьютекс, соответствующий конкретному UUID кошелька.
func (kl *KeyLocker) Unlock(id uuid.UUID) {
	idx := kl.hash(id) & kl.mask
	kl.stripes[idx].Unlock()
}

// hash вычисляет 32-битный хеш FNV-1a от 16 байт UUID без аллокаций памяти (0 allocs/op).
func (kl *KeyLocker) hash(id uuid.UUID) uint32 {
	h := fnvOffset32
	for _, b := range id {
		h ^= uint32(b)
		h *= fnvPrime32
	}
	return h
}
