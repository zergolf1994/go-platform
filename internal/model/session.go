package model

import (
	"time"

	"github.com/zergolf1994/goose"
)

type Session struct {
	goose.BaseModel `bson:",inline"`
	UserID          string    `bson:"userId" json:"userId" goose:"required,index"`
	Token           string    `bson:"token" json:"-" goose:"required,unique"`
	ExpiresAt       time.Time `bson:"expiresAt" json:"expiresAt" goose:"required"`
	IPAddress       *string   `bson:"ipAddress,omitempty" json:"ipAddress"`
	UserAgent       *string   `bson:"userAgent,omitempty" json:"userAgent"`
	Country         *string   `bson:"country,omitempty" json:"country"`
	Provider        *string   `bson:"provider,omitempty" json:"provider"`
}

var SessionModel = goose.NewModel[Session]("session")
