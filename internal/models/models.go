package models

import (
	"time"
)

// Role represents user roles
type Role string

const (
	RoleAdmin    Role = "admin"
	RoleManager  Role = "manager"
	RoleEmployee Role = "employee"
)

// User represents a user in the system
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-"`
	Name      string    `gorm:"not null" json:"name"`
	Role      Role      `gorm:"type:varchar(20);not null;default:'employee'" json:"role"`
	CompanyID *uint     `json:"company_id,omitempty"`
	Company   *Company  `gorm:"foreignKey:CompanyID" json:"company,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Company represents a company (multi-tenant)
type Company struct {
	ID          uint         `gorm:"primaryKey" json:"id"`
	Name        string       `gorm:"not null" json:"name"`
	Description string       `json:"description,omitempty"`
	Departments []Department `gorm:"foreignKey:CompanyID" json:"departments,omitempty"`
	Employees   []Employee   `gorm:"foreignKey:CompanyID" json:"employees,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// Department represents a department within a company
type Department struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Name        string     `gorm:"not null" json:"name"`
	Description string     `json:"description,omitempty"`
	CompanyID   uint       `gorm:"not null;index" json:"company_id"`
	Company     Company    `gorm:"foreignKey:CompanyID" json:"company,omitempty"`
	Employees   []Employee `gorm:"foreignKey:DepartmentID" json:"employees,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Employee represents an employee
type Employee struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	FirstName    string     `gorm:"not null" json:"first_name"`
	LastName     string     `gorm:"not null" json:"last_name"`
	Email        string     `gorm:"uniqueIndex" json:"email"`
	Phone        string     `json:"phone,omitempty"`
	Position     string     `gorm:"not null" json:"position"`
	Salary       float64    `json:"salary,omitempty"`
	HireDate     time.Time  `json:"hire_date"`
	CompanyID    uint       `gorm:"not null;index" json:"company_id"`
	Company      Company    `gorm:"foreignKey:CompanyID" json:"company,omitempty"`
	DepartmentID *uint       `json:"department_id,omitempty"`
	Department   *Department `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// AuditLog represents audit trail entries
type AuditLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"not null;index" json:"user_id"`
	User       User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Action     string    `gorm:"not null" json:"action"`
	Resource   string    `gorm:"not null" json:"resource"`
	ResourceID uint      `json:"resource_id,omitempty"`
	Details     string    `gorm:"type:text" json:"details,omitempty"`
	IPAddress  string    `json:"ip_address,omitempty"`
	UserAgent  string    `json:"user_agent,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// TableName specifies the table name for AuditLog
func (AuditLog) TableName() string {
	return "audit_logs"
}
