package pgsqlrolepermission

import "gorm.io/gorm"

type DB struct {
	conn *gorm.DB
}

func New(conn *gorm.DB) *DB {
	return &DB{conn: conn}
}

func (d *DB) WithTx(tx *gorm.DB) *DB {
	return &DB{conn: tx}
}
