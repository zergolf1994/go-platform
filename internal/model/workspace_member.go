package model

import "github.com/zergolf1994/goose"

type WorkspaceMember struct {
	goose.BaseModel `bson:",inline"`
	SpaceID         string  `bson:"spaceId" json:"spaceId" goose:"required,index"`
	UserID          string  `bson:"userId" json:"userId" goose:"required,index"`
	Role            string  `bson:"role" json:"role" goose:"default:viewer"`
	Status          string  `bson:"status" json:"status" goose:"default:pending"`
	InvitedBy       *string `bson:"invitedBy,omitempty" json:"invitedBy,omitempty" goose:"index"`
}

var WorkspaceMemberModel = goose.NewModel[WorkspaceMember]("workspace_members")
