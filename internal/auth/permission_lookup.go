package auth

import (
	"context"
	"database/sql"
)

// HasPermission checks an active user's current store membership. Unlike route
// permission middleware, it does not grant a role an implicit bypass.
func HasPermission(ctx context.Context, db *sql.DB, userID, userStoreID uint64, permission string) (bool, error) {
	var allowed bool
	err := db.QueryRowContext(ctx, `SELECT EXISTS(
		SELECT 1 FROM user_stores us
		JOIN stores s ON s.id=us.store_id AND s.status='active' AND s.deleted_at IS NULL
		JOIN permissions p ON p.name=? AND p.guard_name='web'
		WHERE us.id=? AND us.user_id=? AND us.status='active' AND (
			EXISTS(SELECT 1 FROM user_store_permissions up WHERE up.user_store_id=us.id AND up.permission_id=p.id)
			OR EXISTS(SELECT 1 FROM user_store_roles ur JOIN role_permissions rp ON rp.role_id=ur.role_id WHERE ur.user_store_id=us.id AND rp.permission_id=p.id)
		)
	)`, permission, userStoreID, userID).Scan(&allowed)
	return allowed, err
}
