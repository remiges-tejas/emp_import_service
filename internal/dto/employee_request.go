package dto

// UpdateEmployeeRequest is the JSON body for PATCH /api/employees/:id.
// Pointer fields allow partial updates — absent keys leave the column unchanged.
type UpdateEmployeeRequest struct {
	FirstName   *string `json:"first_name"   binding:"omitempty,min=1,max=100"`
	LastName    *string `json:"last_name"    binding:"omitempty,min=1,max=100"`
	CompanyName *string `json:"company_name" binding:"omitempty,min=1,max=200"`
	Address     *string `json:"address"      binding:"omitempty,min=1,max=255"`
	City        *string `json:"city"         binding:"omitempty,min=1,max=100"`
	County      *string `json:"county"       binding:"omitempty,min=1,max=100"`
	Postal      *string `json:"postal"       binding:"omitempty,min=1,max=20"`
	Phone       *string `json:"phone"        binding:"omitempty,min=1,max=30"`
	Email       *string `json:"email"        binding:"omitempty,email"`
	Web         *string `json:"web"          binding:"omitempty,url"`
}
