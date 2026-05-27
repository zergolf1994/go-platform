package model

import (
	"time"

	"github.com/zergolf1994/goose"
)

type File struct {
	goose.BaseModel `bson:",inline"`
	Status          string        `bson:"status" json:"status" goose:"default:waiting"`
	Type            string        `bson:"type" json:"type" goose:"default:video"`
	Name            string        `bson:"name" json:"name" goose:"required"`
	CreatorID       *string       `bson:"creatorId,omitempty" json:"creatorId" goose:"index"`
	ParentID        *string       `bson:"parentId,omitempty" json:"parentId" goose:"index"`
	SpaceID         *string       `bson:"spaceId,omitempty" json:"spaceId" goose:"index"`
	ClonedFrom      *string       `bson:"clonedFrom,omitempty" json:"clonedFrom"`
	Metadata        *FileMetadata `bson:"metadata,omitempty" json:"metadata"`
}

var FileModel = goose.NewModel[File]("files")

type FileMetadata struct {
	Description *string    `bson:"description,omitempty" json:"description,omitempty"`
	Views       *int64     `bson:"views,omitempty" json:"views,omitempty"`
	Duration    *float64   `bson:"duration,omitempty" json:"duration,omitempty"`
	Highest     *int       `bson:"highest,omitempty" json:"highest,omitempty"`
	MimeType    *string    `bson:"mimeType,omitempty" json:"mimeType,omitempty"`
	Size        *int64     `bson:"size,omitempty" json:"size,omitempty"`
	TrashedAt   *time.Time `bson:"trashedAt,omitempty" json:"trashedAt,omitempty"`
	TrashedBy   *string    `bson:"trashedBy,omitempty" json:"trashedBy,omitempty"`
	DeletedAt   *time.Time `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	DeletedBy   *string    `bson:"deletedBy,omitempty" json:"deletedBy,omitempty"`
	Source      *string    `bson:"source,omitempty" json:"source,omitempty"`
	SourceType  *string    `bson:"sourceType,omitempty" json:"sourceType,omitempty"`
	SourceHash  *string    `bson:"sourceHash,omitempty" json:"sourceHash,omitempty"`
	Playlist    *string    `bson:"playlist,omitempty" json:"playlist,omitempty"`
	Purpose     *string    `bson:"purpose,omitempty" json:"purpose,omitempty"`
}
