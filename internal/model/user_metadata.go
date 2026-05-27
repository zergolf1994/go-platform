package model

import "github.com/zergolf1994/goose"

type UserMetadata struct {
	goose.BaseModel `bson:",inline"`
	UserID          string      `bson:"userId" json:"userId" goose:"required,index"`
	Name            string      `bson:"name" json:"name" goose:"required"`
	Value           interface{} `bson:"value" json:"value" goose:"required"`
}

var UserMetadataModel = goose.NewModel[UserMetadata]("user_metadata")
