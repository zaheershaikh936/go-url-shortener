package bootstrap

import (
	"fmt"
	"sync"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/zaheershaikh936/go-url-shortener.git/src/cmd/features/routes"
	"github.com/zaheershaikh936/go-url-shortener.git/src/cmd/pkg/database"
)

func Bootstrap(app *fiber.App){
	connectDB()
	routes_app := app.Group("/api")
	routes.Routes(routes_app)
}

func init(){
	godotenv.Load()
}

func connectDB(){
	wait_group := sync.WaitGroup{}
	wait_group.Add(1)
	go func(){
		defer wait_group.Done()
		database.ConnectDB()
	}()
	wait_group.Wait()
	fmt.Print("Database is connected")
}
