package models

import (
	"encoding/json"
	"time"
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name         *string   `json:"name"`
	BaseCurrency string    `json:"baseCurrency"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type AssetType struct {
	Code            string          `json:"code"`
	DisplayName     string          `json:"displayName"`
	Category        string          `json:"category"`
	PricingProvider string          `json:"pricingProvider"`
	MetadataSchema  json.RawMessage `json:"metadataSchema,omitempty"`
}

type Asset struct {
	ID        string          `json:"id"`
	TypeCode  string          `json:"typeCode"`
	Symbol    string          `json:"symbol"`
	Name      string          `json:"name"`
	Currency  string          `json:"currency"`
	Metadata  json.RawMessage `json:"metadata,omitempty"`
	UserID    string          `json:"userId"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

type TxType string

const (
	TxTypeBUY        TxType = "BUY"
	TxTypeSELL       TxType = "SELL"
	TxTypeDIVIDEND   TxType = "DIVIDEND"
	TxTypeDEPOSIT    TxType = "DEPOSIT"
	TxTypeWITHDRAWAL TxType = "WITHDRAWAL"
)

type Transaction struct {
	ID         string    `json:"id"`
	AssetID    string    `json:"assetId"`
	TxType     TxType    `json:"txType"`
	Quantity   string    `json:"quantity"`
	Price      string    `json:"price"`
	Fee        string    `json:"fee"`
	Currency   string    `json:"currency"`
	ExecutedAt time.Time `json:"executedAt"`
	Notes      *string   `json:"notes,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}
