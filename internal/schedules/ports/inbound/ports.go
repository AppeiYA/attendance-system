package schedulesin

// SchedulePortIn aggregates the work-schedule management use cases.
type SchedulePortIn struct {
	CreateWorkSchedule    CreateWorkScheduleUseCase
	UpdateWorkSchedule    UpdateWorkScheduleUseCase
	GetWorkSchedule       GetWorkScheduleUseCase
	ListWorkSchedules     ListWorkSchedulesUseCase
	ConfigureScheduleDays ConfigureScheduleDaysUseCase
	GetScheduleDays       GetScheduleDaysUseCase
}

// AssignmentPortIn aggregates the employee schedule assignment use cases.
type AssignmentPortIn struct {
	AssignSchedule              AssignScheduleUseCase
	UpdateScheduleAssignment    UpdateScheduleAssignmentUseCase
	GetEmployeeActiveAssignment GetEmployeeActiveAssignmentUseCase
	ListEmployeeAssignments     ListEmployeeAssignmentsUseCase
}

// ShiftPortIn aggregates the shift instance use cases.
type ShiftPortIn struct {
	GenerateShiftInstances      GenerateShiftInstancesUseCase
	ListEmployeeShiftInstances  ListEmployeeShiftInstancesUseCase
}

// PortIn is the single injectable surface exposed by the Scheduling module.
// HTTP handlers and other inbound adapters depend on this struct, never on
// concrete use case implementations.
type PortIn struct {
	Schedules   *SchedulePortIn
	Assignments *AssignmentPortIn
	Shifts      *ShiftPortIn
}
