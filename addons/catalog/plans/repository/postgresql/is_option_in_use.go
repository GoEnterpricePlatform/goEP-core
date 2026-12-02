package postgresql

import "context"

// In MongoDB, a record referenced elsewhere could be deleted. PostgreSQL can
// prevent this by checking references in IsOptionInUse and returning true, nil.
func (r *Repository) IsOptionInUse(ctx context.Context, rawID string) (bool, error) {
	id, err := parseID(rawID, "variation option")
	if err != nil {
		return false, err
	}
	var used bool
	err = r.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tb_catalog_plan_item_var_option WHERE var_option_id=$1)`, id).Scan(&used)
	return used, err
}
