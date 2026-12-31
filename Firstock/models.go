// Copyright (c) [2025] [Firstock]
// SPDX-License-Identifier: MIT
package Firstock

import (
	"encoding/json"
	"fmt"

	"github.com/gorilla/websocket"
)

// ------------------------------ Web socket models ------------------------------------------------
type ordercallBackFunc func(data map[string]string)
type positioncallBackFunc func(data map[string]interface{})
type subcribeFeedCallBack func(data SubscribeFeedModel) //replace with model
type optionGreeksCallBack func(data OptionGreeksModel)
type webSocketConnectionCallBack func(data *websocket.Conn)
type WebSocketModel struct {
	OrderData                   ordercallBackFunc
	PositonData                 positioncallBackFunc
	SubscribeFeedData           subcribeFeedCallBack
	SubscribeOptionGreeksData   optionGreeksCallBack
	WebSocketConection          webSocketConnectionCallBack
	SubscribeFeedTokens         []string
	SubscribeOptionGreeksTokens []string
}
type StringOrInt string

func (s *StringOrInt) UnmarshalJSON(data []byte) error {
	// Try as string first
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		*s = StringOrInt(str)
		return nil
	}

	// Try as int64
	var num int64
	if err := json.Unmarshal(data, &num); err == nil {
		*s = StringOrInt(fmt.Sprintf("%d", num))
		return nil
	}

	// Otherwise, invalid type
	return fmt.Errorf("StringOrInt: cannot unmarshal %s", string(data))
}

type SubscribeFeedModel struct {
	BestBuy                         []Best      `json:"best_buy"`
	BestSell                        []Best      `json:"best_sell"`
	CExchFeedTime                   string      `json:"c_exch_feed_time"`
	CExchSeg                        string      `json:"c_exch_seg"`
	CNetChangeIndicator             StringOrInt `json:"c_net_change_indicator"`
	CSymbol                         string      `json:"c_symbol"`
	IAverageTradePrice              int64       `json:"i_average_trade_price"`
	IBuyDepthSize                   int64       `json:"i_buy_depth_size"`
	IClosingPrice                   int64       `json:"i_closing_price"`
	ClosePrice                      int64       `json:"close_price"`
	IFeedTime                       int64       `json:"i_feed_time"`
	IHighPrice                      int64       `json:"i_high_price"`
	ILastTradeQuantity              int64       `json:"i_last_trade_quantity"`
	ILastTradeTime                  int64       `json:"i_last_trade_time"`
	ILastTradedPrice                int64       `json:"i_last_traded_price"`
	ILowPrice                       int64       `json:"i_low_price"`
	ILowerCircuitLimit              int64       `json:"i_lower_circuit_limit"`
	INetPriceChangeFromClosingPrice int64       `json:"i_net_price_change_from_closing_price"`
	IOpenPrice                      int64       `json:"i_open_price"`
	ISecondsSinceBoe                float64     `json:"i_seconds_since_boe"`
	ISellDepthSize                  int64       `json:"i_sell_depth_size"`
	ITotalOpenInterest              int64       `json:"i_total_open_interest"`
	IUpperCircuitLimit              int64       `json:"i_upper_circuit_limit"`
	IUsecs                          int64       `json:"i_usecs"`
	IYearlyHighPrice                int64       `json:"i_yearly_high_price"`
	IYearlyLowPrice                 int64       `json:"i_yearly_low_price"`
}

type Best struct {
	Price    int64 `json:"price"`
	Quantity int64 `json:"quantity"`
	Orders   int64 `json:"orders"`
}

type OptionGreeksModel struct {
	CExchSeg string `json:"c_exch_seg"`
	CSymbol  string `json:"c_symbol"`
	Gamma    int64  `json:"gamma"`
	Theta    int64  `json:"theta"`
	Delta    int64  `json:"delta"`
	Vega     int64  `json:"vega"`
	Rho      int64  `json:"rho"`
}

//--------------------------------------------- Developer API models -----------------------------------------------

// Models for Login
type LoginRequest struct {
	UserId     string `json:"userId"`
	Password   string `json:"password"`
	TOTP       string `json:"totp"`
	VendorCode string `json:"vendorCode"`
	APIKey     string `json:"apiKey"`
}

type Data struct {
	Actid      string `json:"actid"`
	UserName   string `json:"userName"`
	SUserToken string `json:"susertoken"`
	Email      string `json:"email"`
}

// Model for User Details
type UserDetailsRequest struct {
	UserId string `json:"userId"`
	JKey   string `json:"jkey"`
}

// Model for Logout
type LogoutRequest struct {
	UserId string `json:"userId"`
	JKey   string `json:"jkey"`
}

type LogoutResponse struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

// Models for Place Order
type PlaceOrderRequest struct {
	UserId             string `json:"userId"`
	Exchange           string `json:"exchange"`
	Retention          string `json:"retention"`
	Product            string `json:"product"`
	PriceType          string `json:"priceType"`
	TradingSymbol      string `json:"tradingSymbol"`
	TransactionType    string `json:"transactionType"`
	Price              string `json:"price"`
	TriggerPrice       string `json:"triggerPrice"`
	MktProtectionPrice string `json:"mkt_protection,omitempty"`
	Quantity           string `json:"quantity"`
	Remarks            string `json:"remarks"`
}

type PlaceOrderRequestBody struct {
	UserId             string `json:"userId"`
	JKey               string `json:"jkey"`
	Exchange           string `json:"exchange"`
	Retention          string `json:"retention"`
	Product            string `json:"product"`
	PriceType          string `json:"priceType"`
	TradingSymbol      string `json:"tradingSymbol"`
	TransactionType    string `json:"transactionType"`
	Price              string `json:"price"`
	TriggerPrice       string `json:"triggerPrice"`
	MktProtectionPrice string `json:"mkt_protection,omitempty"`
	Quantity           string `json:"quantity"`
	Remarks            string `json:"remarks"`
}

// Models for OrderMargin
type OrderMarginRequest struct {
	UserId          string `json:"userId"`
	Exchange        string `json:"exchange"`
	TransactionType string `json:"transactionType"`
	Product         string `json:"product"`
	TradingSymbol   string `json:"tradingSymbol"`
	Quantity        string `json:"quantity"`
	PriceType       string `json:"priceType"`
	Price           string `json:"price"`
}

type OrderMarginRequestBody struct {
	UserId          string `json:"userId"`
	JKey            string `json:"jkey"`
	Exchange        string `json:"exchange"`
	TransactionType string `json:"transactionType"`
	Product         string `json:"product"`
	TradingSymbol   string `json:"tradingSymbol"`
	Quantity        string `json:"quantity"`
	PriceType       string `json:"priceType"`
	Price           string `json:"price"`
}

// Models for Single Order History

type OrderRequest struct {
	UserId      string `json:"userId"`
	OrderNumber string `json:"orderNumber"`
}

type OrderRequestBody struct {
	UserId      string `json:"userId"`
	JKey        string `json:"jkey"`
	OrderNumber string `json:"orderNumber"`
}

// Model for Trade Book, RmsLimit
type BaseRequest struct {
	UserId string `json:"userId"`
	JKey   string `json:"jkey"`
}

// Models for Get Expiry

type GetInfoRequest struct {
	UserId        string `json:"userId"`
	Exchange      string `json:"exchange"`
	TradingSymbol string `json:"tradingSymbol"`
}

type GetInfoRequestBody struct {
	UserId        string `json:"userId"`
	JKey          string `json:"jkey"`
	Exchange      string `json:"exchange"`
	TradingSymbol string `json:"tradingSymbol"`
}

// Model for ModifyOrder
type ModifyOrderRequest struct {
	UserId         string `json:"userId"`
	OrderNumber    string `json:"orderNumber"`
	PriceType      string `json:"priceType"`
	TradingSymbol  string `json:"tradingSymbol"`
	Price          string `json:"price"`
	TriggerPrice   string `json:"triggerPrice"`
	Quantity       string `json:"quantity"`
	Product        string `json:"product"`
	Retention      string `json:"retention"`
	Mkt_protection string `json:"mkt_protection,omitempty"`
}

type ModifyOrderRequestBody struct {
	UserId         string `json:"userId"`
	JKey           string `json:"jkey"`
	OrderNumber    string `json:"orderNumber"`
	PriceType      string `json:"priceType"`
	TradingSymbol  string `json:"tradingSymbol"`
	Price          string `json:"price"`
	TriggerPrice   string `json:"triggerPrice"`
	Quantity       string `json:"quantity"`
	Product        string `json:"product"`
	Retention      string `json:"retention"`
	Mkt_protection string `json:"mkt_protection,omitempty"`
}

type BasketOrderParams struct {
	UserId string       `json:"userId"`
	Legs   []LegDetails `json:"legs,omitempty"`
}

type BasketOrderReqBody struct {
	UserId string       `json:"userId"`
	JKey   string       `json:"jkey"`
	Legs   []LegDetails `json:"legs,omitempty"`
}

type LegDetails struct {
	ExchangeSegment    string `json:"exchange"`
	Retention          string `json:"retention"`
	Product            string `json:"product"`
	PriceType          string `json:"priceType"`
	TradingSymbol      string `json:"tradingSymbol"`
	TransactionType    string `json:"transactionType"`
	GuiOrdId           string `json:"gui_order_id,omitempty"`
	Price              string `json:"price,omitempty"`
	TriggerPrice       string `json:"triggerPrice,omitempty"`
	Quantity           string `json:"quantity"`
	MktProtectionPrice string `json:"mkt_protection,omitempty"`
	Remarks            string `json:"remarks,omitempty"`
}

type BrokerageCalculatorRequest struct {
	UserId          string `json:"userId"`
	Exchange        string `json:"exchange"`
	TradingSymbol   string `json:"tradingSymbol"`
	TransactionType string `json:"transactionType"`
	Product         string `json:"Product"`
	Quantity        string `json:"quantity"`
	Price           string `json:"price"`
	StrikePrice     string `json:"strike_price"`
	InstName        string `json:"inst_name"`
	LotSize         string `json:"lot_size"`
}

