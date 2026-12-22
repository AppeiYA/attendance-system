package app

import (
	"fmt"

	organizationmodule "github.com/AppeiYA/attendance-system/internal/organization"
	organizationhttp "github.com/AppeiYA/attendance-system/internal/organization/adapters/in/http"
	organizationpostgres "github.com/AppeiYA/attendance-system/internal/organization/adapters/out/postgres"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/generator"
	"github.com/gin-gonic/gin"
)

func (a *App) InitializeOrganization(
	repo db.Repository,
	transactions *db.TransactionManager,
	ids *generator.IDGenerator,
	apiGroup *gin.RouterGroup,
	userAuth gin.HandlerFunc,
) error {
	if apiGroup == nil {
		return fmt.Errorf("organization: API router group is required")
	}
	if userAuth == nil {
		return fmt.Errorf("organization: user authentication middleware is required")
	}

	branchRepository := organizationpostgres.NewBranchRepository(repo)
	departmentRepository := organizationpostgres.NewDepartmentRepository(repo)

	organizationModule, err := organizationmodule.NewModule(organizationmodule.Dependencies{
		Branches:     branchRepository,
		Departments:  departmentRepository,
		Transactions: transactions,
		IDs:          ids,
	})
	if err != nil {
		return err
	}
	a.organizationModule = organizationModule

	organizationGroup := apiGroup.Group("")
	organizationGroup.Use(userAuth)
	organizationhttp.NewOrganizationHandler(organizationModule.PortIn).RegisterRoutes(organizationGroup)

	return nil
}
