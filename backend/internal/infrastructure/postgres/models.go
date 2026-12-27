package postgres

import (
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserModel struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email        string    `gorm:"size:255;uniqueIndex;not null"`
	PasswordHash string    `gorm:"type:text;not null"`
	FullName     string    `gorm:"size:255;not null"`
	Role         string    `gorm:"size:32;not null;default:manager"`
	IsActive     bool      `gorm:"not null;default:true"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (UserModel) TableName() string { return "users" }

func (m UserModel) ToDomain() domain.User {
	return domain.User{
		ID:           m.ID,
		Email:        m.Email,
		PasswordHash: m.PasswordHash,
		FullName:     m.FullName,
		Role:         domain.Role(m.Role),
		IsActive:     m.IsActive,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

func userModelFromDomain(u *domain.User) UserModel {
	return UserModel{
		ID:           u.ID,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		FullName:     u.FullName,
		Role:         string(u.Role),
		IsActive:     u.IsActive,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}

type CompanyModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	Name      string         `gorm:"size:255;index;not null"`
	Industry  string         `gorm:"size:120"`
	Website   string         `gorm:"size:255"`
	Phone     string         `gorm:"size:64"`
	Address   string         `gorm:"type:text"`
	Notes     string         `gorm:"type:text"`
	OwnerID   uuid.UUID      `gorm:"type:uuid;index;not null"`
	Owner     *UserModel     `gorm:"foreignKey:OwnerID"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (CompanyModel) TableName() string { return "companies" }

func (m CompanyModel) ToDomain(contactsCount, dealsCount int64) domain.Company {
	ownerName := ""
	if m.Owner != nil {
		ownerName = m.Owner.FullName
	}
	return domain.Company{
		ID:            m.ID,
		Name:          m.Name,
		Industry:      m.Industry,
		Website:       m.Website,
		Phone:         m.Phone,
		Address:       m.Address,
		Notes:         m.Notes,
		OwnerID:       m.OwnerID,
		OwnerName:     ownerName,
		ContactsCount: contactsCount,
		DealsCount:    dealsCount,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
	}
}

type ContactModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	FirstName string         `gorm:"size:120;not null"`
	LastName  string         `gorm:"size:120"`
	Email     string         `gorm:"size:255;index"`
	Phone     string         `gorm:"size:64"`
	Position  string         `gorm:"size:120"`
	CompanyID *uuid.UUID     `gorm:"type:uuid;index"`
	Company   *CompanyModel  `gorm:"foreignKey:CompanyID"`
	OwnerID   uuid.UUID      `gorm:"type:uuid;index;not null"`
	Owner     *UserModel     `gorm:"foreignKey:OwnerID"`
	Notes     string         `gorm:"type:text"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (ContactModel) TableName() string { return "contacts" }

func (m ContactModel) ToDomain() domain.Contact {
	companyName := ""
	if m.Company != nil {
		companyName = m.Company.Name
	}
	ownerName := ""
	if m.Owner != nil {
		ownerName = m.Owner.FullName
	}
	return domain.Contact{
		ID:          m.ID,
		FirstName:   m.FirstName,
		LastName:    m.LastName,
		Email:       m.Email,
		Phone:       m.Phone,
		Position:    m.Position,
		CompanyID:   m.CompanyID,
		CompanyName: companyName,
		OwnerID:     m.OwnerID,
		OwnerName:   ownerName,
		Notes:       m.Notes,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

type PipelineStageModel struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name        string    `gorm:"size:120;not null"`
	Slug        string    `gorm:"size:64;uniqueIndex;not null"`
	Position    int       `gorm:"not null"`
	Color       string    `gorm:"size:32;not null;default:#3b82f6"`
	Probability int       `gorm:"not null;default:0"`
	IsWon       bool      `gorm:"not null;default:false"`
	IsLost      bool      `gorm:"not null;default:false"`
}

func (PipelineStageModel) TableName() string { return "pipeline_stages" }

func (m PipelineStageModel) ToDomain() domain.PipelineStage {
	return domain.PipelineStage{
		ID:          m.ID,
		Name:        m.Name,
		Slug:        m.Slug,
		Position:    m.Position,
		Color:       m.Color,
		Probability: m.Probability,
		IsWon:       m.IsWon,
		IsLost:      m.IsLost,
	}
}

type DealModel struct {
	ID                uuid.UUID           `gorm:"type:uuid;primaryKey"`
	Title             string              `gorm:"size:255;not null"`
	Amount            float64             `gorm:"type:numeric(14,2);not null;default:0"`
	Currency          string              `gorm:"size:8;not null;default:USD"`
	StageID           uuid.UUID           `gorm:"type:uuid;index;not null"`
	Stage             *PipelineStageModel `gorm:"foreignKey:StageID"`
	Status            string              `gorm:"size:32;index;not null;default:open"`
	Probability       int                 `gorm:"not null;default:0"`
	ExpectedCloseDate *time.Time
	CompanyID         *uuid.UUID          `gorm:"type:uuid;index"`
	Company           *CompanyModel       `gorm:"foreignKey:CompanyID"`
	ContactID         *uuid.UUID          `gorm:"type:uuid;index"`
	Contact           *ContactModel       `gorm:"foreignKey:ContactID"`
	OwnerID           uuid.UUID           `gorm:"type:uuid;index;not null"`
	Owner             *UserModel          `gorm:"foreignKey:OwnerID"`
	Position          int                 `gorm:"not null;default:0"`
	Description       string              `gorm:"type:text"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         gorm.DeletedAt      `gorm:"index"`
}

