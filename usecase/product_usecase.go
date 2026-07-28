package usecase

import (
	"go-api/model"
	"go-api/repository"
)

type ProductUseCase struct {
	repository repository.ProductRepository
}

func NewProductUseCase(repo repository.ProductRepository) ProductUseCase {
	return ProductUseCase{
		repository: repo,
	}
}

func (pu *ProductUseCase) GetProducts() ([]model.Product, error) {
	return pu.repository.GetProducts()
}

func (pu *ProductUseCase) CreateProduct(product model.Product) (model.Product, error) {
	productId, err := pu.repository.CreateProduct(product)

	if err != nil {
		return model.Product{}, err
	}
	product.ID = productId

	return product, nil
}

func (pu *ProductUseCase) GetProductByID(id_product int) (*model.Product, error) {
	product, err := pu.repository.GetProductByID(id_product)

	if err != nil {
		return nil, err
	}

	return product, nil
}

func (pu *ProductUseCase) DeleteProduct(id_product int) (bool, error) {
	productDeleted, err := pu.repository.DeleteProduct(id_product)

	if err != nil {
		return productDeleted, err
	}

	return productDeleted, nil
}

func (pu *ProductUseCase) UpdateProduct(product model.Product, id_product int) (*model.Product, error) {
	productId, err := pu.repository.UpdateProduct(product, id_product)

	if err != nil {
		return &model.Product{}, err
	}
	product.ID = productId

	return &product, nil
}
