package model

import "github.com/zergolf1994/goose"

type Ads struct {
	goose.BaseModel `bson:",inline"`
	SpaceID         string      `bson:"spaceId" json:"spaceId" goose:"required,index"`
	CreatorID       string      `bson:"creatorId" json:"creatorId" goose:"required"`
	Name            string      `bson:"name" json:"name" goose:"required"`
	Type            string      `bson:"type" json:"type" goose:"required"`
	Status          string      `bson:"status" json:"status" goose:"default:active"`
	Content         *AdsContent `bson:"content,omitempty" json:"content"`
}

var AdsModel = goose.NewModel[Ads]("ads")

type AdsContent struct {
	MP4URL      *string  `bson:"mp4Url,omitempty" json:"mp4Url,omitempty"`
	SkipSeconds *int     `bson:"skipSeconds,omitempty" json:"skipSeconds,omitempty"`
	ImageURL    *string  `bson:"imageUrl,omitempty" json:"imageUrl,omitempty"`
	ShowOn      []string `bson:"showOn,omitempty" json:"showOn,omitempty"`
	WebsiteURL  *string  `bson:"websiteUrl,omitempty" json:"websiteUrl,omitempty"`
	Script      *string  `bson:"script,omitempty" json:"script,omitempty"`
}
