package model

import (
	"errors"
	"github.com/google/uuid"
)

type CompanyType string

const (
	Corporations       CompanyType = "Corporations"
	NonProfit          CompanyType = "NonProfit"
	Cooperative        CompanyType = "Cooperative"
	SoleProprietorship CompanyType = "Sole Proprietorship"
)

func (ct CompanyType) IsValid() bool {
	switch ct {
	case Corporations, NonProfit, Cooperative, SoleProprietorship:
		return true
	}
	return false
}

type Company struct {
	ID              uuid.UUID   `json:"id"`
	Name            string      `json:"name" validate:"required,max=15"`
	Description     *string     `json:"description,omitempty" validate:"omitempty,max=3000"`
	EmployeesAmount int         `json:"employees_amount" validate:"required"`
	Registered      bool        `json:"registered"`
	Type            CompanyType `json:"type" validate:"required"`
}

func (c *Company) Validate() error {
	if c.ID == uuid.Nil {
		return errors.New("id is required")
	}
	if c.Name == "" {
		return errors.New("name is required")
	}
	if len(c.Name) > 15 {
		return errors.New("name must be at most 15 characters")
	}
	if c.EmployeesAmount < 0 {
		return errors.New("employees amount must be non-negative")
	}
	if !c.Type.IsValid() {
		return errors.New("invalid company type")
	}
	if c.Description != nil && len(*c.Description) > 3000 {
		return errors.New("description must be at most 3000 characters")
	}
	return nil
}

func (c *Company) Patch(patch *CompanyPatch) error {
	if patch.Name != nil {
		if len(*patch.Name) > 15 {
			return errors.New("name must be at most 15 characters")
		}
		c.Name = *patch.Name
	}

	if patch.Description != nil {
		if len(*patch.Description) > 3000 {
			return errors.New("description must be at most 3000 characters")
		}
		c.Description = patch.Description
	}

	if patch.EmployeesAmount != nil {
		if *patch.EmployeesAmount < 0 {
			return errors.New("employees amount must be non-negative")
		}
		c.EmployeesAmount = *patch.EmployeesAmount
	}

	if patch.Registered != nil {
		c.Registered = *patch.Registered
	}

	if patch.Type != nil {
		if !patch.Type.IsValid() {
			return errors.New("invalid company type")
		}
		c.Type = *patch.Type
	}

	return nil
}

type CompanyPatch struct {
	Name            *string      `json:"name,omitempty" validate:"omitempty,max=15"`
	Description     *string      `json:"description,omitempty" validate:"omitempty,max=3000"`
	EmployeesAmount *int         `json:"employees_amount,omitempty"`
	Registered      *bool        `json:"registered,omitempty"`
	Type            *CompanyType `json:"type,omitempty"`
}
