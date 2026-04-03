package errors

import (
	"net/http"
)

type ErrorCode struct {
	code    string
	message string
}

func (e *ErrorCode) Code() string {
	return e.code
}

func (e *ErrorCode) Message() string {
	return e.message
}

func newErrorCode(code, message string) *ErrorCode {
	return &ErrorCode{
		code:    code,
		message: message,
	}
}

type AppErrCode int

const (
	UnexpectedError AppErrCode = iota
	DbFetchError
	DbWriteError
	DbDataNotAvailable
	DuplicateEntryError

	InvalidCredentials
	TokenExpired
	TokenInvalid
	TokenGenerationFailed
	RefreshTokenNotFound
	RefreshTokenExpired
	PasswordHashFailed
	MissingAuthHeader
	InvalidAuthHeader

	UserNotFound
	UserAlreadyExists
	UserEmailExists
	UserInactive
	InvalidUserStatus
	InvalidUserRole
	UserBadRequest

	RecordNotFound
	RecordBadRequest
	RecordValidationError
	InvalidRecordType
	InvalidRecordCategory

	PermissionDenied
	InsufficientRole

	FieldValidationFailed
	InvalidRequestBody
	InvalidPathParam
	InvalidQueryParam

	RateLimitExceeded
)

var appErrToErrorCode = map[AppErrCode]*ErrorCode{
	UnexpectedError:       newErrorCode("FD_IE_01", "An unexpected error occurred"),
	DbFetchError:          newErrorCode("FD_IE_02", "Error fetching data"),
	DbWriteError:          newErrorCode("FD_IE_03", "Error writing data"),
	TokenGenerationFailed: newErrorCode("FD_IE_04", "Failed to generate token"),
	PasswordHashFailed:    newErrorCode("FD_IE_05", "Failed to hash password"),

	DbDataNotAvailable:   newErrorCode("FD_NA_01", "Data not found"),
	UserNotFound:         newErrorCode("FD_NA_02", "User not found"),
	RecordNotFound:       newErrorCode("FD_NA_03", "Record not found"),
	RefreshTokenNotFound: newErrorCode("FD_NA_04", "Refresh token not found or expired"),

	FieldValidationFailed: newErrorCode("FD_VE_01", "Field validation failed"),
	InvalidRequestBody:    newErrorCode("FD_VE_02", "Invalid request body"),
	InvalidPathParam:      newErrorCode("FD_VE_03", "Invalid path parameter"),
	InvalidQueryParam:     newErrorCode("FD_VE_04", "Invalid query parameter"),
	InvalidCredentials:    newErrorCode("FD_VE_05", "Invalid email or password"),
	UserEmailExists:       newErrorCode("FD_VE_06", "User with this email already exists"),
	UserAlreadyExists:     newErrorCode("FD_VE_07", "User already exists"),
	InvalidUserStatus:     newErrorCode("FD_VE_08", "Invalid user status"),
	InvalidUserRole:       newErrorCode("FD_VE_09", "Invalid user role"),
	RecordBadRequest:      newErrorCode("FD_VE_10", "Bad request for record"),
	RecordValidationError: newErrorCode("FD_VE_11", "Record validation error"),
	InvalidRecordType:     newErrorCode("FD_VE_12", "Invalid record type"),
	InvalidRecordCategory: newErrorCode("FD_VE_13", "Invalid record category"),
	UserBadRequest:        newErrorCode("FD_VE_14", "Bad request for user"),
	DuplicateEntryError:   newErrorCode("FD_VE_15", "Duplicate entry"),

	TokenExpired:        newErrorCode("FD_AU_01", "Token has expired"),
	TokenInvalid:        newErrorCode("FD_AU_02", "Invalid token"),
	MissingAuthHeader:   newErrorCode("FD_AU_03", "Missing Authorization header"),
	InvalidAuthHeader:   newErrorCode("FD_AU_04", "Invalid Authorization header format"),
	RefreshTokenExpired: newErrorCode("FD_AU_05", "Refresh token has expired"),

	PermissionDenied: newErrorCode("FD_FB_01", "Permission denied"),
	InsufficientRole: newErrorCode("FD_FB_02", "Insufficient role for this action"),
	UserInactive:     newErrorCode("FD_FB_03", "User account is inactive"),

	RateLimitExceeded: newErrorCode("FD_RL_01", "Rate limit exceeded, please try again later"),
}

type AppError interface {
	error
	HttpCode() int
	ErrorCode() string
	Err() error
}

type appError struct {
	httpCode  int
	errorCode string
	message   string
	err       error
}

func GetErrorCode(code AppErrCode) *ErrorCode {
	errCode, _ := appErrToErrorCode[code]
	return errCode
}

func newAppError(httpCode int, errorCode AppErrCode, msg string, err error) *appError {
	errCode, exists := appErrToErrorCode[errorCode]
	if !exists {
		errCode = appErrToErrorCode[UnexpectedError]
	}
	if msg == "" {
		msg = errCode.Message()
	}
	return &appError{
		httpCode:  httpCode,
		errorCode: errCode.Code(),
		message:   msg,
		err:       err,
	}
}

