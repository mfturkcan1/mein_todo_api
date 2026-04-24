package api_error

import (
	"errors"
	"mein_todo_api/internal/api/middleware"
	"mein_todo_api/internal/api/validation"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrAuthUserEmailExists      = errors.New("user is exist with email")
	ErrAuthUserPhoneExists      = errors.New("user is exist with phone number")
	ErrAuthUserNotFound         = errors.New("user not found with credentials")
	ErrAuthCredentialsIncorrect = errors.New("user credentials are incorrect")
	ErrDb                       = errors.New("db is not responding")
	ErrMailSend                 = errors.New("mail could not be send")
	ErrMailStatus               = errors.New("mail status failed")
	ErrWrongPasswordTrial       = errors.New("wrong trial expired")
	ErrInvalidPayload           = errors.New("invalid payload")
	ErrCompanyTaxNumberExists   = errors.New("company tax number exists")
	ErrInvalidToken             = errors.New("invalid token")
	ErrForbidden                = errors.New("forbidden action")
	ErrTooManyRequests          = errors.New("too many requests")
	ErrInvalidImageName         = errors.New("invalid image name")
	ErrInvalidParams            = errors.New("invalid params")
	ErrVerificationCodeNotFound = errors.New("verification code not found")
	ErrVerificationInvalid      = errors.New("verification invalid")
	ErrResourceNotFound         = errors.New("resource not found")
	ErrAuthUserGovernmentExists = errors.New("user is exist with government number")
	ErrEmailVerificationNeeded  = errors.New("email verification needed")
	ErrPhoneVerificationNeeded  = errors.New("phone verification needed")
	ErrAccountIsNotActive       = errors.New("account is not active")
	ErrAlreadyVerified          = errors.New("already verified")
	ErrOldPasswordInvalid       = errors.New("old password invalid")
	ErrSmsSendFailure           = errors.New("sms send failure")
	ErrOAuthEmail               = errors.New("an account with this email already exists. please log in using your password or link your Google account from your profile settings")
	ErrOAuthSetPassword         = errors.New("set a password for your google account")
	ErrUserFavoriteExists       = errors.New("user is exist with favorite packet")
	ErrInvalidFileExtensionType = errors.New("invalid file extension type")
)

const (
	CodeAuthUserEmailExists = iota + 1
	CodeAuthUserPhoneExists
	CodeAuthUserNotFound
	CodeAuthCredentialsIncorrect
	CodeDbError
	CodeMailSendError
	CodeMailStatusError
	CodeWrongPasswordTrial
	CodeInvalidPayload
	CodeCompanyTaxNumberExists
	CodeErrJWTInvalid
	CodeErrJWTMissing
	CodeErrValidation
	CodeErrForbidden
	CodeErrTooManyRequests
	CodeErrInvalidImageName
	CodeErrInvalidParams
	CodeErrVerificationCodeNotFound
	CodeErrVerificationInvalid
	CodeErrResourceNotFound
	CodeErrAuthUserGovernmentExists
	CodeErrEmailVerificationNeeded
	CodeErrPhoneVerificationNeeded
	CodeErrAccountIsNotActive
	CodeErrAlreadyVerified
	CodeErrOldPasswordInvalid
	CodeErrSmsSendFailure
	CodeErrOAuthEmail
)

