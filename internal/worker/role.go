package worker

type Role string

const (
	RoleBackend   Role = "Backend"
	RoleFrontend  Role = "Frontend"
	RoleFullstack Role = "Full stack"
	RoleDevOps    Role = "DevOps"
	RoleQA        Role = "QA"
	RoleLead      Role = "TechLead"
)
