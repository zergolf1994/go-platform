package model

import (
	"time"

	"github.com/zergolf1994/goose"
)

type Account struct {
	goose.BaseModel    `bson:",inline"`
	UserID             string     `bson:"userId" json:"userId" goose:"required,index"`
	AccountID          string     `bson:"accountId" json:"accountId" goose:"required"`
	ProviderID         string     `bson:"providerId" json:"providerId" goose:"required"`
	AccessToken        *string    `bson:"accessToken,omitempty" json:"-"`
	RefreshToken       *string    `bson:"refreshToken,omitempty" json:"-"`
	AccessTokenExpires *time.Time `bson:"accessTokenExpiresAt,omitempty" json:"-"`
	Password           *string    `bson:"password,omitempty" json:"-"`
}

var AccountModel = goose.NewModel[Account]("account")
