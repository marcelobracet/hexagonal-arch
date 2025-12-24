package application

type ProductServiceInterface interface {
	Get(id string) (IProduct, error)
	Create(name string, price float64) (IProduct, error)
	Enable(product IProduct) (IProduct, error)
	Disable(product IProduct) (IProduct, error)
}

type ProductService struct {
	Persistence ProductPersistenceInterface
}

type ProductPersistenceInterface interface {
	ProductReader
	ProductWriter
}

type ProductReader interface {
	Get(id string) (IProduct, error)
}

type ProductWriter interface {
	Save(product IProduct) (IProduct, error)
}

func (s *ProductService) Get(id string) (IProduct, error) {
	product, err := s.Persistence.Get(id)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *ProductService) Create(name string, price float64) (IProduct, error) {
	product := NewProduct()
	product.Name = name
	product.Price = price

	_, err := product.IsValid()
	if err != nil {
		return nil, err
	}

	result, err := s.Persistence.Save(product)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *ProductService) Enable(product IProduct) (IProduct, error) {
	err := product.Enable()
	if err != nil {
		return nil, err
	}

	result, err := s.Persistence.Save(product)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *ProductService) Disable(product IProduct) (IProduct, error) {
	err := product.Disable()
	if err != nil {
		return nil, err
	}

	result, err := s.Persistence.Save(product)
	if err != nil {
		return nil, err
	}

	return result, nil
}
