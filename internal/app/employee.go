package app

import (
	"fmt"

	"github.com/gin-gonic/gin"

	employeemodule "github.com/AppeiYA/attendance-system/internal/employee"
	employeehttp "github.com/AppeiYA/attendance-system/internal/employee/adapters/in/http"
	employeeidentity "github.com/AppeiYA/attendance-system/internal/employee/adapters/out/identity"
	employeepostgres "github.com/AppeiYA/attendance-system/internal/employee/adapters/out/postgres"
	employeeworker "github.com/AppeiYA/attendance-system/internal/employee/adapters/out/worker"
	employeeusecase "github.com/AppeiYA/attendance-system/internal/employee/usecase"
	identitypostgres "github.com/AppeiYA/attendance-system/internal/identity/adapters/out/postgres"
	sharedasynq "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/generator"
)

func (a *App) InitializeEmployee(
	repository db.Repository,
	globalRepository db.GlobalRepository,
	transactions *db.TransactionManager,
	ids *generator.IDGenerator,
	tokens *generator.TokenGenerator,
	queue *sharedasynq.AsynqQueue,
	apiGroup *gin.RouterGroup,
	userAuth gin.HandlerFunc,
) error {
	if apiGroup == nil {
		return fmt.Errorf("employee: API router group is required")
	}
	if userAuth == nil {
		return fmt.Errorf("employee: user authentication middleware is required")
	}
	users := identitypostgres.NewUserRepository(globalRepository)
	memberships := identitypostgres.NewTenantRepository(globalRepository)
	employeeRepository := employeepostgres.NewEmployeeRepository(repository)
	invitationRepository := employeepostgres.NewInvitationRepository(repository, globalRepository)
	accountProvisioner, err := employeeidentity.NewInvitationAccountProvisioner(
		a.identityModule.PortIn.ProvisionUserFromInvitation,
	)
	if err != nil {
		return err
	}

	module, err := employeemodule.NewModule(
		employeeusecase.Config{},
		employeeusecase.Dependencies{
			Employees:    employeeRepository,
			Invitations:  invitationRepository,
			Memberships:  memberships,
			Identity:     users,
			Tokens:       tokens,
			TokenHasher:  tokens,
			Sender:       employeeworker.NewInvitationEnqueuer(queue, a.config.Frontend),
			IDs:          ids,
			Transactions: transactions,
			Accounts:     accountProvisioner,
			Logger:       a.logger.With("module", "employee"),
		},
	)
	if err != nil {
		return err
	}
	a.employeeModule = module
	employeehttp.NewHandler(module.PortIn, userAuth, memberships).RegisterRoutes(apiGroup)
	return nil
}
