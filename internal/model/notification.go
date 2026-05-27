package model

import "github.com/zergolf1994/goose"

type Notification struct {
	goose.BaseModel `bson:",inline"`
	UserID          string      `bson:"userId" json:"userId" goose:"required,index"`
	Type            string      `bson:"type" json:"type" goose:"required"`
	Title           string      `bson:"title" json:"title" goose:"required"`
	Message         string      `bson:"message" json:"message"`
	Data            interface{} `bson:"data,omitempty" json:"data"`
	Read            bool        `bson:"read" json:"read"`
}

var NotificationModel = goose.NewModel[Notification]("user_notifications")
