package repository

import (
	model "GC1P3/Model"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ProductRepository struct {
	Collection *mongo.Collection
}

func NewProductRepo(Collection *mongo.Collection) *ProductRepository {
	return &ProductRepository{Collection: Collection}
}

func (r *ProductRepository) GetById(ctx context.Context, id string) (model.Product, error) {
	var Product model.Product
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		fmt.Println("error in repo:", err)
		return model.Product{}, err
	}
	filter := bson.M{"_id": objID}
	err = r.Collection.FindOne(ctx, filter).Decode(&Product)
	if err != nil {
		fmt.Println("error in repo:", err)
		return model.Product{}, err
	}
	return Product, nil

}

func (r *ProductRepository) Create(ctx context.Context, u *model.Product) error {

	_, err := r.Collection.InsertOne(ctx, u)
	if err != nil {
		fmt.Println("error in repo:", err)
		return err
	}
	return nil
}

func (r *ProductRepository) Update(ctx context.Context, u model.Product, id string) error {

	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		fmt.Println("error in repo:", err)
		return err
	}
	filter := bson.M{"_id": objID}
	update := bson.M{
		"$set": bson.M{
			"name":       u.Name,
			"price":      u.Price,
			"stock":      u.Stock,
			"created_at": u.Created_at,
			"updated_at": time.Now(),
		},
	}
	_, err = r.Collection.UpdateOne(ctx, filter, update)
	if err != nil {
		fmt.Println("error in repo:", err)
		return err
	}
	return nil
}

func (r *ProductRepository) Delete(ctx context.Context, id string) error {
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		fmt.Println("error in repo:", err)
		return err
	}
	filter := bson.M{"_id": objID}

	_, err = r.Collection.DeleteOne(ctx, filter)
	if err != nil {
		fmt.Println("error in repo:", err)
		return err
	}
	return nil
}
