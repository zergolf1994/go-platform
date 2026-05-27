package model

import "github.com/zergolf1994/goose"

type Setting struct {
	goose.BaseModel `bson:",inline"`
	Name            string      `bson:"name" json:"name" goose:"required,unique"`
	Value           interface{} `bson:"value" json:"value" goose:"required"`
}

var SettingModel = goose.NewModel[Setting]("settings")
