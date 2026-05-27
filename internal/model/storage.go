package model

import (
	"time"

	"github.com/zergolf1994/goose"
)

type Storage struct {
	goose.BaseModel `bson:",inline"`
	Name            string           `bson:"name" json:"name" goose:"required,unique"`
	Enable          bool             `bson:"enable" json:"enable"`
	Type            string           `bson:"type" json:"type" goose:"default:local"`
	Status          string           `bson:"status" json:"status" goose:"default:offline"`
	Local           *LocalConfig     `bson:"local,omitempty" json:"local,omitempty"`
	S3              *S3Config        `bson:"s3,omitempty" json:"s3,omitempty"`
	PublicURL       *string          `bson:"publicUrl,omitempty" json:"publicUrl"`
	Accepts         []string         `bson:"accepts" json:"accepts"`
	HeartbeatAt     *time.Time       `bson:"heartbeatAt,omitempty" json:"heartbeatAt"`
	Capacity        *StorageCapacity `bson:"capacity,omitempty" json:"capacity"`
}

var StorageModel = goose.NewModel[Storage]("storages")

type LocalConfig struct {
	Host string     `bson:"host" json:"host"`
	Port int        `bson:"port" json:"port"`
	Path string     `bson:"path" json:"path"`
	SSH  *SSHConfig `bson:"ssh,omitempty" json:"ssh,omitempty"`
}

type SSHConfig struct {
	Username string `bson:"username" json:"username"`
	Password string `bson:"password" json:"password"`
	Port     int    `bson:"port" json:"port"`
}

type S3Config struct {
	Endpoint       string `bson:"endpoint" json:"endpoint"`
	Region         string `bson:"region" json:"region"`
	Bucket         string `bson:"bucket" json:"bucket"`
	Prefix         string `bson:"prefix" json:"prefix"`
	AccessKeyID    string `bson:"accessKeyId" json:"accessKeyId"`
	SecretAccessKey string `bson:"secretAccessKey" json:"secretAccessKey"`
	ForcePathStyle bool   `bson:"forcePathStyle" json:"forcePathStyle"`
}

type StorageCapacity struct {
	Total      int64   `bson:"total" json:"total"`
	Used       int64   `bson:"used" json:"used"`
	Free       int64   `bson:"free" json:"free"`
	Percentage float64 `bson:"percentage" json:"percentage"`
}
