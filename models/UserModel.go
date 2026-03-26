package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	UserName     string             `bson:"username" validate:"required, min=3, max=15"`
	Email        string             `bson:"email" json:"email" validate:"required,email"`
	Password     string             `bson:"password" json:"password" validate:"required,min=6"`
	Token        string             `bson:"token" json:"token"`
	RefreshToken string             `bson:"refreshToken" json:"refreshToken"`
	UserType     string             `bson:"userType" json:"userType" validate:"required,eq=ADMIN|eq=USER"`
}
