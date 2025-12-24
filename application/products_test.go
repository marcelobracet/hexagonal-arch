package application_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/marcelobracet/arq-hexagonal/application"
	"github.com/marcelobracet/arq-hexagonal/application/constants"
	"github.com/stretchr/testify/require"
)

func TestProduct_Enable(t *testing.T) {
	product := application.Product{
		ID:     "1",
		Name:   "Product 1",
		Price:  100.00,
		Status: constants.PRODUCT_ENABLED,
	}

	err := product.Enable()
	if err != nil {
		t.Errorf("Error enabling product: %s", err)
	}
}

func TestProduct_Disable(t *testing.T) {
	products := []application.Product{
		{
			ID:     uuid.New().String(),
			Name:   "Product 1",
			Price:  0,
			Status: constants.PRODUCT_DISABLED,
		},
		{
			ID:     uuid.New().String(),
			Name:   "Product 2",
			Price:  0,
			Status: constants.PRODUCT_DISABLED,
		},
		{
			ID:     uuid.New().String(),
			Name:   "Product 3",
			Price:  0,
			Status: constants.PRODUCT_DISABLED,
		},
		{
			ID:     uuid.New().String(),
			Name:   "Product 4",
			Price:  0,
			Status: constants.PRODUCT_DISABLED,
		},
	}

	for i, product := range products {
		err := product.Disable()
		require.Nil(t, err)
		require.Equal(t, constants.PRODUCT_DISABLED, products[i].Status)
	}
}

func TestProduct_GetID(t *testing.T) {
	expectedID := uuid.New().String()

	product := application.Product{
		ID:     expectedID,
		Name:   "Product 1",
		Price:  100.00,
		Status: constants.PRODUCT_ENABLED,
	}

	id := product.GetID()
	require.Equal(t, expectedID, id)
}

func TestProduct_GetName(t *testing.T) {
	product := application.Product{
		ID:     "1",
		Name:   "Product 1",
		Price:  100.00,
		Status: constants.PRODUCT_ENABLED,
	}

	name := product.GetName()
	if name != "Product 1" {
		t.Errorf("Expected Name to be Product 1, got %s", name)
	}
}

func TestProduct_GetPrice(t *testing.T) {
	product := application.Product{
		ID:     "1",
		Name:   "Product 1",
		Price:  100.00,
		Status: constants.PRODUCT_ENABLED,
	}

	price := product.GetPrice()
	if price != 100.00 {
		t.Errorf("Expected Price to be 100.00, got %f", price)
	}
}

func TestProduct_IsValid(t *testing.T) {
	validUUID := uuid.New().String()

	product := application.Product{
		ID:     validUUID,
		Name:   "Test",
		Status: constants.PRODUCT_ENABLED,
	}

	_, err := product.IsValid()
	require.Nil(t, err)

	product.Name = ""
	_, err = product.IsValid()
	require.Equal(t, "the name is required", err.Error())
}
