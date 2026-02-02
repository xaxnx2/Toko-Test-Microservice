package repository

import (
	model "GC1P3/Model"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type UserRepository struct {
	Collection *mongo.Collection
}

func NewUserRepo(Collection *mongo.Collection) *UserRepository {
	return &UserRepository{Collection: Collection}
}

func (r *UserRepository) GetById(ctx context.Context, id string) (model.User, error) {
	var user model.User
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		fmt.Println("error in repo:", err)
		return model.User{}, err
	}
	filter := bson.M{"_id": objID}
	err = r.Collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		fmt.Println("error in repo:", err)
		return model.User{}, err
	}
	return user, nil

}

func (r *UserRepository) Create(ctx context.Context, u *model.User) error {

	_, err := r.Collection.InsertOne(ctx, u)
	if err != nil {
		fmt.Println("error in repo:", err)
		return err
	}
	return nil
}

func (r *UserRepository) Update(ctx context.Context, u model.User, id string) error {

	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		fmt.Println("error in repo:", err)
		return err
	}
	filter := bson.M{"_id": objID}
	update := bson.M{
		"$set": bson.M{
			"name":       u.Name,
			"email":      u.Email,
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

func (r *UserRepository) Delete(ctx context.Context, id string) error {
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
