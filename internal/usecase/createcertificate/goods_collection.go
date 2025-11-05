package certificate

type Good struct {
	ID           int64
	BasePrice    float64
	TotalPrice   float64
	CouponTypeID string
	Quantity     int64
	Certificates []int64
}

type GoodsCollection struct {
	Goods map[string]Good
}

func NewGoodsCollection() *GoodsCollection {
	return &GoodsCollection{Goods: make(map[string]Good)}
}

// Добавляет новый товар в коллекцию.
func (gc *GoodsCollection) AddGood(id string, good Good) {
	gc.Goods[id] = good
}

// Добавляет купоны к товарам.
func (gc *GoodsCollection) AddCouponTypeID(id string, couponTypeID string) {
	if good, exists := gc.Goods[id]; exists {
		good.CouponTypeID = couponTypeID
		gc.Goods[id] = good
	}
}

// Добавляет сертификаты к товарам.
func (gc *GoodsCollection) AddCertificates(id string, certificates []int64) {
	if good, exists := gc.Goods[id]; exists {
		good.Certificates = certificates
		gc.Goods[id] = good
	}
}

// Создает список идентификаторов товаров в формате integer.
func (gc *GoodsCollection) ToIntIDs() ([]int64, error) {
	ids := make([]int64, 0, len(gc.Goods))

	for _, good := range gc.Goods {
		ids = append(ids, good.ID)
	}

	return ids, nil
}

// Создает список товаров.
func (gc *GoodsCollection) ToGoods() []Good {
	goods := make([]Good, 0, len(gc.Goods))
	for _, good := range gc.Goods {
		goods = append(goods, good)
	}

	return goods
}
