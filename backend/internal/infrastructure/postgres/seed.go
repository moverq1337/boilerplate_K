package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SeedDemoData populates realistic CRM demo records idempotently if users table is empty.
func SeedDemoData(ctx context.Context, db *gorm.DB, hasher domain.PasswordHasher) (bool, error) {
	if err := EnsureDefaultStages(db); err != nil {
		return false, err
	}

	var userCount int64
	if err := db.WithContext(ctx).Model(&UserModel{}).Count(&userCount).Error; err != nil {
		return false, err
	}
	if userCount > 0 {
		return false, nil
	}

	adminHash, err := hasher.Hash("Admin123!")
	if err != nil {
		return false, err
	}
	managerHash, err := hasher.Hash("Manager123!")
	if err != nil {
		return false, err
	}
	viewerHash, err := hasher.Hash("Viewer123!")
	if err != nil {
		return false, err
	}

	now := time.Now().UTC()
	adminID := uuid.New()
	managerID := uuid.New()
	viewerID := uuid.New()

	users := []UserModel{
		{ID: adminID, Email: "admin@crm.local", PasswordHash: adminHash, FullName: "Алексей Смирнов", Role: string(domain.RoleAdmin), IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: managerID, Email: "manager@crm.local", PasswordHash: managerHash, FullName: "Мария Козлова", Role: string(domain.RoleManager), IsActive: true, CreatedAt: now, UpdatedAt: now},
		{ID: viewerID, Email: "viewer@crm.local", PasswordHash: viewerHash, FullName: "Иван Петров", Role: string(domain.RoleViewer), IsActive: true, CreatedAt: now, UpdatedAt: now},
	}
	if err := db.WithContext(ctx).Create(&users).Error; err != nil {
		return false, fmt.Errorf("seed users: %w", err)
	}

	var stageModels []PipelineStageModel
	if err := db.WithContext(ctx).Order("position ASC").Find(&stageModels).Error; err != nil {
		return false, err
	}
	stageBySlug := make(map[string]PipelineStageModel, len(stageModels))
	for _, s := range stageModels {
		stageBySlug[s.Slug] = s
	}

	c1, c2, c3, c4 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	companies := []CompanyModel{
		{ID: c1, Name: "Nordic Cloud Labs", Industry: "SaaS / Cloud", Website: "https://nordiccloud.example", Phone: "+7 495 100-20-30", Address: "Москва, Пресненская наб., 12", Notes: "Интересует корпоративная подписка на 200 мест", OwnerID: managerID, CreatedAt: now.Add(-14 * 24 * time.Hour), UpdatedAt: now},
		{ID: c2, Name: "Vektor Logistics", Industry: "Логистика", Website: "https://vektor-log.example", Phone: "+7 812 330-45-10", Address: "Санкт-Петербург, Невский пр., 55", Notes: "Региональная сеть складов, нужна интеграция с ERP", OwnerID: managerID, CreatedAt: now.Add(-10 * 24 * time.Hour), UpdatedAt: now},
		{ID: c3, Name: "FinPulse Group", Industry: "FinTech", Website: "https://finpulse.example", Phone: "+7 495 777-88-99", Address: "Москва, ул. Тверская, 7", Notes: "Высокие требования к безопасности и SLA", OwnerID: adminID, CreatedAt: now.Add(-7 * 24 * time.Hour), UpdatedAt: now},
		{ID: c4, Name: "GreenRetail Systems", Industry: "E-Commerce", Website: "https://greenretail.example", Phone: "+7 495 555-12-34", Address: "Казань, ул. Баумана, 21", Notes: "Сезонный пик в Q4", OwnerID: managerID, CreatedAt: now.Add(-3 * 24 * time.Hour), UpdatedAt: now},
	}
	if err := db.WithContext(ctx).Create(&companies).Error; err != nil {
		return false, fmt.Errorf("seed companies: %w", err)
	}

	ct1, ct2, ct3, ct4, ct5 := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	contacts := []ContactModel{
		{ID: ct1, FirstName: "Елена", LastName: "Волкова", Email: "e.volkova@nordiccloud.example", Phone: "+7 916 200-11-22", Position: "VP of Operations", CompanyID: &c1, OwnerID: managerID, Notes: "Основное ЛПР по проекту", CreatedAt: now.Add(-12 * 24 * time.Hour), UpdatedAt: now},
		{ID: ct2, FirstName: "Дмитрий", LastName: "Соколов", Email: "d.sokolov@nordiccloud.example", Phone: "+7 916 200-11-23", Position: "CTO", CompanyID: &c1, OwnerID: managerID, Notes: "Отвечает за техревью API", CreatedAt: now.Add(-11 * 24 * time.Hour), UpdatedAt: now},
		{ID: ct3, FirstName: "Олег", LastName: "Морозов", Email: "morozov@vektor-log.example", Phone: "+7 921 444-55-66", Position: "Директор по развитию", CompanyID: &c2, OwnerID: managerID, Notes: "Предпочитает созвоны утром", CreatedAt: now.Add(-9 * 24 * time.Hour), UpdatedAt: now},
		{ID: ct4, FirstName: "Анна", LastName: "Лебедева", Email: "lebedeva@finpulse.example", Phone: "+7 903 777-10-10", Position: "Head of Procurement", CompanyID: &c3, OwnerID: adminID, Notes: "Согласовывает договор и NDA", CreatedAt: now.Add(-6 * 24 * time.Hour), UpdatedAt: now},
		{ID: ct5, FirstName: "Сергей", LastName: "Кузнецов", Email: "kuznetsov@greenretail.example", Phone: "+7 917 888-22-33", Position: "Коммерческий директор", CompanyID: &c4, OwnerID: managerID, Notes: "Запросил пилот на 1 месяц", CreatedAt: now.Add(-2 * 24 * time.Hour), UpdatedAt: now},
	}
	if err := db.WithContext(ctx).Create(&contacts).Error; err != nil {
		return false, fmt.Errorf("seed contacts: %w", err)
	}

	inDays := func(d int) *time.Time {
		t := now.Add(time.Duration(d) * 24 * time.Hour)
		return &t
	}

	d1, d2, d3, d4, d5, d6 := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	deals := []DealModel{
		{ID: d1, Title: "Годовая лицензия Enterprise (200 мест)", Amount: 48000, Currency: "USD", StageID: stageBySlug["negotiation"].ID, Status: string(domain.DealStatusOpen), Probability: 80, ExpectedCloseDate: inDays(7), CompanyID: &c1, ContactID: &ct1, OwnerID: managerID, Position: 0, Description: "Финальное согласование скидки за предоплату", CreatedAt: now.Add(-10 * 24 * time.Hour), UpdatedAt: now},
		{ID: d2, Title: "Внедрение CRM + интеграция с ERP", Amount: 32500, Currency: "USD", StageID: stageBySlug["proposal"].ID, Status: string(domain.DealStatusOpen), Probability: 60, ExpectedCloseDate: inDays(14), CompanyID: &c2, ContactID: &ct3, OwnerID: managerID, Position: 0, Description: "Отправлено КП на 3 этапа внедрения", CreatedAt: now.Add(-8 * 24 * time.Hour), UpdatedAt: now},
		{ID: d3, Title: "Выделенный кластер и аудит безопасности", Amount: 75000, Currency: "USD", StageID: stageBySlug["won"].ID, Status: string(domain.DealStatusWon), Probability: 100, ExpectedCloseDate: inDays(-2), CompanyID: &c3, ContactID: &ct4, OwnerID: adminID, Position: 0, Description: "Контракт подписан, счет оплачен", CreatedAt: now.Add(-15 * 24 * time.Hour), UpdatedAt: now.Add(-2 * 24 * time.Hour)},
		{ID: d4, Title: "Пилот для отдела продаж (30 мест)", Amount: 12000, Currency: "USD", StageID: stageBySlug["qualified"].ID, Status: string(domain.DealStatusOpen), Probability: 30, ExpectedCloseDate: inDays(21), CompanyID: &c4, ContactID: &ct5, OwnerID: managerID, Position: 0, Description: "Провели демо, уточняем список интеграций", CreatedAt: now.Add(-3 * 24 * time.Hour), UpdatedAt: now},
		{ID: d5, Title: "Расширение модулей аналитики BI", Amount: 19500, Currency: "USD", StageID: stageBySlug["lead"].ID, Status: string(domain.DealStatusOpen), Probability: 10, ExpectedCloseDate: inDays(30), CompanyID: &c1, ContactID: &ct2, OwnerID: managerID, Position: 0, Description: "Входящий запрос на кастомные отчеты", CreatedAt: now.Add(-1 * 24 * time.Hour), UpdatedAt: now},
		{ID: d6, Title: "Миграция legacy-базы филиала", Amount: 14000, Currency: "USD", StageID: stageBySlug["lost"].ID, Status: string(domain.DealStatusLost), Probability: 0, ExpectedCloseDate: inDays(-5), CompanyID: &c2, ContactID: &ct3, OwnerID: adminID, Position: 0, Description: "Проект заморожен до следующего квартала", CreatedAt: now.Add(-20 * 24 * time.Hour), UpdatedAt: now.Add(-5 * 24 * time.Hour)},
	}
	if err := db.WithContext(ctx).Create(&deals).Error; err != nil {
		return false, fmt.Errorf("seed deals: %w", err)
	}

	dealType := string(domain.EntityDeal)
	contactType := string(domain.EntityContact)
	companyType := string(domain.EntityCompany)
	overdue := now.Add(-18 * time.Hour)
	soon := now.Add(4 * time.Hour)
	completedAt := now.Add(-24 * time.Hour)

	tasks := []TaskModel{
		{ID: uuid.New(), Title: "Согласовать финальный договор с Nordic Cloud", Description: "Отправить правки юристов по SLA", Status: string(domain.TaskStatusInProgress), Priority: string(domain.TaskPriorityHigh), DueDate: &soon, RemindAt: inDays(1), EntityType: &dealType, EntityID: &d1, AssigneeID: managerID, CreatedByID: adminID, CreatedAt: now.Add(-2 * 24 * time.Hour), UpdatedAt: now},
		{ID: uuid.New(), Title: "Позвонить Олегу Морозову по КП", Description: "Уточнить обратную связь по срокам интеграции с ERP", Status: string(domain.TaskStatusTodo), Priority: string(domain.TaskPriorityHigh), DueDate: &overdue, EntityType: &contactType, EntityID: &ct3, AssigneeID: managerID, CreatedByID: managerID, CreatedAt: now.Add(-3 * 24 * time.Hour), UpdatedAt: now},
		{ID: uuid.New(), Title: "Подготовить демо-стенд для GreenRetail", Description: "Загрузить тестовый каталог и настроить воронку", Status: string(domain.TaskStatusTodo), Priority: string(domain.TaskPriorityMedium), DueDate: inDays(2), RemindAt: inDays(1), EntityType: &dealType, EntityID: &d4, AssigneeID: managerID, CreatedByID: managerID, CreatedAt: now.Add(-1 * 24 * time.Hour), UpdatedAt: now},
		{ID: uuid.New(), Title: "Провести kick-off встречу с FinPulse", Description: "Передать проект команде внедрения", Status: string(domain.TaskStatusDone), Priority: string(domain.TaskPriorityMedium), DueDate: inDays(-1), EntityType: &companyType, EntityID: &c3, AssigneeID: adminID, CreatedByID: adminID, CompletedAt: &completedAt, CreatedAt: now.Add(-4 * 24 * time.Hour), UpdatedAt: completedAt},
	}
	if err := db.WithContext(ctx).Create(&tasks).Error; err != nil {
		return false, fmt.Errorf("seed tasks: %w", err)
	}

	activities := []ActivityModel{
		{ID: uuid.New(), Type: string(domain.ActivityMeeting), EntityType: string(domain.EntityDeal), EntityID: d1, Title: "Онлайн-встреча с ЛПР", Body: "Обсудили условия годового контракта и график онбординга.", AuthorID: managerID, CreatedAt: now.Add(-5 * time.Hour)},
		{ID: uuid.New(), Type: string(domain.ActivityEmail), EntityType: string(domain.EntityDeal), EntityID: d2, Title: "Отправлено коммерческое предложение", Body: "Выслали расчет стоимости на 3 этапа и SLA.", AuthorID: managerID, CreatedAt: now.Add(-12 * time.Hour)},
		{ID: uuid.New(), Type: string(domain.ActivityCall), EntityType: string(domain.EntityContact), EntityID: ct1, Title: "Звонок Елене Волковой", Body: "Подтвердила бюджет, ждет финальную версию договора.", AuthorID: managerID, CreatedAt: now.Add(-20 * time.Hour)},
		{ID: uuid.New(), Type: string(domain.ActivityNote), EntityType: string(domain.EntityCompany), EntityID: c3, Title: "Контракт подписан", Body: "Получены сканы подписанного договора, стартуем настройку кластера.", AuthorID: adminID, CreatedAt: now.Add(-2 * 24 * time.Hour)},
		{ID: uuid.New(), Type: string(domain.ActivityCall), EntityType: string(domain.EntityCompany), EntityID: c4, Title: "Первичная квалификация", Body: "Нужен пилот для 30 менеджеров и экспорт аналитики.", AuthorID: managerID, CreatedAt: now.Add(-3 * 24 * time.Hour)},
	}
	if err := db.WithContext(ctx).Create(&activities).Error; err != nil {
		return false, fmt.Errorf("seed activities: %w", err)
	}

	paidTime := now.Add(-36 * time.Hour)
	payments := []PaymentModel{
		{
			ID:              uuid.New(),
			DealID:          &d3,
			ContactID:       &ct4,
			Provider:        "yookassa",
			ExternalID:      "yk_seed_succeeded_001",
			IdempotenceKey:  uuid.NewString(),
			Amount:          75000,
			Currency:        "RUB",
			Status:          string(domain.PaymentStatusSucceeded),
			ConfirmationURL: "https://yoomoney.ru/checkout/payments/v2/contract?orderId=yk_seed_succeeded_001",
			Description:     "Оплата счета по сделке FinPulse (выделенный кластер)",
			PaidAt:          &paidTime,
			CreatedByID:     adminID,
			CreatedAt:       now.Add(-2 * 24 * time.Hour),
			UpdatedAt:       paidTime,
		},
		{
			ID:              uuid.New(),
			DealID:          &d1,
			ContactID:       &ct1,
			Provider:        "yookassa",
			ExternalID:      "yk_seed_pending_002",
			IdempotenceKey:  uuid.NewString(),
			Amount:          48000,
			Currency:        "RUB",
			Status:          string(domain.PaymentStatusPending),
			ConfirmationURL: "https://yoomoney.ru/checkout/payments/v2/contract?orderId=yk_seed_pending_002",
			Description:     "Предоплата по годовой лицензии Enterprise",
			CreatedByID:     managerID,
			CreatedAt:       now.Add(-6 * time.Hour),
			UpdatedAt:       now.Add(-6 * time.Hour),
		},
	}
	if err := db.WithContext(ctx).Create(&payments).Error; err != nil {
		return false, fmt.Errorf("seed payments: %w", err)
	}

	return true, nil
}
