package model

import (
	"time"

	"github.com/zergolf1994/goose"
)

type Verification struct {
	goose.BaseModel `bson:",inline"`
	Identifier      string    `bson:"identifier" json:"identifier" goose:"required"`
	Value           string    `bson:"value" json:"value" goose:"required"`
	ExpiresAt       time.Time `bson:"expiresAt" json:"expiresAt" goose:"required"`
}

var VerificationModel = goose.NewModel[Verification]("verification")
