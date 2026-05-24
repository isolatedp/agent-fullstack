package dto

import "agent-fullstack-backend/models"

type RoleResponse struct {
	ID          uint     `json:"id"`
	RoleName    string   `json:"role_name"`
	Permissions []string `json:"permissions"`
}

func ToRoleResponse(role models.Role) RoleResponse {
	permissions := make([]string, 0, len(role.Permissions))
	for _, p := range role.Permissions {
		permissions = append(permissions, p.FeatureName)
	}
	return RoleResponse{
		ID:          role.ID,
		RoleName:    role.RoleName,
		Permissions: permissions,
	}
}
