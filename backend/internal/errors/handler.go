package errors

import (
	"gin-demo/internal/code"
)

func HandleError(err error) *AppError {
	if err == nil {
		return nil
	}

	if IsNotFound(err) {
		return FromCode(code.InternalServerErrorCode).
			WithStatus(404).
			WithStack()
	}

	if IsDuplicateKey(err) {
		return FromCode(code.DatabaseErrorCode).
			WithStatus(409).
			WithStack()
	}

	return FromCode(code.InternalServerErrorCode).
		WithStack()
}

func WrapUserQueryError(err error, id string) *AppError {
	if err == nil {
		return nil
	}

	if IsNotFound(err) {
		return FromCodeWithFields(code.UserNotFoundCode, Fields{"user_id": id}).
			WithStack()
	}

	if IsTimeout(err) {
		return FromCodeWithFields(code.UserQueryTimeoutCode, Fields{"user_id": id}).
			WithStack()
	}

	if IsDatabaseError(err) {
		return FromCodeWithFields(code.UserQueryFailedCode, Fields{"user_id": id}).
			WithStack()
	}

	return FromCodeWithFields(code.UserQueryFailedCode, Fields{"user_id": id}).
		WithStack()
}

func WrapUserCreateError(err error, email string) *AppError {
	if err == nil {
		return nil
	}

	if IsDuplicateKey(err) {
		return FromCodeWithFields(code.UserEmailDuplicateCode, Fields{"email": email}).
			WithStack()
	}

	if IsValidationError(err) {
		return FromCode(code.UserValidationFailedCode).
			WithStack()
	}

	return FromCode(code.UserCreateFailedCode).
		WithStack()
}

func WrapUserUpdateError(err error, id string) *AppError {
	if err == nil {
		return nil
	}

	if IsNotFound(err) {
		return FromCodeWithFields(code.UserNotFoundCode, Fields{"user_id": id}).
			WithStack()
	}

	if IsDuplicateKey(err) {
		return FromCodeWithFields(code.UserEmailDuplicateCode, Fields{"user_id": id}).
			WithStack()
	}

	return FromCodeWithFields(code.UserUpdateFailedCode, Fields{"user_id": id}).
		WithStack()
}

func WrapUserDeleteError(err error, id string) *AppError {
	if err == nil {
		return nil
	}

	if IsNotFound(err) {
		return FromCodeWithFields(code.UserNotFoundCode, Fields{"user_id": id}).
			WithStack()
	}

	return FromCodeWithFields(code.UserDeleteFailedCode, Fields{"user_id": id}).
		WithStack()
}

func WrapProductQueryError(err error, id string) *AppError {
	if err == nil {
		return nil
	}

	if IsNotFound(err) {
		return FromCodeWithFields(code.ProductNotFoundCode, Fields{"product_id": id}).
			WithStack()
	}

	if IsTimeout(err) {
		return FromCodeWithFields(code.ProductNotFoundCode, Fields{"product_id": id}).
			WithStack()
	}

	return FromCodeWithFields(code.ProductCreateFailedCode, Fields{"product_id": id}).
		WithStack()
}

func WrapProductCreateError(err error, name string) *AppError {
	if err == nil {
		return nil
	}

	if IsDuplicateKey(err) {
		return FromCodeWithFields(code.ProductCreateFailedCode, Fields{"product_name": name}).
			WithStack()
	}

	return FromCode(code.ProductCreateFailedCode).
		WithStack()
}

func WrapProductUpdateError(err error, id string) *AppError {
	if err == nil {
		return nil
	}

	if IsNotFound(err) {
		return FromCodeWithFields(code.ProductNotFoundCode, Fields{"product_id": id}).
			WithStack()
	}

	return FromCodeWithFields(code.ProductUpdateFailedCode, Fields{"product_id": id}).
		WithStack()
}

func WrapProductDeleteError(err error, id string) *AppError {
	if err == nil {
		return nil
	}

	if IsNotFound(err) {
		return FromCodeWithFields(code.ProductNotFoundCode, Fields{"product_id": id}).
			WithStack()
	}

	return FromCodeWithFields(code.ProductDeleteFailedCode, Fields{"product_id": id}).
		WithStack()
}
