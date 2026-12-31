// Copyright (c) [2025] [Firstock]
// SPDX-License-Identifier: MIT
package Firstock

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

type apifunctions struct{}

func (fs *apifunctions) LoginFunction(
	reqBody LoginRequest) (loginResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(login_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &loginResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) LogoutFunction(
	reqBody LogoutRequest) (logoutResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(logout_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &logoutResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) UserDetailsFunction(reqBody UserDetailsRequest) (userDetailsResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(user_details_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &userDetailsResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return

}

func (fs *apifunctions) PlaceOcoOrderFunction(reqBody PlaceOcoOrderRequestBody) (placeOcoOrderResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(place_oco_order_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &placeOcoOrderResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return

}

func (fs *apifunctions) ModifyOcoOrderFunction(reqBody ModifyOcoOrderRequestBody) (modifyOcoOrderResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(modify_oco_order_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &modifyOcoOrderResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return

}

func (fs *apifunctions) CancelOcoOrderFunction(reqBody CancelOcoOrderRequestBody) (cancelOcoOrderResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(cancel_oco_order_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &cancelOcoOrderResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return

}

func (fs *apifunctions) PlaceOrderFunction(req PlaceOrderRequestBody) (placeOrderResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(place_order_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &placeOrderResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) OrderMarginFunction(req OrderMarginRequestBody) (orderMarginResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(order_margin_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &orderMarginResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) SingleOrderHistoryFunction(req OrderRequestBody) (singleOrderHistoryResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(single_order_history_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &singleOrderHistoryResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) CancelOrderFunction(req OrderRequestBody) (cancelOrderResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(cancel_order_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &cancelOrderResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) ModifyOrderFunction(req ModifyOrderRequestBody) (modifyOrderResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(modify_order_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &modifyOrderResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) TradeBookFunction(req BaseRequest) (tradeBookResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(trade_book_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &tradeBookResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) RmsLimitFunction(req BaseRequest) (rmsLimitResponse map[string]interface{}, statusCode string, err error) {
	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(rms_limit_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &rmsLimitResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) PositionBookFunction(req BaseRequest) (positionBookResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(position_book_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &positionBookResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) HoldingsFunction(req BaseRequest) (holdingsResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(holdings_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &holdingsResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) HoldingsDetailsFunction(req BaseRequest) (holdingsResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(holdings_details_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &holdingsResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) OrderBookFunction(req BaseRequest) (orderBookResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(order_book_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &orderBookResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) GetExpiryFunction(req GetInfoRequestBody) (getExpiryResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(get_expiry_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &getExpiryResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) BrokerageCalculatorFunction(req BrokerageCalculatorRequestBody) (brokerageCalculatorResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(brokerage_calculator_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &brokerageCalculatorResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) BasketMarginFunction(req BasketMarginRequestBody) (basketMarginResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(basket_margin_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &basketMarginResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) GetSecurityInfoFunction(req GetInfoRequestBody) (getSecurityInfoResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(get_security_info, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &getSecurityInfoResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) ProductConversionFunction(req ProductConversionRequestBody) (productConversionResponse map[string]interface{}, statusCode string, err error) {
	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(product_conversion_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &productConversionResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

// ---------------------------------------Connect---------------------------------
func (fs *apifunctions) GetQuoteFunction(req GetInfoRequestBody) (getQuoteResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(get_quote_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &getQuoteResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) GetQuoteLtpFunction(req GetInfoRequestBody) (getQuoteLtpResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(get_quote_ltp_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &getQuoteLtpResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) GetMultiQuotesFunction(req GetMultiQuotesRequestBody) (getMultiQuotesResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(get_multi_quotes_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &getMultiQuotesResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) GetMultiQuotesLtpFunction(req GetMultiQuotesRequestBody) (getMultiQuotesLtpResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(get_multi_quotes_ltp_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &getMultiQuotesLtpResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) IndexListFunction(req BaseRequest) (indexListResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(index_list_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &indexListResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) SearchScripsFunction(req SearchScripsBody) (searchScripsResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(search_scrips_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &searchScripsResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) OptionChainFunction(req OptionChainRequestBody) (optionChainResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(option_chain_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &optionChainResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) OptionChainGreeksFunction(req OptionChainGreeksRequestBody) (optionChainGreeksResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(option_chain_greeks_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &optionChainGreeksResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) PlaceAMOFunction(req PlaceAMORequestBody) (placeAMOResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(place_amo_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &placeAMOResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) ModifyAMOFunction(req ModifyAMORequestBody) (modifyAMOResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(modify_amo_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &modifyAMOResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) PlaceGttOrderFunction(req GTT_Req_Body) (placeGttOrderResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(place_gtt_order_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &placeGttOrderResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) ModifyGttOrderFunction(req GTT_Req_Body) (modifyGttOrderResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(modify_gtt_order_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &modifyGttOrderResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) CancelGttOrderFunction(req Cancel_GTT_Params_Body) (cancelGttOrderResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(cancel_gtt_order_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &cancelGttOrderResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) GttOrderBookFunction(req UserDetailsRequest) (gttOrderBookResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(gtt_order_book_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &gttOrderBookResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) TimePriceSeriesRegularIntervalFunction(req TimePriceSeriesIntervalRequestBody) (timePriceSeriesRegularIntervalResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(time_price_series_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &timePriceSeriesRegularIntervalResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) TimePriceSeriesDayIntervalFunction(req TimePriceSeriesIntervalRequestBody) (timePriceSeriesDayIntervalResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(time_price_series_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &timePriceSeriesDayIntervalResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) BasketOrderFunction(req BasketOrderReqBody) (basketOrderResponse map[string]interface{}, statusCode string, err error) {
	basketOrderResponse = make(map[string]interface{})
	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(basket_order_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &basketOrderResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) CombinedHoldingsFunction(req BaseRequest) (combinedHoldingsResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}
	resp, err := http.Post(combined_holdings_url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &combinedHoldingsResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

//-------------------------------------------------------- Reports ------------------------------------------------------------------------------

// Reports can take long to generate, so allow more time than usual but never wait forever.
var reportsHTTPClient = &http.Client{Timeout: 60 * time.Second}

// postReport sends a report request and decodes the response. It never retries:
// reports are rate limited, and adding or deleting an external trade is not safe to repeat.
func postReport(url string, req interface{}) (reportResponse map[string]interface{}, statusCode string, err error) {

	jsonPayload, err := json.Marshal(req)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := reportsHTTPClient.Post(url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, "500", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "500", fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, &reportResponse); err != nil {
		return nil, "500", fmt.Errorf("failed to parse response: %w", err)
	}

	statusCode = strconv.Itoa(resp.StatusCode)
	return
}

func (fs *apifunctions) AccountSummaryFunction(req ReportDateRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_account_summary_url, req)
}

func (fs *apifunctions) FinancialSummaryFunction(req ReportDateRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_financial_summary_url, req)
}

func (fs *apifunctions) LedgerFunction(req LedgerRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_ledger_url, req)
}

func (fs *apifunctions) ReportTradeBookFunction(req ReportTradeBookRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_trade_book_url, req)
}

func (fs *apifunctions) HoldingStatementFunction(req ReportDateRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_holding_statement_url, req)
}

func (fs *apifunctions) PositionStatementFunction(req ReportDateRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_position_statement_url, req)
}

func (fs *apifunctions) ProfitLossFunction(req ProfitLossRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_profit_loss_url, req)
}

func (fs *apifunctions) TaxProfitLossFunction(req TaxProfitLossRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_tax_profit_loss_url, req)
}

func (fs *apifunctions) GlobalReportFunction(req FinancialYearRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_global_report_url, req)
}

func (fs *apifunctions) DividendsFunction(req FinancialYearRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_dividends_url, req)
}

func (fs *apifunctions) ContractNotesFunction(req ContractNotesRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_contract_notes_url, req)
}

func (fs *apifunctions) ContractNoteDownloadFunction(req ContractNoteDownloadRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_contract_note_download_url, req)
}

func (fs *apifunctions) ExternalLedgerFunction(req ExternalLedgerRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_external_ledger_url, req)
}

func (fs *apifunctions) AddExternalTradeFunction(req ExternalTradeRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_add_external_trade_url, req)
}

func (fs *apifunctions) DeleteExternalTradeFunction(req ExternalTradeRequestBody) (map[string]interface{}, string, error) {
	return postReport(report_delete_external_trade_url, req)
}
