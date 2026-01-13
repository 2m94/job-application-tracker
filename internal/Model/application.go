package model

type JobApplication struct {
	ID        string `json:"id"`
	UserID    string `json:"userId"`
	Company   string `json:"company"`
	Role      string `json:"role"`
	Status    string `json:"status"`
	Location  string `json:"location"`
	SalaryMin int    `json:"salaryMin"`
	SalaryMax int    `json:"salaryMax"`
	Notes     string `json:"notes"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}