type BrokerageCalculatorRequestBody struct {
	UserId          string `json:"userId"`
	JKey            string `json:"jkey"`
	Exchange        string `json:"exchange"`
	TradingSymbol   string `json:"tradingSymbol"`
	TransactionType string `json:"transactionType"`
	Product         string `json:"Product"`
	Quantity        string `json:"quantity"`
	Price           string `json:"price"`
	StrikePrice     string `json:"strike_price"`
	InstName        string `json:"inst_name"`
	LotSize         string `json:"lot_size"`
}

type BasketListParam struct {
	Exchange        string `json:"exchange"`
	TransactionType string `json:"transactionType"`
	Product         string `json:"product"`
	TradingSymbol   string `json:"tradingSymbol"`
	Quantity        string `json:"quantity"`
	PriceType       string `json:"priceType"`
	Price           string `json:"price"`
}

type BasketMarginRequest struct {
	UserId           string            `json:"userId"`
	Exchange         string            `json:"exchange"`
	TransactionType  string            `json:"transactionType"`
	Product          string            `json:"product"`
	TradingSymbol    string            `json:"tradingSymbol"`
	Quantity         string            `json:"quantity"`
	PriceType        string            `json:"priceType"`
	Price            string            `json:"price"`
	BasketListParams []BasketListParam `json:"BasketList_Params"`
}

type BasketMarginRequestBody struct {
	UserId           string            `json:"userId"`
	JKey             string            `json:"jKey"`
	Exchange         string            `json:"exchange"`
	TransactionType  string            `json:"transactionType"`
	Product          string            `json:"product"`
	TradingSymbol    string            `json:"tradingSymbol"`
	Quantity         string            `json:"quantity"`
	PriceType        string            `json:"priceType"`
	Price            string            `json:"price"`
	BasketListParams []BasketListParam `json:"BasketList_Params"`
}

type ProductConversionRequest struct {
	UserId          string `json:"userId"`
	TradingSymbol   string `json:"tradingSymbol"`
	Exchange        string `json:"exchange"`
	PreviousProduct string `json:"previousProduct"`
	Product         string `json:"product"`
	Quantity        string `json:"quantity"`
	MessageFlag     string `json:"message_flag"`
}

type ProductConversionRequestBody struct {
	UserId          string `json:"userId"`
	JKey            string `json:"jkey"`
	TradingSymbol   string `json:"tradingSymbol"`
	Exchange        string `json:"exchange"`
	PreviousProduct string `json:"previousProduct"`
	Product         string `json:"product"`
	Quantity        string `json:"quantity"`
}

type SearchScripsRequest struct {
	UserId string `json:"userId"`
	SText  string `json:"stext"`
}

type SearchScripsBody struct {
	UserId string `json:"userId"`
	JKey   string `json:"jkey"`
	SText  string `json:"stext"`
}

type OptionChainRequest struct {
	UserId      string `json:"userId"`
	Exchange    string `json:"exchange"`
	Symbol      string `json:"symbol"`
	Expiry      string `json:"expiry"`
	Count       string `json:"count"`
	StrikePrice string `json:"strikePrice"`
}

type OptionChainRequestBody struct {
	UserId      string `json:"userId"`
	JKey        string `json:"jkey"`
	Exchange    string `json:"exchange"`
	Symbol      string `json:"symbol"`
	Expiry      string `json:"expiry"`
	Count       string `json:"count"`
	StrikePrice string `json:"strikePrice"`
}

type PlaceAMORequest struct {
	UserId             string `json:"userId"`
	ExchangeSegment    string `json:"exchange"`
	OrdDuration        string `json:"retention"`
	CustomerFirm       string `json:"customer_firm,omitempty"`
	Product            string `json:"product"`
	OrderType          string `json:"priceType"`
	TrdSymbol          string `json:"tradingSymbol"`
	TransType          string `json:"transactionType"`
	GuiOrdId           string `json:"gui_order_id,omitempty"`
	Price              string `json:"price,omitempty"`
	TriggerPrice       string `json:"triggerPrice,omitempty"`
	Quantity           string `json:"quantity"`
	DiscQuantity       string `json:"dscqty,omitempty"`
	OrdRemarks         string `json:"remarks,omitempty"`
	OrdSrc             string `json:"ordersource,omitempty"`
	BookProfitPrice    string `json:"book_profit_price,omitempty"`
	BookLossPrice      string `json:"book_loss_price,omitempty"`
	TrailingPrice      string `json:"trailing_price,omitempty"`
	GuiOrgOrdId        string `json:"gui_org_order_id,omitempty"`
	AlgoName           string `json:"algo_name,omitempty"`
	MktProtectionPrice string `json:"mkt_protection,omitempty"`
	VendorCode         string `json:"vendor_code,omitempty"`
	AlgoId             string `json:"algo_id,omitempty"`
	AlgoCategory       string `json:"algo_category,omitempty"`
	ExternalRemarks    string `json:"handlinst,omitempty"`
	Channel            string `json:"channel,omitempty"`
	UserAgent          string `json:"usr_agent,omitempty"`
	AppInstallId       string `json:"app_inst_id,omitempty"`
	IpAddr             string `json:"ip_address,omitempty"`
	AuctionNumber      string `json:"auction_number,omitempty"`
}

type PlaceAMORequestBody struct {
	UserId             string `json:"userId"`
	JKey               string `json:"jkey"`
	ExchangeSegment    string `json:"exchange"`
	OrdDuration        string `json:"retention"`
	CustomerFirm       string `json:"customer_firm,omitempty"`
	Product            string `json:"product"`
	OrderType          string `json:"priceType"`
	TrdSymbol          string `json:"tradingSymbol"`
	TransType          string `json:"transactionType"`
	GuiOrdId           string `json:"gui_order_id,omitempty"`
	Price              string `json:"price,omitempty"`
	TriggerPrice       string `json:"triggerPrice,omitempty"`
	Quantity           string `json:"quantity"`
	DiscQuantity       string `json:"dscqty,omitempty"`
	OrdRemarks         string `json:"remarks,omitempty"`
	OrdSrc             string `json:"ordersource,omitempty"`
	BookProfitPrice    string `json:"book_profit_price,omitempty"`
	BookLossPrice      string `json:"book_loss_price,omitempty"`
	TrailingPrice      string `json:"trailing_price,omitempty"`
	GuiOrgOrdId        string `json:"gui_org_order_id,omitempty"`
	AlgoName           string `json:"algo_name,omitempty"`
	MktProtectionPrice string `json:"mkt_protection,omitempty"`
	VendorCode         string `json:"vendor_code,omitempty"`
	AlgoId             string `json:"algo_id,omitempty"`
	AlgoCategory       string `json:"algo_category,omitempty"`
	ExternalRemarks    string `json:"handlinst,omitempty"`
	Channel            string `json:"channel,omitempty"`
	UserAgent          string `json:"usr_agent,omitempty"`
	AppInstallId       string `json:"app_inst_id,omitempty"`
	IpAddr             string `json:"ip_address,omitempty"`
	AuctionNumber      string `json:"auction_number,omitempty"`
}

type ModifyAMORequest struct {
	UserId             string `json:"userId"`
	NorenOrdNum        string `json:"orderNumber"`
	OrdDuration        string `json:"retention,omitempty"`
	OrderType          string `json:"priceType"`
	GuiOrdId           string `json:"gui_order_id,omitempty"`
	GuiOrgOrdId        string `json:"gui_org_order_id,omitempty"`
	Token              string `json:"tradingSymbol,omitempty"`
	Price              string `json:"price,omitempty"`
	TriggerPrice       string `json:"triggerPrice,omitempty"`
	Quantity           string `json:"quantity,omitempty"`
	DiscQuantity       string `json:"dscqty,omitempty"`
	MktProtectionPrice string `json:"mkt_protection,omitempty"`
	OrdSrc             string `json:"ordersource,omitempty"`
	Product            string `json:"product,omitempty"`
	ExternalRemarks    string `json:"handlinst,omitempty"`
	BookProfitPrice    string `json:"book_profit_price,omitempty"`
	BookLossPrice      string `json:"book_loss_price,omitempty"`
	TrailingPrice      string `json:"trailing_price,omitempty"`
	Channel            string `json:"channel,omitempty"`
	UserAgent          string `json:"usr_agent,omitempty"`
	AppInstallId       string `json:"app_inst_id,omitempty"`
	IpAddr             string `json:"ip_address,omitempty"`
}

type ModifyAMORequestBody struct {
	UserId             string `json:"userId"`
	JKey               string `json:"jkey"`
	NorenOrdNum        string `json:"orderNumber"`
	OrdDuration        string `json:"retention,omitempty"`
	OrderType          string `json:"priceType"`
	GuiOrdId           string `json:"gui_order_id,omitempty"`
	GuiOrgOrdId        string `json:"gui_org_order_id,omitempty"`
	Token              string `json:"tradingSymbol,omitempty"`
	Price              string `json:"price,omitempty"`
	TriggerPrice       string `json:"triggerPrice,omitempty"`
	Quantity           string `json:"quantity,omitempty"`
	DiscQuantity       string `json:"dscqty,omitempty"`
	MktProtectionPrice string `json:"mkt_protection,omitempty"`
	OrdSrc             string `json:"ordersource,omitempty"`
	Product            string `json:"product,omitempty"`
	ExternalRemarks    string `json:"handlinst,omitempty"`
	BookProfitPrice    string `json:"book_profit_price,omitempty"`
	BookLossPrice      string `json:"book_loss_price,omitempty"`
	TrailingPrice      string `json:"trailing_price,omitempty"`
	Channel            string `json:"channel,omitempty"`
	UserAgent          string `json:"usr_agent,omitempty"`
	AppInstallId       string `json:"app_inst_id,omitempty"`
	IpAddr             string `json:"ip_address,omitempty"`
}

