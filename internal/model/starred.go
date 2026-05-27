package model

import "github.com/zergolf1994/goose"

type Starred struct {
	goose.BaseModel `bson:",inline"`
	FileID          string `bson:"fileId" json:"fileId" goose:"required,index"`
	UserID          string `bson:"userId" json:"userId" goose:"required,index"`
}

var StarredModel = goose.NewModel[Starred]("starred")
