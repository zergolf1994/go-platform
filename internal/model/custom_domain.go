package model

import (
	"time"

	"github.com/zergolf1994/goose"
)

type CustomDomain struct {
	goose.BaseModel `bson:",inline"`
	Enable          bool          `bson:"enable" json:"enable"`
	Name            string        `bson:"name" json:"name" goose:"required,unique"`
	Status          string        `bson:"status" json:"status" goose:"default:pending,index"`
	CreatorID       *string       `bson:"creatorId,omitempty" json:"creatorId" goose:"index"`
	SpaceID         *string       `bson:"spaceId,omitempty" json:"spaceId"`
	DNS             *DomainDNS    `bson:"dns,omitempty" json:"dns"`
	Player          *PlayerConfig `bson:"player,omitempty" json:"player"`
	Ads             *DomainAds    `bson:"ads,omitempty" json:"ads"`
}

var CustomDomainModel = goose.NewModel[CustomDomain]("custom_domains")

type DomainDNS struct {
	RecordType        string     `bson:"recordType" json:"recordType"`
	Value             string     `bson:"value" json:"value"`
	TTL               int        `bson:"ttl" json:"ttl"`
	VerificationToken string     `bson:"verificationToken" json:"verificationToken"`
	LastVerified      *time.Time `bson:"lastVerified,omitempty" json:"lastVerified,omitempty"`
}

type PlayerConfig struct {
	Skin            string  `bson:"skin" json:"skin"`
	LogoImageURL    *string `bson:"logoImageUrl,omitempty" json:"logoImageUrl,omitempty"`
	LogoWebsiteURL  *string `bson:"logoWebsiteUrl,omitempty" json:"logoWebsiteUrl,omitempty"`
	LogoPosition    *string `bson:"logoPosition,omitempty" json:"logoPosition,omitempty"`
	PosterURL       *string `bson:"posterUrl,omitempty" json:"posterUrl,omitempty"`
	BaseColor       string  `bson:"baseColor" json:"baseColor"`
	DisplayTitle    bool    `bson:"displayTitle" json:"displayTitle"`
	AutoPlay        bool    `bson:"autoPlay" json:"autoPlay"`
	MuteSound       bool    `bson:"muteSound" json:"muteSound"`
	RepeatVideo     bool    `bson:"repeatVideo" json:"repeatVideo"`
	ContinuePlay    bool    `bson:"continuePlay" json:"continuePlay"`
	ContinuePlayArk bool    `bson:"continuePlayArk" json:"continuePlayArk"`
	Sharing         bool    `bson:"sharing" json:"sharing"`
	Captions        bool    `bson:"captions" json:"captions"`
	PlaybackRate    bool    `bson:"playbackRate" json:"playbackRate"`
	Keyboard        bool    `bson:"keyboard" json:"keyboard"`
	Download        bool    `bson:"download" json:"download"`
	PIP             bool    `bson:"pip" json:"pip"`
	ShowPreviewTime bool    `bson:"showPreviewTime" json:"showPreviewTime"`
	FastForward     bool    `bson:"fastForward" json:"fastForward"`
	Rewind          bool    `bson:"rewind" json:"rewind"`
	SeekStep        int     `bson:"seekStep" json:"seekStep"`
}

type DomainAds struct {
	Video  []string `bson:"video" json:"video"`
	Image  []string `bson:"image" json:"image"`
	Script []string `bson:"script" json:"script"`
}