type MultiQuoteData struct {
	Exchange      string `json:"exchange"`
	TradingSymbol string `json:"tradingSymbol"`
}

type GetMultiQuotesRequest struct {
	UserId string           `json:"userId"`
	Data   []MultiQuoteData `json:"data"`
}

type GetMultiQuotesRequestBody struct {
	UserId string           `json:"userId"`
	JKey   string           `json:"jkey"`
	Data   []MultiQuoteData `json:"data"`
}

type TimePriceSeriesIntervalRequest struct {
	UserId        string `json:"userId"`
	Exchange      string `json:"exchange"`
	Interval      string `json:"interval"`
	TradingSymbol string `json:"tradingSymbol"`
	StartTime     string `json:"startTime"`
	EndTime       string `json:"endTime"`
}

type TimePriceSeriesIntervalRequestBody struct {
	UserId        string `json:"userId"`
	JKey          string `json:"jkey"`
	Exchange      string `json:"exchange"`
	Interval      string `json:"interval"`
	TradingSymbol string `json:"tradingSymbol"`
	StartTime     string `json:"startTime"`
	EndTime       string `json:"endTime"`
}

// Error Response model
type ErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrorResponseModel struct {
	Code   string      `json:"code"`
	Error  ErrorDetail `json:"error"`
	Name   string      `json:"name"`
	Status string      `json:"status"`
}

type Error struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Code    string `json:"code"`
	Error   any    `json:"error"`
}

//--------------------------------------------------Response Structure-----------------------------------------------

// --------------------------------------------------Login Response---------------------------------------------------
type LoginResponse struct {
	Status  string `json:"status"`
	Data    Data   `json:"data"`
	Message string `json:"message"`
}

//--------------------------------------------------User Details Response--------------------------------------------

type UserDetailsResponse struct {
	Status string          `json:"status"`
	Data   UserDetailsData `json:"data"`
}

type UserDetailsData struct {
	Actid       string   `json:"actid"`
	Email       string   `json:"email"`
	Exchange    []string `json:"exchange"`
	Orarr       []string `json:"orarr"`
	RequestTime string   `json:"requestTime"`
	Uprev       string   `json:"uprev"`
	UserName    string   `json:"userName"`
}

// -------------------------------------------------- Oco Order --------------------------------------------
type OcoOrderResponse struct {
	Status  string            `json:"status"`
	Message string            `json:"message"`
	Data    PlaceOcoOrderData `json:"data"`
}

type PlaceOcoOrderData struct {
	OCOID  string `json:"OCOid"`
	Status string `json:"Status"`
}

type ModifyOcoOrderRequest struct {
	UserID          string         `json:"userId"`
	OCOID           string         `json:"OCOid"`
	Exchange        string         `json:"exchange"`
	TradingSymbol   string         `json:"tradingSymbol"`
	OrderParamsLeg1 OrderParamsLeg `json:"OrderParamsLeg1"`
	OrderParamsLeg2 OrderParamsLeg `json:"OrderParamsLeg2"`
}

type ModifyOcoOrderRequestBody struct {
	UserID          string         `json:"userId"`
	JKey            string         `json:"jkey"`
	OCOID           string         `json:"OCOid"`
	Exchange        string         `json:"exchange"`
	TradingSymbol   string         `json:"tradingSymbol"`
	OrderParamsLeg1 OrderParamsLeg `json:"OrderParamsLeg1"`
	OrderParamsLeg2 OrderParamsLeg `json:"OrderParamsLeg2"`
}

type OrderParamsLeg struct {
	TransactionType string  `json:"transactionType"`
	PriceType       string  `json:"priceType"`
	Product         string  `json:"product"`
	Retention       string  `json:"retention"`
	TriggerPrice    string  `json:"triggerPrice"`
	Quantity        string  `json:"quantity"`
	Price           *string `json:"price,omitempty"`
	TargetPrice     *string `json:"targetPrice,omitempty"`
}

type CancelOcoOrderRequest struct {
	UserID string `json:"userId"`
	OCOID  string `json:"OCOid"`
}

type CancelOcoOrderRequestBody struct {
	UserID string `json:"userId"`
	JKey   string `json:"jkey"`
	OCOID  string `json:"OCOid"`
}

//--------------------------------------------------Place Order Response--------------------------------------------

type PlaceOrderResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Data    PlaceOrderData `json:"data"`
}

type PlaceOrderData struct {
	OrderNumber string `json:"orderNumber"`
	RequestTime string `json:"requestTime"`
}

//--------------------------------------------------Order Margin Response--------------------------------------------

type OrderMarginResponse struct {
	Status  string          `json:"status"`
	Message string          `json:"message"`
	Data    OrderMarginData `json:"data"`
}

type OrderMarginData struct {
	AvailableMargin  string `json:"availableMargin"`
	Cash             string `json:"cash"`
	MarginOnNewOrder string `json:"marginOnNewOrder"`
	Remarks          string `json:"remarks"`
	RequestTime      string `json:"requestTime"`
}

//--------------------------------------------------Single Order History Response--------------------------------------------

type SingleOrderHistoryModel struct {
	AveragePrice     string `json:"averagePrice"`
	Exchange         string `json:"exchange"`
	ExchangeOrderNum string `json:"exchangeOrderNum"`
	ExchangeTime     string `json:"exchangeTime"`
	FillShares       string `json:"fillShares"`
	OrderNumber      string `json:"orderNumber"`
	OrderTime        string `json:"orderTime"`
	Price            string `json:"price"`
	PriceType        string `json:"priceType"`
	Product          string `json:"product"`
	Quantity         string `json:"quantity"`
	RejectReason     string `json:"rejectReason"`
	Remarks          string `json:"remarks"`
	ReportType       string `json:"reportType"`
	Retention        string `json:"retention"`
	Status           string `json:"status"`
	TickSize         string `json:"tickSize"`
	Token            string `json:"token"`
	TradingSymbol    string `json:"tradingSymbol"`
	TransactionType  string `json:"transactionType"`
	UserID           string `json:"userId"`
}

type SingleOrderHistoryResponse struct {
	Status  string                    `json:"status"`
	Message string                    `json:"message"`
	Data    []SingleOrderHistoryModel `json:"data"`
}

//--------------------------------------------------Cancel Order Response--------------------------------------------

type CancelOrderResponse struct {
	Status  string                  `json:"status"`
	Message string                  `json:"message"`
	Data    CancelOrderResponseData `json:"data"`
}

type CancelOrderResponseData struct {
	OrderNumber string `json:"orderNumber"`
	RejReason   string `json:"rejreason"`
	RequestTime string `json:"requestTime"`
}

//--------------------------------------------------Modify Order Response--------------------------------------------

type ModifyOrderResponse struct {
	Status  string                  `json:"status"`
	Message string                  `json:"message"`
	Data    ModifyOrderResponseData `json:"data"`
}

type ModifyOrderResponseData struct {
	OrderNumber string `json:"orderNumber"`
	RejReason   string `json:"rejreason"`
	RequestTime string `json:"requestTime"`
}

//--------------------------------------------------Trade Book Response--------------------------------------------

type TradeBookResponse struct {
	Status  string           `json:"status"`
	Message string           `json:"message"`
	Data    []TradeBookEntry `json:"data"`
}

type TradeBookEntry struct {
	Exchange           string `json:"exchange"`
	ExchangeUpdateTime string `json:"exchangeUpdateTime"`
	ExchOrdID          string `json:"exchordid"`
	FillID             string `json:"fillId"`
	FillPrice          string `json:"fillPrice"`
	FillQuantity       string `json:"fillQuantity"`
	FillTime           string `json:"fillTime"`
	FillShares         string `json:"fillshares"`
	LotSize            string `json:"lotSize"`
	OrderNumber        string `json:"orderNumber"`
	OrderTime          string `json:"orderTime"`
	PriceFactor        string `json:"priceFactor"`
	PricePrecision     string `json:"pricePrecision"`
	PriceType          string `json:"priceType"`
	Product            string `json:"product"`
	Quantity           string `json:"quantity"`
	Retention          string `json:"retention"`
	TickSize           string `json:"tickSize"`
	Token              string `json:"token"`
	TradingSymbol      string `json:"tradingSymbol"`
	TransactionType    string `json:"transactionType"`
	UserID             string `json:"userId"`
}

//--------------------------------------------------RMS Limit Response--------------------------------------------

type RmsLimitResponse struct {
	Status  string       `json:"status"`
	Message string       `json:"message"`
	Data    RmsLimitData `json:"data"`
}

type RmsLimitData struct {
	BrkCollAmt  string `json:"brkcollamt"`
	Cash        string `json:"cash"`
	Collateral  string `json:"collateral"`
	Expo        string `json:"expo"`
	MarginUsed  string `json:"marginused"`
	PayIn       string `json:"payin"`
	PeakMar     string `json:"peak_mar"`
	Premium     string `json:"premium"`
	RequestTime string `json:"requestTime"`
	Span        string `json:"span"`
}

//--------------------------------------------------Position Book Response--------------------------------------------

type PositionBookResponse struct {
	Status  string             `json:"status"`
	Message string             `json:"message"`
	Data    []PositionBookData `json:"data"`
}

