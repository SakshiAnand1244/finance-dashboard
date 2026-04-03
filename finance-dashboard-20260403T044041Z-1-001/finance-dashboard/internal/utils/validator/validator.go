package validator

import (
	"finance-dashboard/internal/utils"
	"finance-dashboard/internal/utils/constants"
	"sync"

	"github.com/go-playground/validator/v10"
)

var v *validator.Validate
var once sync.Once

func InitValidator() {
	once.Do(func() {
		v = validator.New()
		registerCustomValidations(v)
	})
}

func Validate(i interface{}) error {
	return v.Struct(i)
}

func registerCustomValidations(v *validator.Validate) {
	v.RegisterValidation("record_type", validateRecordType)
	v.RegisterValidation("record_category", validateRecordCategory)
	v.RegisterValidation("user_role", validateUserRole)
	v.RegisterValidation("user_status", validateUserStatus)
}

func validateRecordType(fl validator.FieldLevel) bool {
	return utils.IsValidRecordType(constants.RecordType(fl.Field().String()))
}

func validateRecordCategory(fl validator.FieldLevel) bool {
	return utils.IsValidRecordCategory(constants.RecordCategory(fl.Field().String()))
}

func validateUserRole(fl validator.FieldLevel) bool {
	return utils.IsValidRole(constants.Role(fl.Field().String()))
}

func validateUserStatus(fl validator.FieldLevel) bool {
	s := constants.Status(fl.Field().String())
	return s == constants.StatusActive || s == constants.StatusInactive
}
