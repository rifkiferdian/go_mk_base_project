package auth

import (
	"context"
	"database/sql"
	"strings"

	"github.com/gin-gonic/gin"
	"mksiaga/internal/storescope"
)

func PermissionStoreScope(ctx context.Context, db *sql.DB, userID, permission string) (storescope.Scope, error) {
	scope := storescope.Scope{}
	if storescope.All(ctx) {
		scope.All = true
		return scope, nil
	}
	rows, err := db.QueryContext(ctx, `SELECT DISTINCT us.store_id FROM user_stores us JOIN stores s ON s.id=us.store_id WHERE us.user_id=? AND us.status='active' AND s.status='active' AND s.deleted_at IS NULL AND EXISTS(SELECT 1 FROM permissions p WHERE p.name=? AND p.guard_name='web' AND (EXISTS(SELECT 1 FROM user_store_permissions usp WHERE usp.user_store_id=us.id AND usp.permission_id=p.id) OR EXISTS(SELECT 1 FROM user_store_roles usr JOIN role_permissions rp ON rp.role_id=usr.role_id WHERE usr.user_store_id=us.id AND rp.permission_id=p.id)))`, userID, permission)
	if err != nil {
		return scope, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uint64
		if err = rows.Scan(&id); err != nil {
			return scope, err
		}
		scope.IDs = append(scope.IDs, id)
	}
	return scope, rows.Err()
}

func RequireStoreScope(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := CurrentUser(c)
		if !ok {
			c.AbortWithStatus(403)
			return
		}
		scope := storescope.Scope{}
		for _, role := range strings.Split(u.RoleName, ",") {
			if strings.TrimSpace(role) == "superadmin" {
				scope.All = true
			}
		}
		if scope.All {
			// A stale login must not retain global access after role/membership revocation.
			var activeAdmin bool
			err := db.QueryRowContext(c, `SELECT EXISTS(SELECT 1 FROM user_stores us JOIN user_store_roles ur ON ur.user_store_id=us.id JOIN roles r ON r.id=ur.role_id JOIN stores s ON s.id=us.store_id JOIN users au ON au.id=us.user_id WHERE us.id=? AND us.user_id=? AND us.status='active' AND r.name='superadmin' AND r.guard_name='web' AND s.status='active' AND s.deleted_at IS NULL AND au.status='active' AND au.deleted_at IS NULL)`, u.UserStoreID, u.ID).Scan(&activeAdmin)
			if err != nil {
				c.AbortWithStatus(500)
				return
			}
			if !activeAdmin {
				c.Redirect(303, "/errors/403")
				c.Abort()
				return
			}
		}
		if !scope.All {
			rows, err := db.QueryContext(c, `SELECT us.store_id FROM user_stores us JOIN stores s ON s.id=us.store_id WHERE us.user_id=? AND us.status='active' AND s.status='active' AND s.deleted_at IS NULL`, u.ID)
			if err != nil {
				c.AbortWithStatus(500)
				return
			}
			for rows.Next() {
				var id uint64
				if err = rows.Scan(&id); err != nil {
					rows.Close()
					c.AbortWithStatus(500)
					return
				}
				scope.IDs = append(scope.IDs, id)
			}
			err = rows.Err()
			rows.Close()
			if err != nil {
				c.AbortWithStatus(500)
				return
			}
		}
		c.Set(storescope.Key, scope)
		c.Request = c.Request.WithContext(storescope.With(c.Request.Context(), scope))
		c.Next()
	}
}
