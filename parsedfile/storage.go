package parsedfile

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Tao309/go-product-parser/app"
	"github.com/Tao309/go-product-parser/models"
	"github.com/Tao309/go-product-parser/repositories"
)

type PoolItem map[string]int64

type toInsertData struct {
	ProductID string
	Price     int64
}

type ShopStorage struct {
	Shop           *models.Shop
	PendingPool    PoolItem
	FailedPool     [][]toInsertData
	mu             sync.Mutex
	wg             sync.WaitGroup
	ProcessedCount atomic.Int32
	UpdatedCount   atomic.Int32
	CreatedCount   atomic.Int32
	toInsertCh     chan []toInsertData
}

type Storages struct {
	Shops             map[string]*ShopStorage
	ProductRepository *repositories.ProductRepository
}

// InitStorages Инициализация хранилищ.
func InitStorages(application *app.App) *Storages {
	storages := &Storages{
		Shops:             make(map[string]*ShopStorage, len(*application.Shops)),
		ProductRepository: repositories.NewProductRepository(application),
	}

	for _, shop := range *application.Shops {
		storages.Shops[shop.Code] = &ShopStorage{
			Shop:        &shop,
			PendingPool: make(PoolItem),
			toInsertCh:  make(chan []toInsertData, 10),
		}
	}

	return storages
}

// StartWorkers Запускаем по одному worker для каждого магазина.
func (s *Storages) StartWorkers(ctx context.Context) {
	for shopCode, shopStorage := range s.Shops {
		shopStorage.wg.Add(1)

		go func(shopCode string, storage *ShopStorage) {
			defer storage.wg.Done()

			for insertData := range storage.toInsertCh {
				err := s.processBatch(ctx, storage, insertData)

				if err != nil {
					// @todo добавить обработку FailedPool и последующее сохранение в DLQ
					storage.mu.Lock()
					storage.FailedPool = append(storage.FailedPool, insertData)
					storage.mu.Unlock()

					fmt.Println(err)
					continue
				}

				storage.ProcessedCount.Add(int32(len(insertData)))
			}
		}(shopCode, shopStorage)
	}
}

func (s *Storages) processBatch(ctx context.Context, storage *ShopStorage, insertData []toInsertData) error {
	productItems := make([]repositories.ProductItem, len(insertData))

	for i, data := range insertData {
		productItems[i] = repositories.ProductItem{
			ShopProductID: data.ProductID,
			Price:         data.Price,
		}
	}

	maxAttempts, err := strconv.Atoi(os.Getenv("SAVE_BATCH_MAX_ATTEMPTS"))
	if err != nil {
		return fmt.Errorf("invalid SAVE_BATCH_MAX_ATTEMPTS: %w", err)
	}

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		log.Println(storage.Shop.Code, "|", "found", len(productItems))

		shopProductIDs := make([]string, 0, len(productItems))

		for _, data := range productItems {
			shopProductIDs = append(shopProductIDs, data.ShopProductID)
		}

		mapProducts, mpErr := s.ProductRepository.MapProducts(ctx, storage.Shop, shopProductIDs)
		if mpErr == nil {
			var createProductsPool, updateProductsPool []repositories.ProductItem

			createProductsPool, updateProductsPool, batchErr := s.prepareProductBatches(
				productItems,
				mapProducts,
			)

			if batchErr != nil {
				return batchErr
			}

			if len(createProductsPool) > 0 {
				rowsCreateAffected, cpErr := s.ProductRepository.CreateProducts(repositories.ProductBatch{
					Ctx:          ctx,
					Shop:         storage.Shop,
					ProductItems: createProductsPool,
					MapProducts:  mapProducts,
					NowTime:      time.Now(),
				})

				if cpErr != nil {
					return cpErr
				}

				if rowsCreateAffected > 0 {
					log.Println(storage.Shop.Code, "|", "created", rowsCreateAffected)
					storage.CreatedCount.Add(int32(rowsCreateAffected))
				}
			}

			if len(updateProductsPool) > 0 {
				rowsUpdateAffected, upErr := s.ProductRepository.UpdateProducts(repositories.ProductBatch{
					Ctx:          ctx,
					Shop:         storage.Shop,
					ProductItems: updateProductsPool,
					MapProducts:  mapProducts,
					NowTime:      time.Now(),
				})

				if upErr != nil {
					return upErr
				}

				if rowsUpdateAffected > 0 {
					log.Println(storage.Shop.Code, "|", "updated:", rowsUpdateAffected)
					storage.UpdatedCount.Add(int32(rowsUpdateAffected))
				}
			}

			return nil
		}

		log.Printf(
			"[%s] Ошибка записи, попытка %d/%d: %v\n",
			storage.Shop.Code, attempt, maxAttempts, mpErr,
		)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt) * time.Second):
		}
	}

	return fmt.Errorf(
		"не удалось сохранить пакет магазина %s после %d попыток",
		storage.Shop.Code, maxAttempts,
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
		shopStorage.PendingPool[product.ShopProductId] = product.Price
	}

	var insertData []toInsertData

	limitSavingBatch, err := strconv.Atoi(os.Getenv("LIMIT_SAVING_BATCH"))
	if err != nil {
		shopStorage.mu.Unlock()
		log.Printf("invalid LIMIT_SAVING_BATCH: %v\n", err)
		return
	}

	if len(shopStorage.PendingPool) >= limitSavingBatch {
		insertData = takeBatchLocked(shopStorage)
	}

	shopStorage.mu.Unlock()

	if len(insertData) > 0 {
		shopStorage.toInsertCh <- insertData
	}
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

		count := shopStorage.ProcessedCount.Load()

		if count > 0 {
			log.Println(shopCode, "|", "processed", shopStorage.ProcessedCount.Load())
		}
	}
}

// prepareProductBatches подготовка товаров для репозитория
func (s *Storages) prepareProductBatches(
	productItems []repositories.ProductItem,
	mapProducts repositories.MapProduct,
) ([]repositories.ProductItem, []repositories.ProductItem, error) {
	createPool := make([]repositories.ProductItem, 0, len(productItems))
	updatePool := make([]repositories.ProductItem, 0, len(productItems))

	for _, productItem := range productItems {
		mapProduct, ok := mapProducts[productItem.ShopProductID]

		if !ok {
			createPool = append(createPool, productItem)
			continue
		}

		// Текущая цена уже ниже, пропускаем обновление
		if mapProduct.GetMinPrice() <= productItem.Price {
			continue
		}

		updatePool = append(updatePool, productItem)
	}

	return createPool, updatePool, nil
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
