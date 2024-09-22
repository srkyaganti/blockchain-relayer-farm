package errors

import (
	"net/http"
)

type AppErrorCode struct {
	Code       string
	HttpStatus int
}

var (
	INTERNAL_SERVER_ERROR = AppErrorCode{
		Code:       "INTERNAL_SERVER_ERROR",
		HttpStatus: http.StatusInternalServerError,
	}
	BAD_REQUEST = AppErrorCode{
		Code:       "BAD_REQUEST",
		HttpStatus: http.StatusBadRequest,
	}
	NOT_FOUND = AppErrorCode{
		Code:       "NOT_FOUND",
		HttpStatus: http.StatusNotFound,
	}
	USER_NOT_FOUND = AppErrorCode{
		Code:       "USER_NOT_FOUND",
		HttpStatus: http.StatusNotFound,
	}
	JWT_EXPIRED = AppErrorCode{
		Code:       "JWT_EXPIRED",
		HttpStatus: http.StatusUnauthorized,
	}
	JWT_DECODE_ERROR = AppErrorCode{
		Code:       "JWT_DECODE_ERROR",
		HttpStatus: http.StatusUnauthorized,
	}
	DYNAMIC_WALLET_ERROR = AppErrorCode{
		Code:       "DYNAMIC_WALLET_ERROR",
		HttpStatus: http.StatusInternalServerError,
	}
	AIRDROP_FAILED = AppErrorCode{
		Code:       "AIRDROP_FAILED",
		HttpStatus: http.StatusInternalServerError,
	}
	INVALID_NETWORK = AppErrorCode{
		Code:       "INVALID_NETWORK",
		HttpStatus: http.StatusBadRequest,
	}
	INSUFFICIENT_GAS_TOKEN_BALANCE = AppErrorCode{
		Code:       "INSUFFICIENT_GAS_TOKEN_BALANCE",
		HttpStatus: http.StatusBadRequest,
	}
	ACQUIRING_LOCK_FAILED = AppErrorCode{
		Code:       "ACQUIRING_LOCK_FAILED",
		HttpStatus: http.StatusInternalServerError,
	}
	INVALID_NFT_IMAGE_SIZE = AppErrorCode{
		Code:       "INVALID_NFT_IMAGE_SIZE",
		HttpStatus: http.StatusBadRequest,
	}
	INVALID_REWARD_ID = AppErrorCode{
		Code:       "INVALID_REWARD_ID",
		HttpStatus: http.StatusBadRequest,
	}
	REWARD_NOT_IMPLEMENTED = AppErrorCode{
		Code:       "REWARD_NOT_IMPLEMENTED",
		HttpStatus: http.StatusInternalServerError,
	}
	INVALID_REWARD_GROUP = AppErrorCode{
		Code:       "INVALID_REWARD_GROUP",
		HttpStatus: http.StatusBadRequest,
	}
	REWARD_GROUP_NOT_IMPLEMENTED = AppErrorCode{
		Code:       "REWARD_GROUP_NOT_IMPLEMENTED",
		HttpStatus: http.StatusInternalServerError,
	}
)
