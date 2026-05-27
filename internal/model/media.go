package model

import (
	"time"

	"github.com/zergolf1994/goose"
)

type Media struct {
	goose.BaseModel `bson:",inline"`
	Type            string         `bson:"type" json:"type" goose:"default:video"`
	FileName        *string        `bson:"fileName,omitempty" json:"fileName"`
	MimeType        *string        `bson:"mimeType,omitempty" json:"mimeType"`
	Resolution      *string        `bson:"resolution,omitempty" json:"resolution" goose:"index"`
	StorageID       *string        `bson:"storageId,omitempty" json:"storageId" goose:"index"`
	Path            *string        `bson:"path,omitempty" json:"path"`
	SourceHash      *string        `bson:"sourceHash,omitempty" json:"sourceHash" goose:"index"`
	FileID          *string        `bson:"fileId,omitempty" json:"fileId" goose:"index"`
	UserID          *string        `bson:"userId,omitempty" json:"userId" goose:"index"`
	ClonedFrom      *string        `bson:"clonedFrom,omitempty" json:"clonedFrom" goose:"index"`
	Metadata        *MediaMetadata `bson:"metadata,omitempty" json:"metadata"`
	Prewarm         interface{}    `bson:"prewarm,omitempty" json:"prewarm"`
	DeletedAt       *time.Time     `bson:"deletedAt,omitempty" json:"deletedAt"`
}

var MediaModel = goose.NewModel[Media]("medias")

type MediaMetadata struct {
	Size      int64   `bson:"size" json:"size"`
	Width     int     `bson:"width" json:"width"`
	Height    int     `bson:"height" json:"height"`
	Duration  float64 `bson:"duration" json:"duration"`
	DirectURL *string `bson:"directUrl,omitempty" json:"directUrl,omitempty"`
}
