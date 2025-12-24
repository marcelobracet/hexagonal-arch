package application

import (
	"errors"

	"github.com/asaskevich/govalidator"
	"github.com/google/uuid"
	"github.com/marcelobracet/arq-hexagonal/application/constants"
)

func init() {
	govalidator.SetFieldsRequiredByDefault(true)
}

type IProduct interface {
	IsValid() (bool, error)
	Enable() error
	Disable() error
	GetID() string
	GetName() string
	GetStatus() constants.PRODUCT_STATUS
	GetPrice() float64
}

type Product struct {
	ID     string                   `valid:"uuidv4"`
	Name   string                   `valid:"required"`
	Price  float64                  `valid:"float,optional"`
	Status constants.PRODUCT_STATUS `valid:"required"`
}

func NewProduct() *Product {
	return &Product{
		ID:     uuid.New().String(),
		Status: constants.PRODUCT_ENABLED,
	}
}

func (p *Product) Enable() error {
	if p.Price > 0 {
		p.Status = constants.PRODUCT_ENABLED
		return nil
	}
	return errors.New("the price must be greater than zero to enable the product")
}

func (p *Product) Disable() error {
	if p.Price == 0 {
		p.Status = constants.PRODUCT_DISABLED
		return nil
	}
	return errors.New("the price must be zero to disable the product")
}

func (p *Product) GetID() string {
	if _, err := uuid.Parse(p.ID); err != nil {
		return "Invalid UUID: " + err.Error()
	}
	return p.ID
}

func (p *Product) GetName() string {
	return p.Name
}

func (p *Product) GetStatus() constants.PRODUCT_STATUS {
	return p.Status
}

func (p *Product) GetPrice() float64 {
	return p.Price
}

func (p *Product) IsValid() (bool, error) {
	if p.Name == "" {
		return false, errors.New("the name is required")
	}

	if p.Price < 0 {
		return false, errors.New("the price must be greater than zero")
	}

	_, err := govalidator.ValidateStruct(p)
	if err != nil {
		return false, errors.New("the product is not valid: " + err.Error())
	}

	return true, nil
}
