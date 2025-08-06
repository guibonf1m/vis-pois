package models

type Product struct {
    Index        int    `json:"index"`
    Name         string `json:"name"`
    Description  string `json:"description"`
    Brand        string `json:"brand"`
    Category     string `json:"category"`
    Price        int    `json:"price"`
    Currency     string `json:"currency"`
    Stock        int    `json:"stock"`
    EAN          string `json:"ean"`
    Color        string `json:"color"`
    Size         string `json:"size"`
    Availability string `json:"availability"`
    InternalID   int    `json:"internal_id"`
}