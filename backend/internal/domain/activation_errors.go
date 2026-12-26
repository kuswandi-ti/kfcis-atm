package domain

import "errors"

var ErrActivationNotPrepared = errors.New("account is not prepared for activation")
var ErrAlreadyActivated = errors.New("account is already activated")
var ErrActivationCredentialInvalid = errors.New("activation credential invalid or expired")
var ErrActivationPrerequisite = errors.New("activation prerequisite is not satisfied")
var ErrActivationEmailDuplicate = errors.New("activation email is already in use")
var ErrActivationEmailMismatch = errors.New("activation email does not match account")
var ErrActivationPasswordInvalid = errors.New("temporary activation password is invalid")
