package repository

import (
	"database/sql"
	"fmt"
	"go-api/model"
)

type ProductRepository struct {
	conection *sql.DB
}

func NewProductRepository(connection *sql.DB) ProductRepository {
	return ProductRepository{
		conection: connection,
	}
}

func (pr *ProductRepository) GetProducts() ([]model.Product, error) {
	query := "select * from produto"
	rows, err := pr.conection.Query(query)
	if err != nil {
		fmt.Println(err)
		return []model.Product{}, err
	}
	var productList []model.Product
	var productObj model.Product

	for rows.Next() {
		err = rows.Scan(
			&productObj.ID,
			&productObj.Name,
			&productObj.Price,
		)
		if err != nil {
			fmt.Println(err)
			return []model.Product{}, err
		}
		productList = append(productList, productObj)
	}
	rows.Close()
	return productList, nil
}

func (pr *ProductRepository) CreateProduct(product model.Product) (int, error) {
	var id int
	query, err := pr.conection.Prepare(
		"INSERT INTO produto" +
			"(name,price)" +
			" VALUES ($1, $2) RETURNING id")

	if err != nil {
		fmt.Println(err)
		return 0, err
	}
	err = query.QueryRow(product.Name, product.Price).Scan(&id)

	if err != nil {
		fmt.Println(err)
		return 0, err
	}
	query.Close()
	return id, nil
}

func (pr *ProductRepository) GetProductByID(id_product int) (*model.Product, error) {
	var product model.Product
	query, err := pr.conection.Prepare("SELECT * FROM produto WHERE id = $1")
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	err = query.QueryRow(id_product).Scan(
		&product.ID,
		&product.Name,
		&product.Price,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	query.Close()
	return &product, nil
}

func (pr *ProductRepository) DeleteProduct(id_product int) (bool, error) {
	query, err := pr.conection.Prepare("DELETE FROM produto WHERE id = $1")
	if err != nil {
		fmt.Println(err)
		return false, err
	}
	res, err := query.Exec(id_product)
	if err != nil {
		fmt.Println(err)
		query.Close()
		return false, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		fmt.Println(err)
		query.Close()
		return false, err
	}

	query.Close()

	if rowsAffected == 0 {
		return false, nil
	}

	return true, nil
}

func (pr *ProductRepository) UpdateProduct(product model.Product, id int) (int, error) {
	var product_id int
	query, err := pr.conection.Prepare(
		"UPDATE produto " +
			"SET name = $1, price = $2 " +
			"WHERE id = $3 " +
			"RETURNING id")

	if err != nil {
		fmt.Println(err)
		return 0, err
	}
	err = query.QueryRow(product.Name, product.Price, id).Scan(&product_id)

	if err != nil {
		fmt.Println(err)
		return 0, err
	}
	query.Close()
	return product_id, nil
}
