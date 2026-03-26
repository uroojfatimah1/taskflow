package repository

import (
	"context"
	"task-mangement/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(col *mongo.Collection) *UserRepository {
	return &UserRepository{collection: col}
}

func (r *UserRepository) CreateUser(user models.User) error {
	_, err := r.collection.InsertOne(context.TODO(), user)
	return err
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(context.TODO(), bson.M{"email": email}).Decode(&user)
	return &user, err
}

func (r *UserRepository) UpdateRefreshToken(userID primitive.ObjectID, refreshToken string) error {
	_, err := r.collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": userID},
		bson.M{"$set": bson.M{"refreshToken": refreshToken}},
	)
	return err
}

func (r *UserRepository) FindAll() ([]models.User, error) {
	cursor, err := r.collection.Find(context.TODO(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	users := []models.User{}
	if err := cursor.All(context.TODO(), &users); err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UserRepository) FindByRefreshToken(token string) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(
		context.TODO(),
		bson.M{"refreshToken": token},
	).Decode(&user)

	return &user, err
}
