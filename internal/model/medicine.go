package model

import "time"

const DateLayout = "2006-01-02"

type Medicine struct {
	ID              int64
	Name            string
	Purpose         string
	ExpiryDate      time.Time
	StorageLocation string
	Quantity        int
	Notes           string
	IsNearExpiry    bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
