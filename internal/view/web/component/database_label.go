package component

import "database/sql"

// DatabaseLabel returns the database name of a backup task, or a label for
// tasks that only copy remote files and have no database.
func DatabaseLabel(name sql.NullString) string {
	if name.Valid {
		return name.String
	}
	return "Files only"
}
