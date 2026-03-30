package main

import (
    "log"

    "Api_Golang_Praticle/internal/domain"
    "Api_Golang_Praticle/internal/handler"
    "Api_Golang_Praticle/internal/infrastructure"
    "Api_Golang_Praticle/internal/repository"
    "Api_Golang_Praticle/internal/usecase"

    "github.com/gin-gonic/gin"

    _ "Api_Golang_Praticle/docs"
    ginSwagger "github.com/swaggo/gin-swagger"
    swaggerFiles "github.com/swaggo/files"
)

// @title Go API Clean Arch
// @version 1.0
// @description API exemplo com Clean Architecture
// @host localhost:8080
// @BasePath /
func main() {
    r := gin.Default()

    // 🔌 conectar no banco
    db, err := infrastructure.NewDB()
    if err != nil {
        log.Fatal(err)
    }

    // 🗄️ criar tabela automaticamente
    db.AutoMigrate(&domain.User{})

    // 🧠 DI correta
    repo := repository.NewUserRepository(db)
    usecase := usecase.NewUserUseCase(repo)
    handler := handler.NewUserHandler(usecase)

    r.GET("/users", handler.GetUsers)
    r.POST("/users", handler.CreateUser)
    r.PUT("/users", handler.UpdateUser)
    r.DELETE("/users/:id", handler.DeleteUser)

    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    r.Run(":8080")
}