type NotFoundError struct{ *appError }
type ValidationError struct{ *appError }
type forbiddenError struct{ *appError }
type unauthorisedError struct{ *appError }
type InternalError struct{ *appError }
type BadRequestError struct{ *appError }
type TooManyRequestsError struct{ *appError }

func (e *appError) Error() string   { return e.message }
func (e *appError) HttpCode() int   { return e.httpCode }
func (e *appError) Err() error      { return e.err }
func (e *appError) ErrorCode() string { return e.errorCode }

// --- 401 Unauthorized ---

func UnauthorisedErrorWithCode(code AppErrCode) AppError {
	return UnauthorisedErrorWithCodeMsgErr(code, "", nil)
}

func UnauthorisedErrorWithCodeErr(code AppErrCode, err error) AppError {
	return UnauthorisedErrorWithCodeMsgErr(code, "", err)
}

func UnauthorisedErrorWithCodeMsg(code AppErrCode, msg string) AppError {
	return UnauthorisedErrorWithCodeMsgErr(code, msg, nil)
}

func UnauthorisedErrorWithCodeMsgErr(code AppErrCode, msg string, err error) AppError {
	return &unauthorisedError{appError: newAppError(http.StatusUnauthorized, code, msg, err)}
}

// --- 403 Forbidden ---

func ForbiddenErrorWithCode(code AppErrCode) AppError {
	return ForbiddenErrorWithCodeMsgErr(code, "", nil)
}

func ForbiddenErrorWithCodeErr(code AppErrCode, err error) AppError {
	return ForbiddenErrorWithCodeMsgErr(code, "", err)
}

func ForbiddenErrorWithCodeMsg(code AppErrCode, msg string) AppError {
	return ForbiddenErrorWithCodeMsgErr(code, msg, nil)
}

func ForbiddenErrorWithCodeMsgErr(code AppErrCode, msg string, err error) AppError {
	return &forbiddenError{appError: newAppError(http.StatusForbidden, code, msg, err)}
}

// --- 404 Not Found ---

func NotFoundErrorWithCode(code AppErrCode) AppError {
	return NotFoundErrorWithCodeMsgErr(code, "", nil)
}

func NotFoundErrorWithCodeErr(code AppErrCode, err error) AppError {
	return NotFoundErrorWithCodeMsgErr(code, "", err)
}

func NotFoundErrorWithCodeMsg(code AppErrCode, msg string) AppError {
	return NotFoundErrorWithCodeMsgErr(code, msg, nil)
}

func NotFoundErrorWithCodeMsgErr(code AppErrCode, msg string, err error) AppError {
	return &NotFoundError{appError: newAppError(http.StatusNotFound, code, msg, err)}
}

// --- 400 Validation Error ---

func ValidationErrorWithCode(code AppErrCode) AppError {
	return ValidationErrorWithCodeMsgErr(code, "", nil)
}

func ValidationErrorWithCodeErr(code AppErrCode, err error) AppError {
	return ValidationErrorWithCodeMsgErr(code, err.Error(), err)
}

func ValidationErrorWithCodeMsg(code AppErrCode, msg string) AppError {
	return ValidationErrorWithCodeMsgErr(code, msg, nil)
}

func ValidationErrorWithCodeMsgErr(code AppErrCode, msg string, err error) AppError {
	return &ValidationError{appError: newAppError(http.StatusBadRequest, code, msg, err)}
}

// --- 500 Internal Server Error ---

func InternalErrorWithCode(code AppErrCode) AppError {
	return InternalErrorWithCodeMsgErr(code, "", nil)
}

func InternalErrorWithCodeErr(code AppErrCode, err error) AppError {
	return InternalErrorWithCodeMsgErr(code, "", err)
}

func InternalErrorWithCodeMsg(code AppErrCode, msg string) AppError {
	return InternalErrorWithCodeMsgErr(code, msg, nil)
}

func InternalErrorWithCodeMsgErr(code AppErrCode, msg string, err error) AppError {
	return &InternalError{appError: newAppError(http.StatusInternalServerError, code, msg, err)}
}

// --- 400 Bad Request ---

func BadRequestErrorWithCodeMsg(code AppErrCode, msg string) AppError {
	return BadRequestErrorWithCodeMsgErr(code, msg, nil)
}

func BadRequestErrorWithCodeErr(code AppErrCode, err error) AppError {
	return BadRequestErrorWithCodeMsgErr(code, err.Error(), err)
}

func BadRequestErrorWithCodeMsgErr(code AppErrCode, msg string, err error) AppError {
	return &BadRequestError{appError: newAppError(http.StatusBadRequest, code, msg, err)}
}

// --- 429 Too Many Requests ---

func TooManyRequestsErrorWithCode(code AppErrCode) AppError {
	return TooManyRequestsWithCodeMsgErr(code, "", nil)
}

func TooManyRequestsWithCodeMsg(code AppErrCode, msg string) AppError {
	return TooManyRequestsWithCodeMsgErr(code, msg, nil)
}

func TooManyRequestsWithCodeMsgErr(code AppErrCode, msg string, err error) AppError {
	return &TooManyRequestsError{appError: newAppError(http.StatusTooManyRequests, code, msg, err)}
}
