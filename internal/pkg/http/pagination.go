package http

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

const defaultPageLimit = 10

type Pagination struct {
	Limit int64 `json:"limit" query:"limit" form:"limit"`
	Page  int64 `json:"page" query:"page" form:"page"`
}

func (p *Pagination) SetDefaults() {
	if p.Limit == 0 {
		p.Limit = defaultPageLimit
	}

	if p.Page <= 0 {
		p.Page = 1
	}
}

func (p *Pagination) Validate() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.Limit,
			validation.Min(10).Error("Количество должно быть положительным числом большим или равным 10."),
			validation.Max(100).Error("Количество не должно превышать 100."),
		),
		validation.Field(&p.Page,
			validation.Min(0).Error("Номер страницы должен быть положительным числом или 0."),
		),
	)
}
