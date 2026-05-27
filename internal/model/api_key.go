package model

import (
	"time"

	"github.com/zergolf1994/goose"
)

type ApiKey struct {
	goose.BaseModel `bson:",inline"`
	Name            string     `bson:"name" json:"name" goose:"required"`
	KeyHash         string     `bson:"keyHash" json:"-" goose:"required,unique"`
	Prefix          string     `bson:"prefix" json:"prefix" goose:"required"`
	LastUsedAt      *time.Time `bson:"lastUsedAt,omitempty" json:"lastUsedAt"`
	ExpiresAt       *time.Time `bson:"expiresAt,omitempty" json:"expiresAt"`
	CreatorID       string     `bson:"creatorId" json:"creatorId" goose:"required"`
	SpaceID         string     `bson:"spaceId" json:"spaceId" goose:"required,index"`
}

var ApiKeyModel = goose.NewModel[ApiKey]("api_keys")
