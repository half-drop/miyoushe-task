package job

import (
	"fmt"

	"github.com/starudream/go-lib/core/v2/slog"

	"github.com/starudream/miyoushe-task/api/common"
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
		// Since late 2026 the App SToken -> Cookie Token endpoint may reject
		// otherwise valid SToken credentials with retcode -464. Keep using an
		// already stored Cookie Token rather than blocking every scheduled sign-in.
		if common.IsRetCode(err, -464) && account.CToken != "" {
			slog.Warn("get ctoken returned -464; keep using the stored ctoken (automatic refresh is unavailable)")
			return account, nil
		}
		if common.IsRetCode(err, -464) {
			return account, fmt.Errorf("get ctoken error: %w; the App SToken-to-CToken endpoint returned -464 and no stored ctoken is available; re-authentication through the Miyoushe web QR login flow is required", err)
		}
		return account, fmt.Errorf("get ctoken error: %w", err)
	}
	account.CToken = res.CookieToken

	config.UpdateAccount(account.Phone, func(config.Account) config.Account { return account })
	err = config.Save()
	if err != nil {
		return account, fmt.Errorf("save account error: %w", err)
	}

	return account, nil
}
