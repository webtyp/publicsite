// Package migrate creates and reconciles the tables of webtyp.com/publicsite.
package migrate

import (
	"webtyp.com/ddl"
	"webtyp.com/publicsite"
)

// Migrate reconciles the public_site_settings, public_site_section and public_site_image tables.
//
//	err := migrate.Migrate(conn, compiler)
func Migrate(conn ddl.Execer, compiler ddl.Compiler) error {
	return ddl.New(conn, compiler).Sync(&publicsite.Settings{}, &publicsite.Section{}, &publicsite.Image{})
}
