package infrastructure

import (
    "gorm.io/driver/sqlserver"
    "gorm.io/gorm"
)

func NewDB() (*gorm.DB, error) {
    dsn := "sqlserver://sa:****@localhost:1433?database=GoApi"

    db, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
    if err != nil {
        return nil, err
    }

    return db, nil
}