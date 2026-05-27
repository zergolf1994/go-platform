package model

import "github.com/zergolf1994/goose"

type VideoProcess struct {
	goose.BaseModel `bson:",inline"`
	FileID          string      `bson:"fileId" json:"fileId" goose:"required,index"`
	Status          string      `bson:"status" json:"status" goose:"default:pending"`
	Progress        float64     `bson:"progress" json:"progress"`
	Data            interface{} `bson:"data,omitempty" json:"data"`
	Error           *string     `bson:"error,omitempty" json:"error"`
}

var VideoProcessModel = goose.NewModel[VideoProcess]("video_processes")