type PositionBookData struct {
	RealizedPNL         string `json:"RealizedPNL"`
	DayBuyAmount        string `json:"dayBuyAmount"`
	DayBuyAveragePrice  string `json:"dayBuyAveragePrice"`
	DayBuyQuantity      string `json:"dayBuyQuantity"`
	DaySellAveragePrice string `json:"daySellAveragePrice"`
	DaySellQuantity     string `json:"daySellQuantity"`
	Exchange            string `json:"exchange"`
	LotSize             string `json:"lotSize"`
	NetAveragePrice     string `json:"netAveragePrice"`
	NetQuantity         string `json:"netQuantity"`
	NetUploadPrice      string `json:"netUploadPrice"`
	Product             string `json:"product"`
	TickSize            string `json:"tickSize"`
	Token               string `json:"token"`
	TotalMTM            string `json:"totalMTM"`
	TotalPNL            string `json:"totalPNL"`
	TradingSymbol       string `json:"tradingSymbol"`
	UploadPrice         string `json:"uploadPrice"`
	UserID              string `json:"userId"`
}

//--------------------------------------------------Holdings Response--------------------------------------------

type HoldingsResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Data    []HoldingEntry `json:"data"`
}

type HoldingEntry struct {
	Exchange      string `json:"exchange"`
	TradingSymbol string `json:"tradingSymbol"`
}

// -------------------------------------------------------Holdings Details Response--------------------------------------

type HoldingsDetailsResponse struct {
	Status  string    `json:"status"`
	Message string    `json:"message"`
	Data    []Holding `json:"data"`
}

type Holding struct {
	ExchangeTradingSymbol []ExchangeTradingSymbolDetails `json:"exchangeTradingSymbol"`
	SellAmount            string                         `json:"sellAmount"`
	HoldQuantity          string                         `json:"holdQuantity"`
	UploadPrice           string                         `json:"uploadPrice"`
	BTSTQuantity          string                         `json:"BTSTQuantity"`
	UsedQuantity          string                         `json:"usedQuantity"`
	TradeQuantity         string                         `json:"tradeQuantity"`
}

type ExchangeTradingSymbolDetails struct {
	Exchange       string `json:"exchange"`
	Token          string `json:"token"`
	TradingSymbol  string `json:"tradingSymbol"`
	PricePrecision string `json:"pricePrecision"`
	TickSize       string `json:"tickSize"`
	LotSize        string `json:"lotSize"`
}

// -------------------------------------------------------Order Book Response--------------------------------------
type OrderBookResponse struct {
	Status  string           `json:"status"`
	Message string           `json:"message"`
	Data    []OrderBookEntry `json:"data"`
}

type OrderBookEntry struct {
	AveragePrice    string `json:"averagePrice"`
	Exchange        string `json:"exchange"`
	FillShares      string `json:"fillShares"`
	LotSize         string `json:"lotSize"`
	OrderNumber     string `json:"orderNumber"`
	OrderTime       string `json:"orderTime"`
	Price           string `json:"price"`
	PriceType       string `json:"priceType"`
	Product         string `json:"product"`
	Quantity        string `json:"quantity"`
	RejectReason    string `json:"rejectReason"`
	Remarks         string `json:"remarks"`
	Retention       string `json:"retention"`
	Status          string `json:"status"`
	TickSize        string `json:"tickSize"`
	Token           string `json:"token"`
	TradingSymbol   string `json:"tradingSymbol"`
	TransactionType string `json:"transactionType"`
	UserID          string `json:"userId"`
}

// ------------------------------------------------Get Expiry Response----------------------------------------
type GetExpiryResponse struct {
	Status  string     `json:"status"`
	Message string     `json:"message"`
	Data    ExpiryData `json:"data"`
}

type ExpiryData struct {
	ExpiryDates []string `json:"expiryDates"`
}

// ------------------------------------------------Brokerage Calculator Response----------------------------------------

type BrokerageCalculatorResponse struct {
	Status  string                  `json:"status"`
	Message string                  `json:"message"`
	Data    BrokerageCalculatorData `json:"data"`
}

type BrokerageCalculatorData struct {
	Brokerage      string `json:"brokerage"`
	ExchangeCharge string `json:"exchange_charge"`
	GST            string `json:"gst"`
	Remarks        string `json:"remarks"`
	SebiCharge     string `json:"sebi_charge"`
	StampDuty      string `json:"stamp_duty"`
}

// ------------------------------------------------Basket Margin Response----------------------------------------
type BasketMarginResponse struct {
	Status  string                   `json:"status"`
	Message string                   `json:"message"`
	Data    BasketMarginResponseData `json:"data"`
}

type BasketMarginResponseData struct {
	BasketMargin     []string `json:"BasketMargin"`
	MarginOnNewOrder string   `json:"MarginOnNewOrder"`
	PreviousMargin   string   `json:"PreviousMargin"`
	Remarks          string   `json:"Remarks"`
	TradedMargin     string   `json:"TradedMargin"`
	RequestTime      string   `json:"requestTime"`
}

// -----------------------------------------------------------------------Get Security Info Response----------------------------------------
type GetSecurityInfoResponse struct {
	Status  string           `json:"status"`
	Message string           `json:"message"`
	Data    SecurityInfoData `json:"data"`
}

type SecurityInfoData struct {
	Exchange       string `json:"exchange"`
	InstrumentName string `json:"instrumentName"`
	LotSize        string `json:"lotSize"`
	Mult           string `json:"mult"`
	PriceFactor    string `json:"priceFactor"`
	PricePrecision string `json:"pricePrecision"`
	Segment        string `json:"segment"`
	SymbolName     string `json:"symbolName"`
	TickSize       string `json:"tickSize"`
	Token          string `json:"token"`
	TradingSymbol  string `json:"tradingSymbol"`
}

// --------------------------------------------------------- Product conversion response -----------------------------------------
type ProductConversionResponse struct {
	Status  string                `json:"status"`
	Message string                `json:"message"`
	Data    ProductConversionData `json:"data"`
}

type ProductConversionData struct {
	Status      string `json:"Status"`
	RequestTime string `json:"requestTime"`
}

// --------------------------------------------------------- Get Quote Response -----------------------------------------
type GetQuoteResponse struct {
	Status  string    `json:"status"`
	Message string    `json:"message"`
	Data    QuoteData `json:"data"`
}

type QuoteData struct {
	VWAP              string `json:"VWAP"`
	BestBuyOrder1     string `json:"bestBuyOrder1"`
	BestBuyOrder2     string `json:"bestBuyOrder2"`
	BestBuyOrder3     string `json:"bestBuyOrder3"`
	BestBuyOrder4     string `json:"bestBuyOrder4"`
	BestBuyOrder5     string `json:"bestBuyOrder5"`
	BestBuyPrice1     string `json:"bestBuyPrice1"`
	BestBuyPrice2     string `json:"bestBuyPrice2"`
	BestBuyPrice3     string `json:"bestBuyPrice3"`
	BestBuyPrice4     string `json:"bestBuyPrice4"`
	BestBuyPrice5     string `json:"bestBuyPrice5"`
	BestBuyQuantity1  string `json:"bestBuyQuantity1"`
	BestBuyQuantity2  string `json:"bestBuyQuantity2"`
	BestBuyQuantity3  string `json:"bestBuyQuantity3"`
	BestBuyQuantity4  string `json:"bestBuyQuantity4"`
	BestBuyQuantity5  string `json:"bestBuyQuantity5"`
	BestSellOrder1    string `json:"bestSellOrder1"`
	BestSellOrder2    string `json:"bestSellOrder2"`
	BestSellOrder3    string `json:"bestSellOrder3"`
	BestSellOrder4    string `json:"bestSellOrder4"`
	BestSellOrder5    string `json:"bestSellOrder5"`
	BestSellPrice1    string `json:"bestSellPrice1"`
	BestSellPrice2    string `json:"bestSellPrice2"`
	BestSellPrice3    string `json:"bestSellPrice3"`
	BestSellPrice4    string `json:"bestSellPrice4"`
	BestSellPrice5    string `json:"bestSellPrice5"`
	BestSellQuantity1 string `json:"bestSellQuantity1"`
	BestSellQuantity2 string `json:"bestSellQuantity2"`
	BestSellQuantity3 string `json:"bestSellQuantity3"`
	BestSellQuantity4 string `json:"bestSellQuantity4"`
	BestSellQuantity5 string `json:"bestSellQuantity5"`
	CompanyName       string `json:"companyName"`
	DayClosePrice     string `json:"dayClosePrice"`
	DayHighPrice      string `json:"dayHighPrice"`
	DayLowPrice       string `json:"dayLowPrice"`
	DayOpenPrice      string `json:"dayOpenPrice"`
	Exchange          string `json:"exchange"`
	ISIN              string `json:"isin"`
	LastTradedPrice   string `json:"lastTradedPrice"`
	LotSize           string `json:"lotSize"`
	Multipler         string `json:"multipler"`
	OpenInterest      string `json:"openInterest"`
	PriceFactor       string `json:"priceFactor"`
	PricePrecision    string `json:"pricePrecision"`
	RequestTime       string `json:"requestTime"`
	Segment           string `json:"segment"`
	SymbolName        string `json:"symbolName"`
	TickSize          string `json:"tickSize"`
	Token             string `json:"token"`
	TotalBuyQuantity  string `json:"totalBuyQuantity"`
	TotalSellQuantity string `json:"totalSellQuantity"`
	TradingSymbol     string `json:"tradingSymbol"`
}

// ------------------------------------------------------------ Get Quote Ltp Response ----------------------------------------------------
type GetQuoteLtpResponse struct {
	Status  string       `json:"status"`
	Message string       `json:"message"`
	Data    QuoteLtpData `json:"data"`
}

type QuoteLtpData struct {
	CompanyName     string `json:"companyName"`
	Exchange        string `json:"exchange"`
	LastTradedPrice string `json:"lastTradedPrice"`
	RequestTime     string `json:"requestTime"`
	Token           string `json:"token"`
}

// ----------------------------------------------------------- Get Multi Quotes Response ----------------------------------------------------
type GetMultiQuotesResponse struct {
	Status  string            `json:"status"`
	Message string            `json:"message"`
	Data    []MultiQuoteEntry `json:"data"`
}

