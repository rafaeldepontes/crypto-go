package model

import (
	"encoding/json"
	"strconv"
)

type BinanceTradeEvent struct {
	EventType          string `json:"e"`
	EventTime          int64  `json:"E"`
	Symbol             string `json:"s"`
	TradeID            int64  `json:"t"`
	Price              string `json:"p"`
	Quantity           string `json:"q"`
	TradeTime          int64  `json:"T"`
	IsBuyerMarketMaker bool   `json:"m"`
	Ignore             bool   `json:"M"`
}

type TradeEvent struct {
	Type      string  `json:"type"`
	Symbol    string  `json:"symbol"`
	Price     float64 `json:"price"`
	Quantity  float64 `json:"quantity"`
	TradeID   int64   `json:"trade_id"`
	EventTime int64   `json:"event_time"`
	TradeTime int64   `json:"trade_time"`
	IsMaker   bool    `json:"is_maker"`
}

func (b BinanceTradeEvent) ToTradeEvent() (string, error) {
	price, err := strconv.ParseFloat(b.Price, 64)
	if err != nil {
		return "TradeEvent{}", err
	}

	qty, err := strconv.ParseFloat(b.Quantity, 64)
	if err != nil {
		return "", err
	}

	trade := TradeEvent{
		Type:      b.EventType,
		Symbol:    b.Symbol,
		Price:     price,
		Quantity:  qty,
		TradeID:   b.TradeID,
		EventTime: b.EventTime,
		TradeTime: b.TradeTime,
		IsMaker:   b.IsBuyerMarketMaker,
	}

	t, _ := json.Marshal(trade)
	return string(t), nil
}
