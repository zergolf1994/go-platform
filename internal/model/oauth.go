package model

import "github.com/zergolf1994/goose"

type OAuthProvider struct {
	goose.BaseModel `bson:",inline"`
	ProviderID      string `bson:"providerId" json:"providerId" goose:"required,unique"`
	ClientID        string `bson:"clientId" json:"clientId" goose:"required"`
	ClientSecret    string `bson:"clientSecret" json:"-" goose:"required"`
	Enable          bool   `bson:"enable" json:"enable"`
}

var OAuthProviderModel = goose.NewModel[OAuthProvider]("oauths")