type MultiQuoteEntry struct {
	// Common fields
	CompanyName   string `json:"companyName"`
	Exchange      string `json:"exchange"`
	Identifier    string `json:"identifier"`
	RequestTime   string `json:"requestTime"`
	TradingSymbol string `json:"tradingSymbol"`
	Status        string `json:"status,omitempty"` // only present in error case
	Error         string `json:"error,omitempty"`  // only present in error case

	// Optional quote fields (present only in success case)
	VWAP              string `json:"VWAP,omitempty"`
	BestBuyOrder1     string `json:"bestBuyOrder1,omitempty"`
	BestBuyOrder2     string `json:"bestBuyOrder2,omitempty"`
	BestBuyOrder3     string `json:"bestBuyOrder3,omitempty"`
	BestBuyOrder4     string `json:"bestBuyOrder4,omitempty"`
	BestBuyOrder5     string `json:"bestBuyOrder5,omitempty"`
	BestBuyPrice1     string `json:"bestBuyPrice1,omitempty"`
	BestBuyPrice2     string `json:"bestBuyPrice2,omitempty"`
	BestBuyPrice3     string `json:"bestBuyPrice3,omitempty"`
	BestBuyPrice4     string `json:"bestBuyPrice4,omitempty"`
	BestBuyPrice5     string `json:"bestBuyPrice5,omitempty"`
	BestBuyQuantity1  string `json:"bestBuyQuantity1,omitempty"`
	BestBuyQuantity2  string `json:"bestBuyQuantity2,omitempty"`
	BestBuyQuantity3  string `json:"bestBuyQuantity3,omitempty"`
	BestBuyQuantity4  string `json:"bestBuyQuantity4,omitempty"`
	BestBuyQuantity5  string `json:"bestBuyQuantity5,omitempty"`
	BestSellOrder1    string `json:"bestSellOrder1,omitempty"`
	BestSellOrder2    string `json:"bestSellOrder2,omitempty"`
	BestSellOrder3    string `json:"bestSellOrder3,omitempty"`
	BestSellOrder4    string `json:"bestSellOrder4,omitempty"`
	BestSellOrder5    string `json:"bestSellOrder5,omitempty"`
	BestSellPrice1    string `json:"bestSellPrice1,omitempty"`
	BestSellPrice2    string `json:"bestSellPrice2,omitempty"`
	BestSellPrice3    string `json:"bestSellPrice3,omitempty"`
	BestSellPrice4    string `json:"bestSellPrice4,omitempty"`
	BestSellPrice5    string `json:"bestSellPrice5,omitempty"`
	BestSellQuantity1 string `json:"bestSellQuantity1,omitempty"`
	BestSellQuantity2 string `json:"bestSellQuantity2,omitempty"`
	BestSellQuantity3 string `json:"bestSellQuantity3,omitempty"`
	BestSellQuantity4 string `json:"bestSellQuantity4,omitempty"`
	BestSellQuantity5 string `json:"bestSellQuantity5,omitempty"`
	DayClosePrice     string `json:"dayClosePrice,omitempty"`
	DayHighPrice      string `json:"dayHighPrice,omitempty"`
	DayLowPrice       string `json:"dayLowPrice,omitempty"`
	DayOpenPrice      string `json:"dayOpenPrice,omitempty"`
	InstrumentName    string `json:"instrumentName,omitempty"`
	LastTradedPrice   string `json:"lastTradedPrice,omitempty"`
	LotSize           string `json:"lotSize,omitempty"`
	Multipler         string `json:"multipler,omitempty"`
	OpenInterest      string `json:"openInterest,omitempty"`
	PriceFactor       string `json:"priceFactor,omitempty"`
	PricePrecision    string `json:"pricePrecision,omitempty"`
	Segment           string `json:"segment,omitempty"`
	SymbolName        string `json:"symbolName,omitempty"`
	TickSize          string `json:"tickSize,omitempty"`
	Token             string `json:"token,omitempty"`
	TotalBuyQuantity  string `json:"totalBuyQuantity,omitempty"`
	TotalSellQuantity string `json:"totalSellQuantity,omitempty"`
}

// -------------------------------------------------------------- Index List Response ----------------------------------------------------
type IndexListResponse struct {
	Status  string       `json:"status"`
	Message string       `json:"message"`
	Data    []IndexEntry `json:"data"`
}

type IndexEntry struct {
	Exchange      string `json:"exchange"`
	Token         string `json:"token"`
	TradingSymbol string `json:"tradingSymbol"`
	Symbol        string `json:"symbol"`
	IndexName     string `json:"idxname"`
}

// ------------------------------------------------------ Get Multi Quotes Ltp Response---------------------------------------------------
type GetMultiQuotesLtpResponse struct {
	Status  string               `json:"status"`
	Message string               `json:"message"`
	Data    []MultiQuoteLtpEntry `json:"data"`
}

type MultiQuoteLtpEntry struct {
	CompanyName     string `json:"companyName"`
	Exchange        string `json:"exchange"`
	Identifier      string `json:"identifier"`
	LastTradedPrice string `json:"lastTradedPrice"`
	RequestTime     string `json:"requestTime"`
	Token           string `json:"token,omitempty"`
	TradingSymbol   string `json:"tradingSymbol"`
	Status          string `json:"status,omitempty"` // "error" if failed
	Error           string `json:"error,omitempty"`  // error message if any
}

// ------------------------------------------------------ Search Scrips Response---------------------------------------------------

type SearchScripsResponse struct {
	Status  string            `json:"status"`
	Message string            `json:"message"`
	Data    []SearchScripItem `json:"data"`
}

type SearchScripItem struct {
	Token              string `json:"token"`
	Exchange           string `json:"exchange"`
	CompanyName        string `json:"companyName"`
	RepresentationName string `json:"representationName"`
	InstrumentName     string `json:"instrumentName"`
	TradingSymbol      string `json:"tradingSymbol"`
}

//--------------------------------------------------------- Option Chain Response---------------------------------------------------

type OptionChainResponse struct {
	Status  string             `json:"status"`
	Message string             `json:"message"`
	Data    []OptionChainEntry `json:"data"`
}

type OptionChainEntry struct {
	Exchange        string `json:"exchange"`
	LastTradedPrice string `json:"lastTradedPrice"`
	LotSize         string `json:"lotSize"`
	OptionType      string `json:"optionType"`
	ParentToken     string `json:"parentToken"`
	PricePrecision  string `json:"pricePrecision"`
	StrikePrice     string `json:"strikePrice"`
	TickSize        string `json:"tickSize"`
	Token           string `json:"token"`
	TradingSymbol   string `json:"tradingSymbol"`
}

//-------------------------------------------------------- Time Price Series Regular Interval Response---------------------------------------------------

type TimePriceSeriesRegularIntervalResponse struct {
	Status  string                 `json:"status"`
	Message string                 `json:"message"`
	Data    []TimePriceSeriesEntry `json:"data"`
}

type TimePriceSeriesEntry struct {
	Time      string  `json:"time"`
	EpochTime int64   `json:"epochTime"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    int     `json:"volume"`
	OI        int     `json:"oi"`
}

//-------------------------------------------------------- Time Price Series Day Interval Response---------------------------------------------------

type TimePriceSeriesDayIntervalResponse struct {
	Status  string                   `json:"status"`
	Message string                   `json:"message"`
	Data    []TimePriceSeriesDayData `json:"data"`
}

type TimePriceSeriesDayData struct {
	Time      string  `json:"time"`
	EpochTime int64   `json:"epochTime"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    int     `json:"volume"`
	OI        int     `json:"oi"`
}

//---------------------------------------------------- Option Chain Greeks -------------------------------------------------------------------------

type OptionChainGreeksRequest struct {
	UserId      string `json:"userId"`
	Exchange    string `json:"exchange"`
	Symbol      string `json:"symbol"`
	Expiry      string `json:"expiry"`
	Count       string `json:"count"`
	StrikePrice string `json:"strikePrice"`
}

type OptionChainGreeksRequestBody struct {
	UserId      string `json:"userId"`
	JKey        string `json:"jkey"`
	Exchange    string `json:"exchange"`
	Symbol      string `json:"symbol"`
	Expiry      string `json:"expiry"`
	Count       string `json:"count"`
	StrikePrice string `json:"strikePrice"`
}

//--------------------------------------------------------- Option Chain Greeks Response---------------------------------------------------

type OptionChainGreeksResponse struct {
	Status  string             `json:"status"`
	Message string             `json:"message"`
	Data    []OptionWithGreeks `json:"data"`
}

type OptionWithGreeks struct {
	Exchange        string `json:"exchange"`
	Token           string `json:"token"`
	TradingSymbol   string `json:"tradingSymbol"`
	OptionType      string `json:"optionType"`
	PricePrecision  string `json:"pricePrecision"`
	LotSize         string `json:"lotSize"`
	TickSize        string `json:"tickSize"`
	StrikePrice     string `json:"strikePrice"`
	LastTradedPrice string `json:"lastTradedPrice"`
	ParentToken     string `json:"parentToken,omitempty"`
	Delta           string `json:"delta"`
	Gamma           string `json:"gamma"`
	Theta           string `json:"theta"`
	Vega            string `json:"vega"`
	Rho             string `json:"rho"`
	IV              string `json:"iv"`
	Oi              string `json:"oi"`
}

type Cancel_GTT_Params struct {
	UserId string `json:"userId"`
	GTTid  string `json:"GTTid,omitempty"`
}

type Cancel_GTT_Params_Body struct {
	UserId string `json:"userId"`
	JKey   string `json:"jkey"`
	GTTid  string `json:"GTTid,omitempty"`
}

