package parsedfile

import (
	"errors"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Tao309/go-product-parser/app"
	"github.com/Tao309/go-product-parser/models"
)

type PoolItem map[string]int64

type toInsertData struct {
	ProductID string
	Price     int64
}

type ShopStorage struct {
	PendingPool PoolItem
	FailedPool  [][]toInsertData
	mu          sync.Mutex
	wg          sync.WaitGroup
	count       atomic.Int32
	toInsertCh  chan []toInsertData
}

type Storages struct {
	Shops map[string]*ShopStorage
}

const limitToSaving = 100 // to ENV

// InitStorages Инициализация хранилищ.
func InitStorages(application *app.App) *Storages {
	storages := &Storages{
		Shops: make(map[string]*ShopStorage),
	}

	for _, shop := range *application.Shops {
		storages.Shops[shop.Code] = &ShopStorage{
			PendingPool: make(PoolItem),
			toInsertCh:  make(chan []toInsertData, 10),
		}
	}

	return storages
}

// StartWorkers Запускаем по одному worker для каждого магазина.
func (s *Storages) StartWorkers() {
	for shopCode, shopStorage := range s.Shops {
		shopStorage.wg.Add(1)

		go func(code string, storage *ShopStorage) {
			defer storage.wg.Done()

			for insertData := range storage.toInsertCh {
				fmt.Println(code, "received:", len(insertData))

				err := s.processBatch(code, insertData)

				if err != nil {
					// @todo добавить обработку FailedPool и последующее сохранение в DLQ
					storage.mu.Lock()
					storage.FailedPool = append(storage.FailedPool, insertData)
					storage.mu.Unlock()

					fmt.Println(err)
					continue
				}

				storage.count.Add(int32(len(insertData)))

			}
		}(shopCode, shopStorage)
	}
}

// @todo вынести в ENV
const maxAttempts = 3

func (s *Storages) processBatch(shop string, insertData []toInsertData) error {
	for attempt := 0; attempt <= maxAttempts; attempt++ {
		//err := s.SaveBatch(shop, insertData)
		err := errors.New("can not save")

		if err == nil {
			return nil
		}

		fmt.Printf(
			"[%s] Ошибка записи, попытка %d/%d: %v\n",
			shop, attempt, maxAttempts, err,
		)

		if attempt < maxAttempts {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
	}

	return fmt.Errorf(
		"не удалось сохранить пакет магазина %s после %d попыток",
		shop, maxAttempts,
	)

}

// AddProducts Добавляем товару в PendingPool.
func (s *Storages) AddProducts(shop string, products []models.ParsedProduct) {
	shopStorage, shopExists := s.Shops[shop]

	if !shopExists {
		log.Println("Not found shop in storage", shop)
		return
	}

	shopStorage.mu.Lock()

	for _, product := range products {
		shopStorage.PendingPool[product.ProductId] = product.Price
	}

	var insertData []toInsertData

	if len(shopStorage.PendingPool) >= limitToSaving {
		insertData = takeBatchLocked(shopStorage)
	}

	shopStorage.mu.Unlock()

	if len(insertData) > 0 {
		shopStorage.toInsertCh <- insertData
	}
}

// Забирает все товары из PendingPool.
// Вызывается только при заблокированном mutex.
func takeBatchLocked(shopStorage *ShopStorage) []toInsertData {
	insertData := make([]toInsertData, 0, len(shopStorage.PendingPool))

	for productId, price := range shopStorage.PendingPool {
		insertData = append(insertData, toInsertData{
			ProductID: productId,
			Price:     price,
		})

		delete(shopStorage.PendingPool, productId)
	}

	return insertData
}

// ProcessProducts Принудительная отправка оставшихся товаров.
func (s *Storages) ProcessProducts(shop string) {
	shopStorage, exists := s.Shops[shop]
	if !exists {
		return
	}

	shopStorage.mu.Lock()
	insertData := takeBatchLocked(shopStorage)
	shopStorage.mu.Unlock()

	if len(insertData) == 0 {
		return
	}

	shopStorage.toInsertCh <- insertData
}

// Done Завершение работы.
func (s *Storages) Done() {
	for shopCode := range s.Shops {
		s.ProcessProducts(shopCode)
	}

	for _, shopStorage := range s.Shops {
		close(shopStorage.toInsertCh)
	}

	for shopCode, shopStorage := range s.Shops {
		shopStorage.wg.Wait()

		fmt.Println(shopCode, "processed:", shopStorage.count.Load())
	}
}
