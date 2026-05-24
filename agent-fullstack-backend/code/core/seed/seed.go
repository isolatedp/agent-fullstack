package seed

import (
	"agent-fullstack-backend/core/config"
	"agent-fullstack-backend/models"
	"agent-fullstack-backend/repositories"
	"agent-fullstack-backend/services"
	"log"
)

func SeedDatabase() {
	log.Println("Seeding database...")

	// 1. AutoMigrate all models
	err := config.DB.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.UserToken{},
	)
	if err != nil {
		log.Fatalf("Failed to auto-migrate database: %v", err)
	}

	userRepo := repositories.NewUserRepository()
	roleRepo := repositories.NewRoleRepository()
	permRepo := repositories.NewPermissionRepository()
	authService := services.NewAuthService()

	// 2. Create super_admin user
	hashedPassword, err := authService.HashPassword("pwd1234@")
	if err != nil {
		log.Fatalf("Failed to hash password for super_admin: %v", err)
	}

	superAdmin := &models.User{
		Username:     "super_admin",
		PasswordHash: hashedPassword,
		Email:        "admin@agent-fullstack.local",
	}

	userResp := userRepo.Create(superAdmin)
	if !userResp.Status {
		log.Printf("Warning: Super admin user might already exist or failed to create: %v", userResp.Message)
		// If user already exists, we try to fetch it to continue seeding
		u, resp := userRepo.GetByUsername("super_admin")
		if !resp.Status {
			log.Fatalf("Failed to retrieve existing super_admin user: %v", resp.Message)
		}
		superAdmin = u
	}

	// 3. Create 'SuperAdmin' role
	superAdminRole := &models.Role{
		RoleName: "SuperAdmin",
	}

	roleResp := roleRepo.Create(superAdminRole)
	if !roleResp.Status {
		log.Printf("Warning: SuperAdmin role might already exist or failed to create: %v", roleResp.Message)
		r, resp := roleRepo.GetByName("SuperAdmin")
		if !resp.Status {
			log.Fatalf("Failed to retrieve existing SuperAdmin role: %v", resp.Message)
		}
		superAdminRole = r
	}

	// 4. Create and assign all possible permissions to SuperAdmin role
	features := []string{"Users", "Roles", "Permissions", "System"}
	var permissions []models.Permission

	for _, feature := range features {
		perm := &models.Permission{
			FeatureName: feature,
			CanModify:   true,
			CanDelete:   true,
			CanExport:   true,
		}
		pResp := permRepo.Create(perm)
		if !pResp.Status {
			log.Printf("Warning: Permission for %s might already exist: %v", feature, pResp.Message)
			p, resp := permRepo.GetByName(feature)
			if !resp.Status {
				log.Fatalf("Failed to retrieve existing permission for %s: %v", feature, resp.Message)
			}
			perm = p
		}
		permissions = append(permissions, *perm)
	}

	superAdminRole.Permissions = permissions
	updateRoleResp := roleRepo.Update(superAdminRole)
	if !updateRoleResp.Status {
		log.Printf("Failed to update SuperAdmin role permissions: %v", updateRoleResp.Message)
	}

	// 5. Assign 'SuperAdmin' role to the super_admin user
	superAdmin.Roles = append(superAdmin.Roles, *superAdminRole)
	updateUserResp := userRepo.Update(superAdmin)
	if !updateUserResp.Status {
		log.Printf("Failed to assign SuperAdmin role to super_admin user: %v", updateUserResp.Message)
	}

	log.Println("Database seeding completed successfully")
}