type GTT_Params struct {
	UserId        string            `json:"userId"`
	OrderParams   *PlaceOrderParams `json:"OrderParams,omitempty"`
	AlName        string            `json:"AlName,omitempty"`
	ExchSeg       string            `json:"exch,omitempty"`
	Exchange      string            `json:"exchange,omitempty"`
	Token         string            `json:"Token,omitempty"`
	VariableName  string            `json:"VariableName,omitempty"`
	VariableValue string            `json:"d,omitempty"`
	Value         string            `json:"value,omitempty"`
	Validity      string            `json:"validity,omitempty"`
	GTTid         string            `json:"GTTid,omitempty"`
	RemarksText   string            `json:"RemarksText,omitempty"`
	Remarks       string            `json:"remarks,omitempty"`
	TrdSymbol     string            `json:"tradingSymbol,omitempty"`
	Multiplier    string            `json:"Multiplier,omitempty"`
	Precision     string            `json:"Precision,omitempty"`
	SrcBrokerId   string            `json:"SrcBrokerId,omitempty"`
	Status        string            `json:"Status,omitempty"`
	UpdateTime    string            `json:"UpdateTime,omitempty"`
	Ltp           string            `json:"ltp,omitempty"`
}

type GTT_Req_Body struct {
	UserId        string            `json:"userId"`
	JKey          string            `json:"jkey"`
	OrderParams   *PlaceOrderParams `json:"OrderParams,omitempty"`
	AlName        string            `json:"AlName,omitempty"`
	ExchSeg       string            `json:"exch,omitempty"`
	Exchange      string            `json:"exchange,omitempty"`
	Token         string            `json:"Token,omitempty"`
	VariableName  string            `json:"VariableName,omitempty"`
	VariableValue string            `json:"d,omitempty"`
	Value         string            `json:"value,omitempty"`
	Validity      string            `json:"validity,omitempty"`
	GTTid         string            `json:"GTTid,omitempty"`
	RemarksText   string            `json:"RemarksText,omitempty"`
	Remarks       string            `json:"remarks,omitempty"`
	TrdSymbol     string            `json:"tradingSymbol,omitempty"`
	Multiplier    string            `json:"Multiplier,omitempty"`
	Precision     string            `json:"Precision,omitempty"`
	SrcBrokerId   string            `json:"SrcBrokerId,omitempty"`
	Status        string            `json:"Status,omitempty"`
	UpdateTime    string            `json:"UpdateTime,omitempty"`
	Ltp           string            `json:"ltp,omitempty"`
}

type PlaceOrderParams struct {
	ExchangeSegment    string `json:"exchange"`
	OrdDuration        string `json:"retention"`
	CustomerFirm       string `json:"customer_firm,omitempty"`
	Product            string `json:"product"`
	OrderType          string `json:"priceType"`
	TrdSymbol          string `json:"tradingSymbol"`
	TransType          string `json:"transactionType"`
	GuiOrdId           string `json:"gui_order_id,omitempty"`
	Price              string `json:"price,omitempty"`
	TriggerPrice       string `json:"triggerPrice,omitempty"`
	Quantity           string `json:"quantity"`
	DiscQuantity       string `json:"dscqty,omitempty"`
	OrdRemarks         string `json:"remarks,omitempty"`
	OrdSrc             string `json:"ordersource,omitempty"`
	BookProfitPrice    string `json:"book_profit_price,omitempty"`
	BookLossPrice      string `json:"book_loss_price,omitempty"`
	TrailingPrice      string `json:"trailing_price,omitempty"`
	GuiOrgOrdId        string `json:"gui_org_order_id,omitempty"`
	AlgoName           string `json:"algo_name,omitempty"`
	MktProtectionPrice string `json:"mkt_protection,omitempty"`
	VendorCode         string `json:"vendor_code,omitempty"`
	AlgoId             string `json:"algo_id,omitempty"`
	AlgoCategory       string `json:"algo_category,omitempty"`
	ExternalRemarks    string `json:"handlinst,omitempty"`
	Channel            string `json:"channel,omitempty"`
	UserAgent          string `json:"usr_agent,omitempty"`
	AppInstallId       string `json:"app_inst_id,omitempty"`
	IpAddr             string `json:"ip_address,omitempty"`
	AuctionNumber      string `json:"auction_number,omitempty"`
}

//---------------------------------------------------- WEB SOCKET -------------------------------------------------------------------------

type WebsocketAuthorization struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

//--------------------------------------------------Combined Holdings Response--------------------------------------------

type CombinedHoldingsResponse struct {
	Status  string               `json:"status"`
	Message string               `json:"message"`
	Data    CombinedHoldingsData `json:"data"`
}

type CombinedHoldingsData struct {
	MutualFunds      MutualFundHoldingsSummary `json:"mutualFunds"`
	Stocks           StocksHoldingsSummary     `json:"stocks"`
	CombinedHoldings CombinedHoldingsSummary   `json:"combinedHoldings"`
}

type MutualFundHoldingsSummary struct {
	Holdings            []MutualFundHolding `json:"holdings"`
	TotalInvested       float64             `json:"totalInvested"`
	TotalCurrentValue   float64             `json:"totalCurrentValue"`
	TotalReturns        float64             `json:"totalReturns"`
	TotalReturnsPercent float64             `json:"totalReturnsPercent"`
	NumberOfHoldings    int                 `json:"numberOfHoldings"`
	DayReturns          float64             `json:"dayReturns"`
	DayReturnsPercent   float64             `json:"dayReturnsPercent"`
}

type MutualFundHolding struct {
	FundName                   string               `json:"fundName"`
	ISIN                       string               `json:"isin"`
	AvgNav                     float64              `json:"avgNav"`
	CurrentNav                 float64              `json:"currentNav"`
	NavDate                    string               `json:"navDate"`
	InvestedAmount             float64              `json:"investedAmount"`
	CurrentValue               float64              `json:"currentValue"`
	PnlAmount                  float64              `json:"pnlAmount"`
	PnlPercent                 float64              `json:"pnlPercent"`
	HoldingQuantity            float64              `json:"holdingQuantity"`
	CustomAvailableToPledgeQty float64              `json:"customAvailableToPledgeQty"`
	CustomEdisAuthorizedQty    float64              `json:"customEdisAuthorizedQty"`
	CustomEdisQty              float64              `json:"customEdisQty"`
	CustomEdisToAuthorizeQty   float64              `json:"customEdisToAuthorizeQty"`
	CustomPledgeQty            float64              `json:"customPledgeQty"`
	IsPledge                   bool                 `json:"isPledge"`
	PledgeReqQty               float64              `json:"pledgeReqQty"`
	SIPDetails                 MutualFundSIPDetails `json:"sipDetails"`
	ApprovedPrevClose          float64              `json:"approvedPrevClose"`
	FolioNum                   string               `json:"folioNum"`
	AvailableToRedeemUnits     float64              `json:"availableToRedeemUnits"`
	AvailableToRedeemAmount    float64              `json:"availableToRedeemAmount"`
}

type MutualFundSIPDetails struct {
	TotalSIPs            int     `json:"totalSips"`
	TotalAmount          float64 `json:"totalAmount"`
	NextInvestmentAmount float64 `json:"nextInvestmentAmount"`
	Frequency            string  `json:"frequency"`
	NextDueDate          string  `json:"nextDueDate"`
}

type StocksHoldingsSummary struct {
	Holdings            []HoldingData `json:"holdings"`
	TotalInvested       float64       `json:"totalInvested"`
	TotalCurrentValue   float64       `json:"totalCurrentValue"`
	TotalReturns        float64       `json:"totalReturns"`
	TotalReturnsPercent float64       `json:"totalReturnsPercent"`
	DayReturns          float64       `json:"dayReturns"`
	DayReturnsPercent   float64       `json:"dayReturnsPercent"`
	NumberOfHoldings    int           `json:"numberOfHoldings"`
}

type HoldingData struct {
	ExchangeTradingSymbol    []ExchangeTradingSymbol `json:"exchangeTradingSymbol"`
	SellAmount               string                  `json:"sellAmount"`
	HoldQuantity             string                  `json:"holdQuantity"`
	HairCut                  string                  `json:"hairCut,omitempty"`
	DpQuantity               string                  `json:"dpQuantity,omitempty"`
	UnPledgeQuantity         string                  `json:"unPledgeQuantity,omitempty"`
	UploadPrice              string                  `json:"uploadPrice"`
	BTSTQuantity             string                  `json:"BTSTQuantity"`
	UsedQuantity             string                  `json:"usedQuantity"`
	TradeQuantity            string                  `json:"tradeQuantity"`
	BrokerCollateralQuantity string                  `json:"brokerCollateralQuantity,omitempty"`
	BeneficiaryQuantity      string                  `json:"beneficiaryQuantity,omitempty"`
	CollateralQuantity       string                  `json:"collateralQuantity,omitempty"`
}

type ExchangeTradingSymbol struct {
	Exchange       string `json:"exchange"`
	Token          string `json:"token"`
	TradingSymbol  string `json:"tradingSymbol"`
	PricePrecision string `json:"pricePrecision"`
	TickSize       string `json:"tickSize"`
	LotSize        string `json:"lotSize"`
}

type CombinedHoldingsSummary struct {
	TotalInvested       float64 `json:"totalInvested"`
	TotalCurrentValue   float64 `json:"totalCurrentValue"`
	TotalReturns        float64 `json:"totalReturns"`
	TotalReturnsPercent float64 `json:"totalReturnsPercent"`
	DayReturns          float64 `json:"dayReturns"`
	DayReturnsPercent   float64 `json:"dayReturnsPercent"`
	NumberOfHoldings    int     `json:"numberOfHoldings"`
}

//--------------------------------------------------OCO Orders--------------------------------------------

type PlaceOcoOrderRequestBody struct {
	UserID          string         `json:"userId"`
	JKey            string         `json:"jkey"`
	Exchange        string         `json:"exchange"`
	TradingSymbol   string         `json:"tradingSymbol"`
	Validity        string         `json:"validity"`
	OrderParamsLeg1 OrderParamsLeg `json:"OrderParamsLeg1"`
	OrderParamsLeg2 OrderParamsLeg `json:"OrderParamsLeg2"`
}

