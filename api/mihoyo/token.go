package mihoyo

import (
	"bytes"
	"crypto/md5"
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/starudream/go-lib/core/v2/gh"
	"github.com/starudream/go-lib/resty/v2"

	"github.com/starudream/miyoushe-task/api/common"
	"github.com/starudream/miyoushe-task/config"
)

type GetSTokenByGTokenData struct {
	Token    *TokenInfo `json:"token"`
	UserInfo *UserInfo  `json:"user_info"`
}

type TokenInfo struct {
	TokenType int    `json:"token_type"`
	Token     string `json:"token"`
}

type UserInfo struct {
	Aid string `json:"aid"`
	Mid string `json:"mid"`
}

// UnmarshalJSON accepts the Passport API's aid/mid fields as either strings or numbers.
func (u *UserInfo) UnmarshalJSON(data []byte) error {
	var fields struct {
		Aid json.RawMessage `json:"aid"`
		Mid json.RawMessage `json:"mid"`
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	var err error
	u.Aid, err = decodeStringOrNumber(fields.Aid)
	if err != nil {
		return fmt.Errorf("decode user_info.aid: %w", err)
	}
	u.Mid, err = decodeStringOrNumber(fields.Mid)
	if err != nil {
		return fmt.Errorf("decode user_info.mid: %w", err)
	}
	return nil
}

func decodeStringOrNumber(raw json.RawMessage) (string, error) {
	value := bytes.TrimSpace(raw)
	if len(value) == 0 || bytes.Equal(value, []byte("null")) {
		return "", nil
	}
	if value[0] == '"' {
		var result string
		if err := json.Unmarshal(value, &result); err != nil {
			return "", err
		}
		return result, nil
	}
	if value[0] >= '0' && value[0] <= '9' {
		return string(value), nil
	}
	return "", fmt.Errorf("expected string or number, got %s", value)
}

// GetSTokenByGToken get stoken v2 by game token
// https://github.com/UIGF-org/mihoyo-api-collect/blob/3a9116ea538941cfead749572df1f364cb9f9c8d/hoyolab/user/token.md#%E9%80%9A%E8%BF%87game-token%E8%8E%B7%E5%8F%96stokenv1
func GetSTokenByGToken(account config.Account) (*GetSTokenByGTokenData, error) {
	uid, err := strconv.ParseInt(account.Uid, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("parse uid error: %w", err)
	}
	req := common.R(account.Device).SetBody(gh.M{"account_id": uid, "game_token": account.GToken})
	return common.Exec[*GetSTokenByGTokenData](req, "POST", AddrTakumi+"/account/ma-cn-session/app/getTokenByGameToken")
}

type GetCTokenBySTokenData struct {
	Uid         string     `json:"uid"`
	CookieToken string     `json:"cookie_token"`
	Token       *TokenInfo `json:"token"`
	UserInfo    *UserInfo  `json:"user_info"`
}

const (
	passportExchangeURL     = "https://passport-api.mihoyo.com/account/ma-cn-session/app/exchange"
	passportDSSalt          = "JwYDpKvLj6MrMqqYU6jTKF17KNO2PXoS"
	passportAppVersion      = "2.119.0"
	passportSDKVersion      = "2.44.0"
	passportUserAgent       = "okhttp/4.9.3"
	passportClientType      = "2"
	passportGameBiz         = "bbs_cn"
	passportSystemVersion   = "12"
	passportSourceTokenType = 1
	passportCookieTokenType = 4
)

type passportSourceToken struct {
	Token     string `json:"token"`
	TokenType int    `json:"token_type"`
}

type passportExchangeRequest struct {
	DstTokenType int                 `json:"dst_token_type"`
	SrcToken     passportSourceToken `json:"src_token"`
	Mid          string              `json:"mid"`
}

func buildPassportExchangeBody(stoken, mid string, dstTokenType int) ([]byte, error) {
	return json.Marshal(passportExchangeRequest{
		DstTokenType: dstTokenType,
		SrcToken: passportSourceToken{
			Token:     stoken,
			TokenType: passportSourceTokenType,
		},
		Mid: mid,
	})
}

func passportDS(body []byte, timestamp int64, nonce string) string {
	payload := fmt.Sprintf("salt=%s&t=%d&r=%s&b=%s&q=", passportDSSalt, timestamp, nonce, body)
	sum := md5.Sum([]byte(payload))
	return fmt.Sprintf("%d,%s,%s", timestamp, nonce, hex.EncodeToString(sum[:]))
}

func passportExchangeHeaders(account config.Account, body []byte) (map[string]string, error) {
	nonceBytes := make([]byte, 3)
	if _, err := cryptorand.Read(nonceBytes); err != nil {
		return nil, fmt.Errorf("generate passport request nonce: %w", err)
	}
	lifecycleID, err := uuid.NewRandom()
	if err != nil {
		return nil, fmt.Errorf("generate passport lifecycle id: %w", err)
	}

	deviceHeaders := account.Device.Headers()
	return map[string]string{
		"Accept":               "application/json",
		"Content-Type":         "application/json",
		"User-Agent":           passportUserAgent,
		"DS":                   passportDS(body, time.Now().Unix(), hex.EncodeToString(nonceBytes)),
		"x-rpc-app_id":         common.AppIdMiyoushe,
		"x-rpc-app_version":    passportAppVersion,
		"x-rpc-client_type":    passportClientType,
		"x-rpc-game_biz":       passportGameBiz,
		"x-rpc-sys_version":    passportSystemVersion,
		"x-rpc-sdk_version":    passportSDKVersion,
		"x-rpc-account_version": passportSDKVersion,
		"x-rpc-lifecycle_id":   lifecycleID.String(),
		"x-rpc-device_id":      deviceHeaders["x-rpc-device_id"],
		"x-rpc-device_name":    deviceHeaders["x-rpc-device_name"],
		"x-rpc-device_model":   deviceHeaders["x-rpc-device_model"],
	}, nil
}

// GetCTokenBySToken exchanges a Passport V2 SToken for cookie_token_v2.
// The legacy getCookieAccountInfoBySToken endpoint was retired in November 2026.
func GetCTokenBySToken(account config.Account) (*GetCTokenBySTokenData, error) {
	if account.SToken == "" {
		return nil, fmt.Errorf("stoken is empty; please log in again")
	}
	if !strings.HasPrefix(account.SToken, "v2_") {
		return nil, fmt.Errorf("stoken is not a Passport V2 token; please log in again to obtain a v2_ stoken")
	}
	if account.Mid == "" {
		return nil, fmt.Errorf("mid is empty; Passport V2 token exchange requires mid, please log in again")
	}

	body, err := buildPassportExchangeBody(account.SToken, account.Mid, passportCookieTokenType)
	if err != nil {
		return nil, fmt.Errorf("marshal passport exchange request: %w", err)
	}
	headers, err := passportExchangeHeaders(account, body)
	if err != nil {
		return nil, err
	}

	req := resty.R().SetHeaders(headers).SetBody(string(body))
	data, err := common.ExecWithDS[*GetCTokenBySTokenData](req, "POST", passportExchangeURL, headers["DS"])
	if err != nil {
		return nil, fmt.Errorf("passport v2 cookie token exchange error: %w", err)
	}
	if data == nil || data.Token == nil || data.Token.Token == "" {
		return nil, fmt.Errorf("passport v2 cookie token exchange returned no token")
	}

	if data.UserInfo != nil {
		data.Uid = data.UserInfo.Aid
	}
	if data.Uid != "" && account.Uid != "" && data.Uid != account.Uid {
		return nil, fmt.Errorf("passport v2 exchange returned uid %s, expected %s", data.Uid, account.Uid)
	}
	if data.Uid == "" {
		data.Uid = account.Uid
	}
	data.CookieToken = data.Token.Token
	return data, nil
}

type GetLTokenBySTokenData struct {
	LToken string `json:"ltoken"`
}

// GetLTokenBySToken get ltoken v1 by stoken v2
// https://github.com/UIGF-org/mihoyo-api-collect/blob/3a9116ea538941cfead749572df1f364cb9f9c8d/hoyolab/user/token.md#%E9%80%9A%E8%BF%87stoken%E8%8E%B7%E5%8F%96ltokenv1
func GetLTokenBySToken(account config.Account) (*GetLTokenBySTokenData, error) {
	req := common.R(account.Device).SetCookies(common.SToken(account))
	return common.Exec[*GetLTokenBySTokenData](req, "GET", AddrTakumi+"/account/auth/api/getLTokenBySToken")
}