func (DealModel) TableName() string { return "deals" }

func (m DealModel) ToDomain() domain.Deal {
	var stage *domain.PipelineStage
	if m.Stage != nil {
		s := m.Stage.ToDomain()
		stage = &s
	}
	companyName := ""
	if m.Company != nil {
		companyName = m.Company.Name
	}
	contactName := ""
	if m.Contact != nil {
		contactName = m.Contact.ToDomain().FullName()
	}
	ownerName := ""
	if m.Owner != nil {
		ownerName = m.Owner.FullName
	}
	return domain.Deal{
		ID:                m.ID,
		Title:             m.Title,
		Amount:            m.Amount,
		Currency:          m.Currency,
		StageID:           m.StageID,
		Stage:             stage,
		Status:            domain.DealStatus(m.Status),
		Probability:       m.Probability,
		ExpectedCloseDate: m.ExpectedCloseDate,
		CompanyID:         m.CompanyID,
		CompanyName:       companyName,
		ContactID:         m.ContactID,
		ContactName:       contactName,
		OwnerID:           m.OwnerID,
		OwnerName:         ownerName,
		Position:          m.Position,
		Description:       m.Description,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}

type TaskModel struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey"`
	Title        string         `gorm:"size:255;not null"`
	Description  string         `gorm:"type:text"`
	Status       string         `gorm:"size:32;index;not null;default:todo"`
	Priority     string         `gorm:"size:32;not null;default:medium"`
	DueDate      *time.Time     `gorm:"index"`
	RemindAt     *time.Time     `gorm:"index"`
	ReminderSent bool           `gorm:"not null;default:false"`
	EntityType   *string        `gorm:"size:32;index:idx_task_entity"`
	EntityID     *uuid.UUID     `gorm:"type:uuid;index:idx_task_entity"`
	AssigneeID   uuid.UUID      `gorm:"type:uuid;index;not null"`
	Assignee     *UserModel     `gorm:"foreignKey:AssigneeID"`
	CreatedByID  uuid.UUID      `gorm:"type:uuid;not null"`
	CompletedAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

func (TaskModel) TableName() string { return "tasks" }

func (m TaskModel) ToDomain() domain.Task {
	var entityType *domain.EntityType
	if m.EntityType != nil && *m.EntityType != "" {
		et := domain.EntityType(*m.EntityType)
		entityType = &et
	}
	assigneeName := ""
	if m.Assignee != nil {
		assigneeName = m.Assignee.FullName
	}
	return domain.Task{
		ID:           m.ID,
		Title:        m.Title,
		Description:  m.Description,
		Status:       domain.TaskStatus(m.Status),
		Priority:     domain.TaskPriority(m.Priority),
		DueDate:      m.DueDate,
		RemindAt:     m.RemindAt,
		ReminderSent: m.ReminderSent,
		EntityType:   entityType,
		EntityID:     m.EntityID,
		AssigneeID:   m.AssigneeID,
		AssigneeName: assigneeName,
		CreatedByID:  m.CreatedByID,
		CompletedAt:  m.CompletedAt,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

type ActivityModel struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey"`
	Type       string     `gorm:"size:32;not null"`
	EntityType string     `gorm:"size:32;index:idx_activity_entity;not null"`
	EntityID   uuid.UUID  `gorm:"type:uuid;index:idx_activity_entity;not null"`
	Title      string     `gorm:"size:255;not null"`
	Body       string     `gorm:"type:text"`
	AuthorID   uuid.UUID  `gorm:"type:uuid;not null"`
	Author     *UserModel `gorm:"foreignKey:AuthorID"`
	CreatedAt  time.Time  `gorm:"index"`
}

func (ActivityModel) TableName() string { return "activities" }

func (m ActivityModel) ToDomain() domain.Activity {
	authorName := ""
	if m.Author != nil {
		authorName = m.Author.FullName
	}
	return domain.Activity{
		ID:         m.ID,
		Type:       domain.ActivityType(m.Type),
		EntityType: domain.EntityType(m.EntityType),
		EntityID:   m.EntityID,
		Title:      m.Title,
		Body:       m.Body,
		AuthorID:   m.AuthorID,
		AuthorName: authorName,
		CreatedAt:  m.CreatedAt,
	}
}

type PaymentModel struct {
	ID              uuid.UUID     `gorm:"type:uuid;primaryKey"`
	DealID          *uuid.UUID    `gorm:"type:uuid;index"`
	Deal            *DealModel    `gorm:"foreignKey:DealID"`
	ContactID       *uuid.UUID    `gorm:"type:uuid;index"`
	Contact         *ContactModel `gorm:"foreignKey:ContactID"`
	Provider        string        `gorm:"size:32;not null;default:yookassa"`
	ExternalID      string        `gorm:"size:128;uniqueIndex;not null"`
	IdempotenceKey  string        `gorm:"size:128;uniqueIndex;not null"`
	Amount          float64       `gorm:"type:numeric(14,2);not null"`
	Currency        string        `gorm:"size:8;not null;default:RUB"`
	Status          string        `gorm:"size:32;index;not null;default:pending"`
	ConfirmationURL string        `gorm:"type:text"`
	Description     string        `gorm:"type:text"`
	PaidAt          *time.Time
	CreatedByID     uuid.UUID     `gorm:"type:uuid;not null"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (PaymentModel) TableName() string { return "payments" }

func (m PaymentModel) ToDomain() domain.Payment {
	dealTitle := ""
	if m.Deal != nil {
		dealTitle = m.Deal.Title
	}
	contactEmail := ""
	if m.Contact != nil {
		contactEmail = m.Contact.Email
	}
	return domain.Payment{
		ID:              m.ID,
		DealID:          m.DealID,
		DealTitle:       dealTitle,
		ContactID:       m.ContactID,
		ContactEmail:    contactEmail,
		Provider:        m.Provider,
		ExternalID:      m.ExternalID,
		IdempotenceKey:  m.IdempotenceKey,
		Amount:          m.Amount,
		Currency:        m.Currency,
		Status:          domain.PaymentStatus(m.Status),
		ConfirmationURL: m.ConfirmationURL,
		Description:     m.Description,
		PaidAt:          m.PaidAt,
		CreatedByID:     m.CreatedByID,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}
