package model

import "github.com/zergolf1994/goose"

type Ingest struct {
	goose.BaseModel `bson:",inline"`
	FileID          string   `bson:"fileId" json:"fileId" goose:"required,index"`
	SourceType      string   `bson:"sourceType" json:"sourceType" goose:"required"`
	Status          string   `bson:"status" json:"status" goose:"default:uploading"`
	URL             *string  `bson:"url,omitempty" json:"url"`
	Size            *int64   `bson:"size,omitempty" json:"size"`
	Progress        *float64 `bson:"progress,omitempty" json:"progress"`
	Error           *string  `bson:"error,omitempty" json:"error"`
}

var IngestModel = goose.NewModel[Ingest]("ingests")
