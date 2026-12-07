package job

import (
	"errors"
	"fmt"

	"github.com/starudream/go-lib/core/v2/slog"

	"github.com/starudream/miyoushe-task/api/common"
	"github.com/starudream/miyoushe-task/api/miyoushe"
	"github.com/starudream/miyoushe-task/api/ocr"
	"github.com/starudream/miyoushe-task/config"
)

var ErrDMNotConfigured = errors.New("dm is not configured; set ttocr.key or rrocr.key to enable automatic GeeTest solving")

func Verify(account config.Account) (verification *common.Verification, _ error) {
	res, err := miyoushe.CreateVerification(account)
	if err != nil {
		return nil, fmt.Errorf("create verification error: %w", err)
	}

	verification, err = DM(res.Gt, res.Challenge)
	if err != nil {
		return nil, err
	}

	_, err = miyoushe.VerifyVerification(verification.Challenge, verification.Validate, account)
	if err != nil {
		return nil, fmt.Errorf("verify verification error: %w", err)
	}

	return verification, nil
}

func DM(gt, challenge string) (*common.Verification, error) {
	verification, err := dm(gt, challenge, config.C())
	if err != nil {
		return nil, fmt.Errorf("dm error: %w", err)
	}
	if verification == nil {
		return nil, ErrDMNotConfigured
	}
	slog.Info("verification code has been sent to dm and verify success")
	return verification, nil
}

func dmConfigured(cfg config.Config) bool {
	return cfg.TTOCR.Key != "" || cfg.RROCRKey != ""
}

func dm(gt, challenge string, cfg config.Config) (*common.Verification, error) {
	if !dmConfigured(cfg) {
		return nil, ErrDMNotConfigured
	}
	if tt := cfg.TT(); tt.Key != "" {
		slog.Info("attempt to dm using ttocr, please wait a moment")
		return ocr.TT(tt.Key, gt, challenge, common.RefererAct)
	}
	if key := cfg.RROCRKey; key != "" {
		slog.Info("attempt to dm using rrocr, please wait a moment")
		return ocr.RR(key, gt, challenge, common.RefererAct)
	}
	return nil, ErrDMNotConfigured
}
