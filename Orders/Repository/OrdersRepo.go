package repository

import (
	model "GC1P3/Model"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type OrdersRepository struct {
	Collection *mongo.Collection
}

func NewOrdersRepo(Collection *mongo.Collection) *OrdersRepository {
	return &OrdersRepository{Collection: Collection}
}

func (r *OrdersRepository) GetById(ctx context.Context, id string) (model.Orders, error) {
	var Orders model.Orders
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		fmt.Println("error in repo:", err)
		return model.Orders{}, err
	}
	filter := bson.M{"_id": objID}
	err = r.Collection.FindOne(ctx, filter).Decode(&Orders)
	if err != nil {
		fmt.Println("error in repo:", err)
		return model.Orders{}, err
	}
	return Orders, nil

}

func (r *OrdersRepository) GetFufiledOrders(ctx context.Context) ([]model.Orders, error) {
	var Orders []model.Orders
	filter := bson.M{"fuffiled": "YES"}
	cursor, err := r.Collection.Find(ctx, filter)
	if err != nil {
		fmt.Println("error in repo:", err)
		return []model.Orders{}, err
	}
	cursor.All(ctx, &Orders)
	defer cursor.Close(ctx)
	return Orders, nil
}

func (r *OrdersRepository) Create(ctx context.Context, u *model.Orders) error {

	_, err := r.Collection.InsertOne(ctx, u)
	if err != nil {
		fmt.Println("error in repo:", err)
		return err
	}
	return nil
}

func (r *OrdersRepository) Update(ctx context.Context, u model.Orders, id string) error {

	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		fmt.Println("error in repo:", err)
		return err
	}
	filter := bson.M{"_id": objID}
	update := bson.M{
		"$set": bson.M{
			"user_id":    u.User_id,
			"product_id": u.Product_id,
			"quantity":   u.Quantity,
			"total":      u.Total,
			"fufiled":    u.Fufiled,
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

func (r *OrdersRepository) Delete(ctx context.Context, id string) error {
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
