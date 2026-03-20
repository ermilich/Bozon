package bll

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var passwordASCIIPattern = regexp.MustCompile(`^[\x20-\x7E]+$`)

var PasswordRules = []validation.Rule{
	validation.Required,
	validation.RuneLength(8, 100),
	validation.Match(passwordASCIIPattern).Error("must contain only Latin letters, digits, and symbols"),
}
