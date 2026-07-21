package worker

type Role string

const (
	RoleBackend  Role = "Backend"
	RoleFrontend Role = "Frontend"
	RoleDevOps   Role = "DevOps"
	RoleQA       Role = "QA"
	RoleLead     Role = "TechLead"
)
