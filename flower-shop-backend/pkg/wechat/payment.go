package wechat

import (
	"flower-shop-backend/configs"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

type WechatPayment struct {
	AppID     string
	MchID     string
	APIKey    string
	NotifyURL string
}

type UnifyOrderReq struct {
	Body           string `json:"body"`
	Attach         string `json:"attach,omitempty"`
	OutTradeNo     string `json:"out_trade_no"`
	SpbillCreateIP string `json:"spbill_create_ip"`
	TotalFee       int    `json:"total_fee"`
	NotifyURL      string `json:"notify_url"`
	TradeType      string `json:"trade_type"`
	OpenID         string `json:"openid,omitempty"`
}

type UnifyOrderResp struct {
	ReturnCode  string `json:"return_code"`
	ReturnMsg   string `json:"return_msg,omitempty"`
	ResultCode  string `json:"result_code,omitempty"`
	ErrCode     string `json:"err_code,omitempty"`
	ErrCodeDes  string `json:"err_code_des,omitempty"`
	PrepayID    string `json:"prepay_id,omitempty"`
	TradeType   string `json:"trade_type,omitempty"`
	NonceStr    string `json:"nonce_str,omitempty"`
	Sign        string `json:"sign,omitempty"`
	TimeStamp   string `json:"time_stamp,omitempty"`
	PartnerTradeNo string `json:"partner_trade_no,omitempty"`
}

type PayParams struct {
	AppId     string `json:"appId"`
	TimeStamp string `json:"timeStamp"`
	NonceStr  string `json:"nonceStr"`
	Package   string `json:"package"`
	SignType  string `json:"signType"`
	PaySign   string `json:"paySign"`
}

func NewWechatPayment() *WechatPayment {
	cfg := configs.AppConfig.Wechat
	return &WechatPayment{
		AppID:     cfg.AppID,
		MchID:     cfg.MchID,
		APIKey:    cfg.APIKey,
		NotifyURL: cfg.NotifyURL,
	}
}

func (wp *WechatPayment) UnifyOrder(req *UnifyOrderReq) (*UnifyOrderResp, error) {
	req.NotifyURL = wp.NotifyURL
	req.TradeType = "JSAPI"

	// 生成签名
	nonceStr := generateNonceStr()
	reqMap := map[string]string{
		"appid":         wp.AppID,
		"mch_id":        wp.MchID,
		"nonce_str":     nonceStr,
		"body":          req.Body,
		"out_trade_no":  req.OutTradeNo,
		"total_fee":     fmt.Sprintf("%d", req.TotalFee),
		"spbill_create_ip": req.SpbillCreateIP,
		"notify_url":    req.NotifyURL,
		"trade_type":    req.TradeType,
	}
	if req.OpenID != "" {
		reqMap["openid"] = req.OpenID
	}
	if req.Attach != "" {
		reqMap["attach"] = req.Attach
	}

	sign := generateSign(reqMap, wp.APIKey)
	reqMap["sign"] = sign

	// 转换为 XML
	xmlBody := mapToXML(reqMap, "xml")

	resp, err := http.Post("https://api.mch.weixin.qq.com/pay/unifiedorder", "application/xml", bytes.NewBufferString(xmlBody))
	if err != nil {
		return nil, fmt.Errorf("http post failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %v", err)
	}

	var orderResp UnifyOrderResp
	// 这里简化处理，实际应该解析 XML
	if err := json.Unmarshal(body, &orderResp); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %v", err)
	}

	return &orderResp, nil
}

func (wp *WechatPayment) GetPayParams(prepayID, openid string) (*PayParams, error) {
	timeStamp := fmt.Sprintf("%d", time.Now().Unix())
	nonceStr := generateNonceStr()

	params := map[string]string{
		"appId":     wp.AppID,
		"timeStamp": timeStamp,
		"nonceStr":  nonceStr,
		"package":   "prepay_id=" + prepayID,
		"signType":  "MD5",
	}

	sign := generateSign(params, wp.APIKey)

	return &PayParams{
		AppId:     wp.AppID,
		TimeStamp: timeStamp,
		NonceStr:  nonceStr,
		Package:   "prepay_id=" + prepayID,
		SignType:  "MD5",
		PaySign:   sign,
	}, nil
}

func generateNonceStr() string {
	chars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, 32)
	for i := 0; i < 32; i++ {
		result[i] = chars[time.Now().UnixNano()%int64(len(chars))]
	}
	return string(result)
}

func generateSign(params map[string]string, key string) string {
	// 参数排序
	keys := make([]string, 0, len(params))
	for k := range params {
		if params[k] != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	// 拼接字符串
	str := ""
	for _, k := range keys {
		str += fmt.Sprintf("%s=%s&", k, params[k])
	}
	str += fmt.Sprintf("key=%s", key)

	// MD5 签名
	hash := sha256.New()
	hash.Write([]byte(str))
	return hex.EncodeToString(hash.Sum(nil))
}

func mapToXML(m map[string]string, root string) string {
	xml := "<" + root + ">"
	for k, v := range m {
		xml += fmt.Sprintf("<%s>%s</%s>", k, v, k)
	}
	xml += "</" + root + ">"
	return xml
}
