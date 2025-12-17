package service

import (
	"context"
	"log"
	"simple-api/internal/domain"
	"simple-api/internal/repository"
)

type ProductService interface {
	GetProducts(ctx context.Context) ([]domain.Product, error)
	GetProduct(ctx context.Context, id string) (domain.Product, error)
	CreateProduct(ctx context.Context, product domain.Product) error
	UpdateProduct(ctx context.Context, id string, product domain.Product) error
	DeleteProduct(ctx context.Context, id string) error
}

type ProductServiceImpl struct {
	Repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &ProductServiceImpl{Repo: repo}
}

func (service *ProductServiceImpl) GetProducts(ctx context.Context) ([]domain.Product, error) {
	result, err := service.Repo.GetProducts(ctx)
	if err != nil {
		log.Println("ERROR:", err)
		return result,  err
	}
	return result, nil
}
func (service *ProductServiceImpl) GetProduct(ctx context.Context, id string) (domain.Product, error) {
	result, err := service.Repo.GetProduct(ctx, id)
	if err != nil {
		log.Println("ERROR:", err)
		return result,  err
	}
	return result, nil
}
func (service *ProductServiceImpl) CreateProduct(ctx context.Context, product domain.Product) error {
	err := service.Repo.CreateProduct(ctx, product)
	if err != nil {
		log.Println("ERROR:", err)
		return err
	}
	return nil	
}
func (service *ProductServiceImpl) UpdateProduct(ctx context.Context, id string, product domain.Product) error {
	err := service.Repo.UpdateProduct(ctx, id, product)
	if err != nil {
		log.Println("ERROR:", err)
		return err
	}
	return nil
}
func (service *ProductServiceImpl) DeleteProduct(ctx context.Context, id string) error {
	err := service.Repo.DeleteProduct(ctx, id)
	if err != nil {
		log.Println("ERROR:", err)
		return err
	}
	return nil
}