type PlaceOcoOrderRequest struct {
	UserID          string         `json:"userId"`
	Exchange        string         `json:"exchange"`
	TradingSymbol   string         `json:"tradingSymbol"`
	Validity        string         `json:"validity"`
	OrderParamsLeg1 OrderParamsLeg `json:"OrderParamsLeg1"`
	OrderParamsLeg2 OrderParamsLeg `json:"OrderParamsLeg2"`
}

//-------------------------------------------------------- Report Requests ----------------------------------------------------------------------

type ReportDateRequest struct {
	UserId string `json:"userId"`
	Date   string `json:"date"` // YYYY-MM-DD
}

type ReportDateRequestBody struct {
	ReportDateRequest
	JKey string `json:"jKey"`
}

type LedgerRequest struct {
	UserId        string `json:"userId"`
	FromDate      string `json:"fromDate"`
	ToDate        string `json:"toDate"`
	DateType      string `json:"dateType,omitempty"`      // effective (default) or voucher
	IncludeMargin *bool  `json:"includeMargin,omitempty"` // nil means true
	Segment       string `json:"segment,omitempty"`       // ALL (default), CM or FO
}

type LedgerRequestBody struct {
	LedgerRequest
	JKey string `json:"jKey"`
}

type ReportTradeBookRequest struct {
	UserId   string `json:"userId"`
	FromDate string `json:"fromDate"`
	ToDate   string `json:"toDate"`
	Segment  string `json:"segment,omitempty"` // All (default), CM or FO. Note: "All", not "ALL"
}

type ReportTradeBookRequestBody struct {
	ReportTradeBookRequest
	JKey string `json:"jKey"`
}

type ProfitLossRequest struct {
	UserId   string `json:"userId"`
	FromDate string `json:"fromDate"`
	ToDate   string `json:"toDate"`
	Segment  string `json:"segment,omitempty"` // CM (default) or FO
	Type     string `json:"type,omitempty"`    // absolute (default) or indicative
}

type ProfitLossRequestBody struct {
	ProfitLossRequest
	JKey string `json:"jKey"`
}

type TaxProfitLossRequest struct {
	UserId   string `json:"userId"`
	FromDate string `json:"fromDate"`
	ToDate   string `json:"toDate"`
	Segment  string `json:"segment,omitempty"` // CM (default) or FO
}

type TaxProfitLossRequestBody struct {
	TaxProfitLossRequest
	JKey string `json:"jKey"`
}

type FinancialYearRequest struct {
	UserId       string `json:"userId"`
	FinYearStart string `json:"finYearStart"` // for example 2025
	FinYearEnd   string `json:"finYearEnd"`   // the year after FinYearStart
}

type FinancialYearRequestBody struct {
	FinancialYearRequest
	JKey string `json:"jKey"`
}

type ContractNotesRequest struct {
	UserId    string `json:"userId"`
	FromDate  string `json:"fromDate"`
	ToDate    string `json:"toDate"`
	Page      int    `json:"page,omitempty"`      // default 1
	Limit     int    `json:"limit,omitempty"`     // 1 to 100, default 20
	SortBy    string `json:"sortBy,omitempty"`    // only tradingDate
	SortOrder string `json:"sortOrder,omitempty"` // asc or desc (default)
}

type ContractNotesRequestBody struct {
	ContractNotesRequest
	JKey string `json:"jKey"`
}

type ContractNoteDownloadRequest struct {
	UserId       string `json:"userId"`
	DocumentName string `json:"documentName"` // documentName from ContractNotes
}

type ContractNoteDownloadRequestBody struct {
	ContractNoteDownloadRequest
	JKey string `json:"jKey"`
}

type ExternalLedgerRequest struct {
	UserId   string `json:"userId"`
	FromDate string `json:"fromDate"` // use 1900-01-01 to list everything
	ToDate   string `json:"toDate"`
}

type ExternalLedgerRequestBody struct {
	ExternalLedgerRequest
	JKey string `json:"jKey"`
}

type ExternalTradeRequest struct {
	UserId    string `json:"userId"`
	ISIN      string `json:"isin"`
	Date      string `json:"date"`
	Quantity  string `json:"quantity"`
	Rate      string `json:"rate"`
	TradeType string `json:"tradeType"` // for example IPO
	BuySell   string `json:"buySell"`   // B or S
}

type ExternalTradeRequestBody struct {
	ExternalTradeRequest
	JKey string `json:"jKey"`
}

//-------------------------------------------------------- Report Responses ---------------------------------------------------------------------
// Numbers are pointers because a report returns null when a value is not available.

type AccountSummaryResponse struct {
	Status  string             `json:"status"`
	Message string             `json:"message"`
	Data    AccountSummaryData `json:"data"`
}

type AccountSummaryData struct {
	Date     string               `json:"date"`
	Total    *float64             `json:"total"`
	PieChart []AccountSummaryItem `json:"pieChart"`
	Fields   []AccountSummaryItem `json:"fields"`
}

type AccountSummaryItem struct {
	Key   string   `json:"key"`
	Label string   `json:"label"`
	Value *float64 `json:"value"`
}

type FinancialSummaryResponse struct {
	Status  string               `json:"status"`
	Message string               `json:"message"`
	Data    FinancialSummaryData `json:"data"`
}

type FinancialSummaryData struct {
	Items []FinancialSummaryItem `json:"items"`
}

type FinancialSummaryItem struct {
	ID          *int64   `json:"id"`
	Item        string   `json:"item"`
	Value       *float64 `json:"value"`
	IsSubTotal  string   `json:"isSubTotal"`
	ShowInGraph string   `json:"showInGraph"`
}

type LedgerResponse struct {
	Status  string     `json:"status"`
	Message string     `json:"message"`
	Data    LedgerData `json:"data"`
}

type LedgerData struct {
	Entries []LedgerEntry `json:"entries"`
}

type LedgerEntry struct {
	VoucherDate      string   `json:"voucherDate"`
	EffectiveDate    string   `json:"effectiveDate"`
	Type             string   `json:"type"`
	Exchange         string   `json:"exchange"`
	Narration        string   `json:"narration"`
	ReferenceNumber  string   `json:"referenceNumber"`
	VoucherReference string   `json:"voucherReference"`
	VoucherID        *int64   `json:"voucherId"`
	Debit            *float64 `json:"debit"`
	Credit           *float64 `json:"credit"`
	Balance          *float64 `json:"balance"`
}

type ReportTradeBookResponse struct {
	Status  string              `json:"status"`
	Message string              `json:"message"`
	Data    ReportTradeBookData `json:"data"`
}

type ReportTradeBookData struct {
	Trades []ReportTrade `json:"trades"`
}

type ReportTrade struct {
	TradeDate    string   `json:"tradeDate"`
	OrderTime    string   `json:"orderTime"`
	OrderNumber  string   `json:"orderNumber"`
	Exchange     string   `json:"exchange"`
	SecurityName string   `json:"securityName"`
	Side         string   `json:"side"`
	Quantity     *float64 `json:"quantity"`
	Price        *float64 `json:"price"`
	NetValue     *float64 `json:"netValue"`
	Unit         *float64 `json:"unit"`
	LotSize      *float64 `json:"lotSize"`
	MarketLot    *float64 `json:"marketLot"`
	ExpiryDate   string   `json:"expiryDate"`
	Settlement   string   `json:"settlement"`
}

type HoldingStatementResponse struct {
	Status  string               `json:"status"`
	Message string               `json:"message"`
	Data    HoldingStatementData `json:"data"`
}

type HoldingStatementData struct {
	Holdings []StatementHolding `json:"holdings"`
}

type StatementHolding struct {
	SecurityCode              string   `json:"securityCode"`
	SecurityName              string   `json:"securityName"`
	ISIN                      string   `json:"isin"`
	TotalQuantity             *float64 `json:"totalQuantity"`
	DpQuantity                *float64 `json:"dpQuantity"`
	T1Quantity                *float64 `json:"t1Quantity"`
	BeneficiaryQuantity       *float64 `json:"beneficiaryQuantity"`
	MarginBeneficiaryQuantity *float64 `json:"marginBeneficiaryQuantity"`
	MissingQuantity           *float64 `json:"missingQuantity"`
	AverageRate               *float64 `json:"averageRate"`
	ClosingRate               *float64 `json:"closingRate"`
	Haircut                   *float64 `json:"haircut"`
	CashNonCash               string   `json:"cashNonCash"`
}

type PositionStatementResponse struct {
	Status  string                `json:"status"`
	Message string                `json:"message"`
	Data    PositionStatementData `json:"data"`
}

type PositionStatementData struct {
	Positions []StatementPosition `json:"positions"`
}

type StatementPosition struct {
	Exchange      string   `json:"exchange"`
	ContractName  string   `json:"contractName"`
	ExpiryDate    string   `json:"expiryDate"`
	OpenQuantity  *float64 `json:"openQuantity"`
	MarketLot     *float64 `json:"marketLot"`
	AveragePrice  *float64 `json:"averagePrice"`
	ClosingRate   *float64 `json:"closingRate"`
	UnrealizedPnL *float64 `json:"unrealizedPnl"`
}

type ProfitLossResponse struct {
	Status  string         `json:"status"`
	Message string         `json:"message"`
	Data    ProfitLossData `json:"data"`
}

type ProfitLossData struct {
	Summary           *ProfitLossSummary `json:"summary"`
	Charges           []ReportCharge     `json:"charges"`
	OtherCharges      []ReportCharge     `json:"otherCharges"`
	Scrips            []ProfitLossScrip  `json:"scrips"`
	Trades            []MatchedTrade     `json:"trades"`
	LedgerAdjustments []LedgerAdjustment `json:"ledgerAdjustments"`
}

