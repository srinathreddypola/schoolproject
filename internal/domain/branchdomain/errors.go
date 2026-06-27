package branchdomain

import "errors"

var (
	ErrBranchNotFound      = errors.New("branch not found")
	ErrBranchAlreadyExists = errors.New("branch already exists")
	ErrBranchCodeTaken     = errors.New("branch code already taken")
	ErrBranchSuspended     = errors.New("branch is suspended")
	ErrBranchDeleted       = errors.New("branch is deleted")
	ErrInvalidBranchID     = errors.New("invalid branch id")
	ErrInvalidBranchStatus = errors.New("invalid branch status")
)
