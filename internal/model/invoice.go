package model

import (
	"time"

	"github.com/zergolf1994/goose"
)

type Invoice struct {
	goose.BaseModel    `bson:",inline"`
	WorkspaceID        string      `bson:"workspaceId" json:"workspaceId" goose:"required,index"`
	UserID             string      `bson:"userId" json:"userId" goose:"required,index"`
	Type               string      `bson:"type" json:"type" goose:"default:workspace_upgrade"`
	Status             string      `bson:"status" json:"status" goose:"default:pending"`
	PlanType           string      `bson:"planType" json:"planType" goose:"required"`
	Amount             float64     `bson:"amount" json:"amount"`
	Currency           string      `bson:"currency" json:"currency" goose:"default:USD"`
	Description        *string     `bson:"description,omitempty" json:"description"`
	PaidAt             *time.Time  `bson:"paidAt,omitempty" json:"paidAt"`
	Metadata           interface{} `bson:"metadata,omitempty" json:"metadata"`
	PaymentMethod      *string     `bson:"paymentMethod,omitempty" json:"paymentMethod"`
	PaymentProofURL    *string     `bson:"paymentProofUrl,omitempty" json:"paymentProofUrl"`
	PaymentDetails     interface{} `bson:"paymentDetails,omitempty" json:"paymentDetails"`
	PaymentSubmittedAt *time.Time  `bson:"paymentSubmittedAt,omitempty" json:"paymentSubmittedAt"`
}

var InvoiceModel = goose.NewModel[Invoice]("invoices")
