package config

import "database/sql"

type config struct {
	DB sql.Conn
}
