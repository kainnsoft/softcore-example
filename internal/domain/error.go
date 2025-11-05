package domain

import "errors"

var ErrBasketNotCalled = errors.New("basket was not called")
var ErrOrderNotValid = errors.New("order not valid")

type InvalidArgumentError struct {
	Message string
}

func NewInvalidArgumentError(message string) *InvalidArgumentError {
	return &InvalidArgumentError{Message: message}
}

func (e *InvalidArgumentError) Error() string {
	return e.Message
}

type NotFoundError struct {
	Message string
}

func NewNotFoundError(message string) *NotFoundError {
	return &NotFoundError{Message: message}
}

func (e *NotFoundError) Error() string {
	return e.Message
}

type ComplexError struct {
	msg         string
	businessErr error
}

func NewComplexError(businessErr error, msg string) *ComplexError {
	return &ComplexError{msg: msg, businessErr: businessErr}
}

func (err *ComplexError) Error() string {
	return err.msg
}

func (err *ComplexError) BusinessError() error {
	return err.businessErr
}

type BasketFiscalPutError struct {
	PayResultMessage []byte
	StatusCode       int
}

func NewBasketFiscalPutError(message []byte, statusCode int) *BasketFiscalPutError {
	return &BasketFiscalPutError{
		PayResultMessage: message,
		StatusCode:       statusCode,
	}
}

func (e *BasketFiscalPutError) Error() string {
	return string(e.PayResultMessage)
}
