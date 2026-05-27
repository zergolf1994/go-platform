package model

import "github.com/zergolf1994/goose"

type TwoFactor struct {
	goose.BaseModel `bson:",inline"`
	UserID          string `bson:"userId" json:"userId" goose:"required,unique"`
	Secret          string `bson:"secret" json:"-" goose:"required"`
	BackupCodes     string `bson:"backupCodes" json:"-" goose:"required"`
}

var TwoFactorModel = goose.NewModel[TwoFactor]("two_factor")