type ProfitLossSummary struct {
	RealizedProfit    *float64 `json:"realizedProfit"`
	UnrealizedProfit  *float64 `json:"unrealizedProfit"`
	NetRealizedProfit *float64 `json:"netRealizedProfit"`
	TotalCharges      *float64 `json:"totalCharges"`
	OtherCreditDebit  *float64 `json:"otherCreditDebit"`
}

type ReportCharge struct {
	Name   string   `json:"name"`
	Amount *float64 `json:"amount"`
}

// ProfitLossScrip holds the fields of both segments: ISIN is sent for CM, SecurityCode and Exchange for FO.
type ProfitLossScrip struct {
	Symbol          string   `json:"symbol"`
	ISIN            string   `json:"isin"`
	SecurityCode    string   `json:"securityCode"`
	Exchange        string   `json:"exchange"`
	BuyQuantity     *float64 `json:"buyQuantity"`
	BuyAverageRate  *float64 `json:"buyAverageRate"`
	BuyValue        *float64 `json:"buyValue"`
	SellQuantity    *float64 `json:"sellQuantity"`
	SellAverageRate *float64 `json:"sellAverageRate"`
	SellValue       *float64 `json:"sellValue"`
	NetQuantity     *float64 `json:"netQuantity"`
	NetAverageRate  *float64 `json:"netAverageRate"`
	ClosingRate     *float64 `json:"closingRate"`
	RealizedPnL     *float64 `json:"realizedPnl"`
	UnrealizedPnL   *float64 `json:"unrealizedPnl"`
	ExpiryDate      string   `json:"expiryDate"`
	StrikePrice     *float64 `json:"strikePrice"`
	OptionType      string   `json:"optionType"`
}

type MatchedTrade struct {
	ISIN            string   `json:"isin"`
	SecurityCode    string   `json:"securityCode"`
	TransactionType string   `json:"transactionType"`
	TradeType       string   `json:"tradeType"`
	BuyDate         string   `json:"buyDate"`
	BuyType         string   `json:"buyType"`
	BuyQuantity     *float64 `json:"buyQuantity"`
	BuyValue        *float64 `json:"buyValue"`
	SellDate        string   `json:"sellDate"`
	SellType        string   `json:"sellType"`
	SellQuantity    *float64 `json:"sellQuantity"`
	SellValue       *float64 `json:"sellValue"`
}

type LedgerAdjustment struct {
	VoucherDate     string   `json:"voucherDate"`
	Type            string   `json:"type"`
	Narration       string   `json:"narration"`
	ReferenceNumber string   `json:"referenceNumber"`
	DebitAmount     *float64 `json:"debitAmount"`
	CreditAmount    *float64 `json:"creditAmount"`
}

type TaxProfitLossResponse struct {
	Status  string            `json:"status"`
	Message string            `json:"message"`
	Data    TaxProfitLossData `json:"data"`
}

type TaxProfitLossData struct {
	Trades            []TaxTrade            `json:"trades"`
	Summary           *TaxProfitLossSummary `json:"summary"`
	Charges           []ReportCharge        `json:"charges"`
	OtherCharges      []ReportCharge        `json:"otherCharges"`
	LedgerAdjustments []LedgerAdjustment    `json:"ledgerAdjustments"`
}

type TaxTrade struct {
	ISIN            string   `json:"isin"`
	SecurityCode    string   `json:"securityCode"`
	TransactionType string   `json:"transactionType"`
	TradeType       string   `json:"tradeType"`
	BuyDate         string   `json:"buyDate"`
	BuyType         string   `json:"buyType"`
	BuyQuantity     *float64 `json:"buyQuantity"`
	BuyValue        *float64 `json:"buyValue"`
	SellDate        string   `json:"sellDate"`
	SellType        string   `json:"sellType"`
	SellQuantity    *float64 `json:"sellQuantity"`
	SellValue       *float64 `json:"sellValue"`
	FairMarketValue *float64 `json:"fairMarketValue"`
	ProfitLoss      *float64 `json:"profitLoss"`
}

type TaxProfitLossSummary struct {
	RealizedProfit    *float64 `json:"realizedProfit"`
	UnrealizedProfit  *float64 `json:"unrealizedProfit"`
	NetRealizedProfit *float64 `json:"netRealizedProfit"`
	IntradayProfit    *float64 `json:"intradayProfit"`
	ShortTermProfit   *float64 `json:"shortTermProfit"`
	LongTermProfit    *float64 `json:"longTermProfit"`
	IntradayTurnover  *float64 `json:"intradayTurnover"`
	ShortTermTurnover *float64 `json:"shortTermTurnover"`
	LongTermTurnover  *float64 `json:"longTermTurnover"`
	TotalCharges      *float64 `json:"totalCharges"`
	OtherCreditDebit  *float64 `json:"otherCreditDebit"`
}

type GlobalReportResponse struct {
	Status  string           `json:"status"`
	Message string           `json:"message"`
	Data    GlobalReportData `json:"data"`
}

type GlobalReportData struct {
	Summary          *GlobalReportSummary `json:"summary"`
	Receipts         []GlobalVoucher      `json:"receipts"`
	Payments         []GlobalVoucher      `json:"payments"`
	EquityTotals     *EquityTotals        `json:"equityTotals"`
	DerivativeTotals *DerivativeTotals    `json:"derivativeTotals"`
	OtherCharges     []ReportCharge       `json:"otherCharges"`
	EquityTrades     []GlobalTrade        `json:"equityTrades"`
	DerivativeTrades []GlobalTrade        `json:"derivativeTrades"`
}

type GlobalReportSummary struct {
	OpeningBalance    *float64 `json:"openingBalance"`
	ClosingBalance    *float64 `json:"closingBalance"`
	Receipts          *float64 `json:"receipts"`
	Payments          *float64 `json:"payments"`
	Equity            *float64 `json:"equity"`
	FuturesAndOptions *float64 `json:"futuresAndOptions"`
	Currency          *float64 `json:"currency"`
	Commodity         *float64 `json:"commodity"`
	Others            *float64 `json:"others"`
}

type GlobalVoucher struct {
	VoucherDate     string   `json:"voucherDate"`
	ReferenceNumber string   `json:"referenceNumber"`
	Amount          *float64 `json:"amount"`
}

type EquityTotals struct {
	TotalBuyValue   *float64 `json:"totalBuyValue"`
	TotalSellValue  *float64 `json:"totalSellValue"`
	NetValue        *float64 `json:"netValue"`
	Charges         *float64 `json:"charges"`
	TotalObligation *float64 `json:"totalObligation"`
}

type DerivativeTotals struct {
	FutureBuyValue  *float64 `json:"futureBuyValue"`
	FutureSellValue *float64 `json:"futureSellValue"`
	NetFutureValue  *float64 `json:"netFutureValue"`
	OptionBuyValue  *float64 `json:"optionBuyValue"`
	OptionSellValue *float64 `json:"optionSellValue"`
	NetOptionValue  *float64 `json:"netOptionValue"`
	Charges         *float64 `json:"charges"`
	TotalObligation *float64 `json:"totalObligation"`
}

type GlobalTrade struct {
	SecurityCode   string   `json:"securityCode"`
	SecurityName   string   `json:"securityName"`
	InstrumentType string   `json:"instrumentType"`
	ExpiryDate     string   `json:"expiryDate"`
	StrikePrice    *float64 `json:"strikePrice"`
	OptionType     string   `json:"optionType"`
	BuyQuantity    *float64 `json:"buyQuantity"`
	BuyValue       *float64 `json:"buyValue"`
	SellQuantity   *float64 `json:"sellQuantity"`
	SellValue      *float64 `json:"sellValue"`
}

type DividendsResponse struct {
	Status  string        `json:"status"`
	Message string        `json:"message"`
	Data    DividendsData `json:"data"`
}

type DividendsData struct {
	FinancialYear       string     `json:"financialYear"`
	FromDate            string     `json:"fromDate"`
	ToDate              string     `json:"toDate"`
	TotalDividendAmount *float64   `json:"totalDividendAmount"`
	Dividends           []Dividend `json:"dividends"`
}

type Dividend struct {
	Symbol           string   `json:"symbol"`
	CompanyName      string   `json:"companyName"`
	ISIN             string   `json:"isin"`
	AnnouncementDate string   `json:"announcementDate"`
	ExDate           string   `json:"exDate"`
	RecordDate       string   `json:"recordDate"`
	PayDate          string   `json:"payDate"`
	Quantity         *float64 `json:"quantity"`
	AmountPerShare   *float64 `json:"amountPerShare"`
	TotalAmount      *float64 `json:"totalAmount"`
}

type ContractNotesResponse struct {
	Status  string            `json:"status"`
	Message string            `json:"message"`
	Data    ContractNotesData `json:"data"`
}

type ContractNotesData struct {
	ContractNotes []ContractNote          `json:"contractNotes"`
	Pagination    ContractNotesPagination `json:"pagination"`
}

type ContractNote struct {
	DocumentName string `json:"documentName"`
	TradingDate  string `json:"tradingDate"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

type ContractNotesPagination struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalCount int `json:"totalCount"`
	TotalPages int `json:"totalPages"`
}

type ContractNoteDownloadResponse struct {
	Status  string                   `json:"status"`
	Message string                   `json:"message"`
	Data    ContractNoteDownloadData `json:"data"`
}

type ContractNoteDownloadData struct {
	DocumentName string `json:"documentName"`
	URL          string `json:"url"`
}

type ExternalLedgerResponse struct {
	Status  string             `json:"status"`
	Message string             `json:"message"`
	Data    ExternalLedgerData `json:"data"`
}

// Entries are maps because they use the column names of the report service, which are not fixed by the API.
type ExternalLedgerData struct {
	Entries []map[string]interface{} `json:"entries"`
}

// ExternalTradeResponse is returned on adding or deleting an external trade. It has no data.
type ExternalTradeResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
