// api/response/codes.go
package response

// application level error codes
// frontend uses these to show right message in right language
const (
	// generic
	ErrCodeInternalServer = "INTERNAL_SERVER_ERROR"
	ErrCodeBadRequest     = "BAD_REQUEST"
	ErrCodeNotFound       = "NOT_FOUND"
	ErrCodeUnauthorized   = "UNAUTHORIZED"
	ErrCodeForbidden      = "FORBIDDEN"
	ErrCodeConflict       = "CONFLICT"
	ErrCodeValidation     = "VALIDATION_ERROR"

	// institution
	ErrCodeInstitutionNotFound      = "INSTITUTION_NOT_FOUND"
	ErrCodeInstitutionAlreadyExists = "INSTITUTION_ALREADY_EXISTS"
	ErrCodeInstitutionSuspended     = "INSTITUTION_SUSPENDED"
	ErrCodeInstitutionDeleted       = "INSTITUTION_DELETED"
	ErrCodeInstitutionCodeTaken     = "INSTITUTION_CODE_TAKEN"

	// branch
	ErrCodeBranchNotFound      = "BRANCH_NOT_FOUND"
	ErrCodeBranchAlreadyExists = "BRANCH_ALREADY_EXISTS"
	ErrCodeBranchSuspended     = "BRANCH_SUSPENDED"
	ErrCodeBranchDeleted       = "BRANCH_DELETED"

	// user
	ErrCodeUserNotFound      = "USER_NOT_FOUND"
	ErrCodeUserAlreadyExists = "USER_ALREADY_EXISTS"
	ErrCodeUserSuspended     = "USER_SUSPENDED"
	ErrCodeUserDeleted       = "USER_DELETED"
	ErrCodeEmailTaken        = "EMAIL_ALREADY_TAKEN"
	ErrCodePhoneTaken        = "PHONE_ALREADY_TAKEN"

	// roles
	ErrCodeRoleNotFound           = "ROLE_NOT_FOUND"
	ErrCodeRoleAlreadyAssigned    = "ROLE_ALREADY_ASSIGNED"
	ErrCodeCannotRevokeDefault    = "CANNOT_REVOKE_DEFAULT_ROLE"
	ErrCodeSystemRoleModify       = "SYSTEM_ROLE_CANNOT_BE_MODIFIED"
	ErrCodeSystemRoleDelete       = "SYSTEM_ROLE_CANNOT_BE_DELETED"
	ErrCodeUnauthorizedRoleAssign = "UNAUTHORIZED_ROLE_ASSIGN"
)
