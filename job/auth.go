package job

import (
	"fmt"

	"github.com/starudream/miyoushe-task/api/mihoyo"
	"github.com/starudream/miyoushe-task/api/miyoushe"
	"github.com/starudream/miyoushe-task/config"
)

func RefreshSTokenAuto(account config.Account) (config.Account, error) {
	_, err := miyoushe.GetUser("", account)
	if err != nil {
		if account.GToken == "" {
			return account, fmt.Errorf("get user error: %w", err)
		}
		return RefreshSToken(account)
	}
	return account, nil
}

func RefreshSToken(account config.Account) (config.Account, error) {
	res, err := mihoyo.GetSTokenByGToken(account)
	if err != nil {
		return account, fmt.Errorf("get stoken error: %w", err)
	}
	account.Mid = res.UserInfo.Mid
	account.SToken = res.Token.Token

	config.UpdateAccount(account.Phone, func(config.Account) config.Account { return account })
	err = config.Save()
	if err != nil {
		return account, fmt.Errorf("save account error: %w", err)
	}

	return account, nil
}

func RefreshCToken(account config.Account) (config.Account, error) {
	res, err := mihoyo.GetCTokenBySToken(account)
	if err != nil {
		return account, fmt.Errorf("get ctoken error: %w", err)
	}
	if res.Uid != "" {
		if account.Uid != "" && account.Uid != res.Uid {
			return account, fmt.Errorf("refreshed ctoken belongs to uid %s, expected %s", res.Uid, account.Uid)
		}
		account.Uid = res.Uid
	}
	if account.Uid == "" {
		return account, fmt.Errorf("account uid is empty after ctoken refresh")
	}
	if res.CookieToken == "" {
		return account, fmt.Errorf("ctoken refresh returned an empty cookie token")
	}
	account.CToken = res.CookieToken

	config.UpdateAccount(account.Phone, func(config.Account) config.Account { return account })
	err = config.Save()
	if err != nil {
		return account, fmt.Errorf("save account error: %w", err)
	}

	return account, nil
}
