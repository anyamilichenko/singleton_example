package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ВАРИАНТ №1 (реализация без защиты от гонок)

type naiveDatabase struct {
	connectionString string
}

var naiveInstance *naiveDatabase

func GetNaiveDatabase() *naiveDatabase {
	if naiveInstance == nil {
		naiveInstance = &naiveDatabase{
			connectionString: "postgres://localhost:5432/mydb",
		}
	}
	return naiveInstance
}

// ВАРИАНТ №2 (через мьютекс)

type mutexDatabase struct {
	connectionString string
}

var (
	mutexInstance *mutexDatabase
	mutexLock     sync.Mutex
)

func GetMutexDatabase() *mutexDatabase {
	mutexLock.Lock()
	defer mutexLock.Unlock()

	if mutexInstance == nil {
		mutexInstance = &mutexDatabase{
			connectionString: "postgres://localhost:5432/mydb",
		}
	}
	return mutexInstance
}

// ВАРИАНТ №3 (через sync.Once)
type Database struct {
	connectionString string
	connectedAt      time.Time
	queryCount       int64 // используем atomic для безопасного счётчика
}

var (
	dbInstance *Database
	dbOnce     sync.Once
)

func GetDatabase() *Database {
	dbOnce.Do(func() {
		// Этот код выполнится один раз за всю жизнь программы,
		// независимо от того, сколько горутин одновременно вызвали GetDatabase().
		fmt.Println(" Создано подключение к БД (это происходит только один раз)")
		time.Sleep(100 * time.Millisecond)
		dbInstance = &Database{
			connectionString: "postgres://localhost:5432/mydb",
			connectedAt:      time.Now(),
		}
	})
	return dbInstance
}

func (d *Database) Query(sql string) string {
	atomic.AddInt64(&d.queryCount, 1)
	return fmt.Sprintf("результат запроса: %s", sql)
}

// QueryCount возвращает количество выполненных запросов
func (d *Database) QueryCount() int64 {
	return atomic.LoadInt64(&d.queryCount)
}

// ConnectedAt возвращает момент создания экземпляра для того, чтобы
// доказать, что объект действительно один и тот же
func (d *Database) ConnectedAt() time.Time {
	return d.connectedAt
}

func main() {

	fmt.Println("1. Получаем экземпляр БД из 1000 горутин одновременно:")

	var wg sync.WaitGroup
	instances := make(chan *Database, 1000)

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			db := GetDatabase()
			db.Query("SELECT * FROM users")
			instances <- db
		}()
	}

	wg.Wait()
	close(instances)

	// Проверяем, что все 1000 горутин получили один и тот же объект,
	// если все указывают на одну и ту же область
	// памяти, то Singleton работает корректно
	var firstPtr *Database
	allSame := true
	count := 0
	for inst := range instances {
		count++
		if firstPtr == nil {
			firstPtr = inst
		} else if firstPtr != inst {
			allSame = false
		}
	}

	fmt.Printf("\n2. Результаты:\n")
	fmt.Printf("   Всего горутин:           %d\n", count)
	fmt.Printf("   Все получили один объект: %v\n", allSame)
	fmt.Printf("   Адрес объекта в памяти:   %p\n", firstPtr)
	fmt.Printf("   Объект создан в:          %s\n", firstPtr.ConnectedAt().Format("15:04:05.000"))
	fmt.Printf("   Запросов выполнено:       %d\n", firstPtr.QueryCount())

	fmt.Println("\n3. Повторный вызов GetDatabase() инициализация не запустится:")
	db2 := GetDatabase()
	fmt.Printf("   Это тот же самый объект?  %v\n", db2 == firstPtr)
}
