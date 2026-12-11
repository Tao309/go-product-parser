package parsedfile

import (
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/Tao309/go-product-parser/app"
	"github.com/Tao309/go-product-parser/models"
)

type PoolItem map[string]int64

type ShopStorage struct {
	PendingPool   PoolItem
	ProcessedPool PoolItem
	mu            sync.Mutex
	wg            sync.WaitGroup
	count         atomic.Int32
}

type Storages struct {
	Shops map[string]*ShopStorage
}

const limitToSaving = 100 // to ENV

func InitStorages(application *app.App) *Storages {
	storages := &Storages{
		Shops: make(map[string]*ShopStorage),
	}

	for _, shop := range *application.Shops {
		storages.Shops[shop.Code] = &ShopStorage{
			PendingPool:   make(PoolItem),
			ProcessedPool: make(PoolItem),
		}
	}

	return storages
}

func (s *Storages) AddProducts(shop string, products []models.ParsedProduct) {
	shopStorage, shopExists := s.Shops[shop]

	if !shopExists {
		//log.Println("Not found shop in storage", shop)
		return
	}

	shopStorage.mu.Lock()

	for _, product := range products {
		shopStorage.PendingPool[product.ProductId] = product.Price
	}

	shopStorage.mu.Unlock()

	if len(shopStorage.PendingPool) < limitToSaving {
		return
	}

	shopStorage.wg.Add(1)

	go func() {
		defer shopStorage.wg.Done()

		fmt.Println(shop, "has >=", limitToSaving, "products")
		s.ProcessProducts(shop)
	}()

	shopStorage.wg.Wait()
}

func (s *Storages) ProcessProducts(shop string) {
	shopStorage, exists := s.Shops[shop]
	if !exists {
		return
	}

	shopStorage.mu.Lock()
	defer shopStorage.mu.Unlock()

	fmt.Println(shop, "processing", len(shopStorage.PendingPool))

	for productId, price := range shopStorage.PendingPool {
		shopStorage.ProcessedPool[productId] = price
		delete(shopStorage.PendingPool, productId)
		shopStorage.count.Add(1)
	}
}

func (s *Storages) Done() {
	for shopCode, shopStorage := range s.Shops {
		if len(shopStorage.PendingPool) <= 0 {
			continue
		}

		shopStorage.wg.Add(1)

		go func() {
			defer shopStorage.wg.Done()
			s.ProcessProducts(shopCode)
		}()

		shopStorage.wg.Wait()

		fmt.Println(shopCode, "has", shopStorage.count.Load())
	}
}
