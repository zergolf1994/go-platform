package model

import "github.com/zergolf1994/goose"

type User struct {
	goose.BaseModel  `bson:",inline"`
	Name             string  `bson:"name" json:"name" goose:"required"`
	Email            string  `bson:"email" json:"email" goose:"required,unique"`
	EmailVerified    bool    `bson:"emailVerified" json:"emailVerified"`
	TwoFactorEnabled bool    `bson:"twoFactorEnabled" json:"twoFactorEnabled"`
	Role             string  `bson:"role" json:"role" goose:"default:user,index"`
	Image            *string `bson:"image,omitempty" json:"image"`
	Country          *string `bson:"country,omitempty" json:"country"`
	IsDelete         bool    `bson:"isDelete" json:"isDelete"`
}

var UserModel = goose.NewModel[User]("user")