var errorRegistry = map[error]ErrorMeta{
	ErrAuthUserEmailExists:      {Code: CodeAuthUserEmailExists, Status: http.StatusConflict},
	ErrAuthUserPhoneExists:      {Code: CodeAuthUserPhoneExists, Status: http.StatusConflict},
	ErrAuthUserGovernmentExists: {Code: CodeErrAuthUserGovernmentExists, Status: http.StatusConflict},
	ErrAuthUserNotFound:         {Code: CodeAuthUserNotFound, Status: http.StatusNotFound},
	ErrAuthCredentialsIncorrect: {Code: CodeAuthCredentialsIncorrect, Status: http.StatusUnauthorized},
	ErrDb:                       {Code: CodeDbError, Status: http.StatusServiceUnavailable},
	ErrMailSend:                 {Code: CodeMailSendError, Status: http.StatusInternalServerError},
	ErrMailStatus:               {Code: CodeMailStatusError, Status: http.StatusBadGateway},
	ErrWrongPasswordTrial:       {Code: CodeWrongPasswordTrial, Status: http.StatusTooManyRequests},
	ErrInvalidPayload:           {Code: CodeInvalidPayload, Status: http.StatusBadRequest},
	ErrCompanyTaxNumberExists:   {Code: CodeCompanyTaxNumberExists, Status: http.StatusBadRequest},
	middleware.ErrJWTInvalid:    {Code: CodeErrJWTInvalid, Status: http.StatusUnauthorized},
	middleware.ErrJWTMissing:    {Code: CodeErrJWTMissing, Status: http.StatusBadRequest},

	// JWT packet server_errors
	jwt.ErrInvalidKey:            {Code: CodeErrValidation, Status: http.StatusUnauthorized},
	jwt.ErrInvalidKeyType:        {Code: CodeErrValidation, Status: http.StatusUnauthorized},
	jwt.ErrHashUnavailable:       {Code: CodeErrValidation, Status: http.StatusUnauthorized},
	jwt.ErrTokenMalformed:        {Code: CodeErrValidation, Status: http.StatusUnauthorized},
	jwt.ErrTokenUnverifiable:     {Code: CodeErrValidation, Status: http.StatusUnauthorized},
	jwt.ErrTokenSignatureInvalid: {Code: CodeErrValidation, Status: http.StatusUnauthorized},
	jwt.ErrTokenInvalidAudience:  {Code: CodeErrValidation, Status: http.StatusUnauthorized},
	jwt.ErrTokenExpired:          {Code: CodeErrValidation, Status: http.StatusUnauthorized},
	jwt.ErrTokenUsedBeforeIssued: {Code: CodeErrValidation, Status: http.StatusUnauthorized},
	jwt.ErrTokenInvalidIssuer:    {Code: CodeErrValidation, Status: http.StatusUnauthorized},
	jwt.ErrTokenNotValidYet:      {Code: CodeErrValidation, Status: http.StatusUnauthorized},
	jwt.ErrTokenInvalidId:        {Code: CodeErrValidation, Status: http.StatusUnauthorized},
	jwt.ErrTokenInvalidClaims:    {Code: CodeErrValidation, Status: http.StatusUnauthorized},

	ErrForbidden:                {Code: CodeErrForbidden, Status: http.StatusForbidden},
	ErrTooManyRequests:          {Code: CodeErrTooManyRequests, Status: http.StatusTooManyRequests},
	ErrInvalidImageName:         {Code: CodeErrInvalidImageName, Status: http.StatusBadRequest},
	ErrInvalidParams:            {Code: CodeErrInvalidParams, Status: http.StatusBadRequest},
	ErrVerificationCodeNotFound: {Code: CodeErrVerificationCodeNotFound, Status: http.StatusBadRequest},
	ErrVerificationInvalid:      {Code: CodeErrVerificationInvalid, Status: http.StatusBadRequest},
	ErrResourceNotFound:         {Code: CodeErrResourceNotFound, Status: http.StatusNotFound},

	ErrEmailVerificationNeeded: {Code: CodeErrEmailVerificationNeeded, Status: http.StatusForbidden},
	ErrPhoneVerificationNeeded: {Code: CodeErrPhoneVerificationNeeded, Status: http.StatusForbidden},
	ErrAccountIsNotActive:      {Code: CodeErrAccountIsNotActive, Status: http.StatusForbidden},
	ErrAlreadyVerified:         {Code: CodeErrAlreadyVerified, Status: http.StatusBadRequest},
	ErrOldPasswordInvalid:      {Code: CodeErrOldPasswordInvalid, Status: http.StatusBadRequest},
	ErrSmsSendFailure:          {Code: CodeErrSmsSendFailure, Status: http.StatusInternalServerError},
	ErrOAuthEmail:              {Code: CodeErrOAuthEmail, Status: http.StatusBadRequest},
}

type ErrorMeta struct {
	Code   int
	Status int
}

func GetCodeStatusFromError(err error) (int, int, validation.FieldErrors) {
	var fe validation.FieldErrors
	if errors.As(err, &fe) {
		return CodeErrValidation, http.StatusBadRequest, fe
	}

	meta, ok := errorRegistry[err]

	if !ok {
		return -1, http.StatusInternalServerError, nil
	}

	return meta.Code, meta.Status, nil
}
