package main

import(
	"cashier/database"
	"cashier/handlers"
	"github.com/gin-gonic/gin"
	"github.com/rs/cors"
)

func main() {
    database.Connect()
    database.Migrate()

    r := gin.Default()

    // Setup CORS
    c := cors.New(cors.Options{
        AllowedOrigins:   []string{"http://localhost:3000"},
        AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowedHeaders:   []string{"Content-Type", "Authorization"},
        AllowCredentials: true,
    })

    
    handler := c.Handler(r)
    r.Use(func(c *gin.Context) {
        handler.ServeHTTP(c.Writer, c.Request)
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        c.Next()
    })

    // Route API
    r.GET("/products", handlers.GetProducts)
    r.POST("/products", handlers.CreateProduct)
    r.POST("/checkout", handlers.CreateTransaction)

    r.Run(":5000") 
}