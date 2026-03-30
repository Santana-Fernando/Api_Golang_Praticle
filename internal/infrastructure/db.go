package infrastructure

import (
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func NewDB() (*gorm.DB, error) {
    dsn := "host=localhost user=postgres password=**** dbname=GoApi port=5432 sslmode=disable"

    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        return nil, err
    }

    return db, nil
}