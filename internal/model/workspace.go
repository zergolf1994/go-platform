package model

import (
	"time"

	"github.com/zergolf1994/goose"
)

type Workspace struct {
	goose.BaseModel `bson:",inline"`
	CreatorID       string             `bson:"creatorId" json:"creatorId" goose:"required,index"`
	Status          string             `bson:"status" json:"status" goose:"default:pending"`
	Name            string             `bson:"name" json:"name" goose:"required"`
	Image           *string            `bson:"image,omitempty" json:"image"`
	Metadata        *WorkspaceMetadata `bson:"metadata,omitempty" json:"metadata"`
	Capacity        *WorkspaceCapacity `bson:"capacity,omitempty" json:"capacity"`
	Plan            *WorkspacePlan     `bson:"plan,omitempty" json:"plan"`
	Settings        *WorkspaceSettings `bson:"settings,omitempty" json:"settings"`
}

var WorkspaceModel = goose.NewModel[Workspace]("workspaces")

type WorkspaceMetadata struct {
	BillingID *string    `bson:"billingId,omitempty" json:"billingId,omitempty"`
	DeletedAt *time.Time `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	DeletedBy *string    `bson:"deletedBy,omitempty" json:"deletedBy,omitempty"`
}

type WorkspaceCapacity struct {
	Total      int64   `bson:"total" json:"total"`
	Used       int64   `bson:"used" json:"used"`
	Free       int64   `bson:"free" json:"free"`
	Percentage float64 `bson:"percentage" json:"percentage"`
}

type WorkspacePlan struct {
	PlanType            string     `bson:"planType" json:"planType"`
	StorageLimit        *int64     `bson:"storageLimit,omitempty" json:"storageLimit,omitempty"`
	PriceTotal          *float64   `bson:"priceTotal,omitempty" json:"priceTotal,omitempty"`
	AdsEnabled          bool       `bson:"adsEnabled" json:"adsEnabled"`
	ExpiresAt           *time.Time `bson:"expiresAt,omitempty" json:"expiresAt,omitempty"`
	DowngradeAt         *time.Time `bson:"downgradeAt,omitempty" json:"downgradeAt,omitempty"`
	PendingStorageLimit *int64     `bson:"pendingStorageLimit,omitempty" json:"pendingStorageLimit,omitempty"`
}

type WorkspaceSettings struct {
	RequestToJoin bool `bson:"requestToJoin" json:"requestToJoin"`
}
