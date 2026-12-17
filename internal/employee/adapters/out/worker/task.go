package worker

import asynq_ "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"

var employeeInvitationTask = asynq_.MustTaskType("email:employee_invitation", "employee")
