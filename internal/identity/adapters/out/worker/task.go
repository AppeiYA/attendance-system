package worker

import (
	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
	asynq_ "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
)

var (
    verificationTask  = asynq_.MustTaskType("email:verification", "identity")
    passwordResetTask = asynq_.MustTaskType("email:password_reset", "identity")
)

var emailTaskTypes = map[identityout.EmailType]asynq_.TaskType{
    identityout.EmailTypeVerification:  verificationTask,
    identityout.EmailTypePasswordReset: passwordResetTask,
}