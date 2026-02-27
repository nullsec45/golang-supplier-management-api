package main

import (	
	"github.com/gofiber/fiber/v2"
	"supplier-management/internal/config"
	"supplier-management/internal/connection"
	"supplier-management/internal/repository"
	"supplier-management/internal/service"
	"supplier-management/internal/handler"
	// "supplier-management/dto"
	// jwtMid "github.com/gofiber/contrib/jwt"
	// "net/http"
	// "log"
	// "supplier-management/internal/cache"
	// "supplier-management/internal/session"
	// "supplier-management/internal/utility"
	// "fmt"
)

func main(){
	conf := config.Get()
	dbConnection := connection.GetDatabase(conf.Database)
	// rdb, err := connection.GetRedisClient(conf.Redis)

	// if err != nil { 
	// 	utility.CreateLog("warn", fmt.Sprintf("failed connect redis: %v", err), "application")
	// 	log.Fatalf("failed connect redis: %v", err)
	// }

	// defer rdb.Close()

	
	// sessionStorage, err := connection.GetRedisStorage(conf.Redis)

	// if err != nil {
	// 	utility.CreateLog("warn", fmt.Sprintf("Failed connect to redis: %v", err), "application")
	// 	log.Fatalf("failed init redis storage: %v", err)
	// }

	// defer connection.CloseRedisStorage(sessionStorage)

	// secureCookie := conf.App.AppEnv == "production"
	// sessions := session.NewWithRedisStorage(sessionStorage, secureCookie)

	app := fiber.New(
		fiber.Config{
			ProxyHeader: fiber.HeaderXForwardedFor,
			EnableTrustedProxyCheck: true,
			TrustedProxies: []string{
				"10.0.0.0/8",	
				"172.16.0.0/12",
				"192.168.0.0/16",
			},
		},
	)


	// authMiddleware := jwtMid.New(
	// 	jwtMid.Config{
	// 		SigningKey:jwtMid.SigningKey{Key:[]byte(conf.Jwt.Key)},
	// 		ErrorHandler:func (ctx *fiber.Ctx, err error) error {
	// 			return ctx.Status(http.StatusUnauthorized).JSON(dto.CreateResponseError(http.StatusUnauthorized, "Unauthenticated, please login!."))
	// 		},
	// 	},
	// )

	stageRepository := repository.NewStage(dbConnection)
	stageService := service.NewStage(stageRepository)
	stageStatusRepository := repository.NewStageStatus(dbConnection)
	stageStatusService := service.NewStageStatus(stageStatusRepository, stageRepository)

	v1 := fiber.New()
	handler.NewStage(v1, stageService)
	handler.NewStageStatus(v1, stageStatusService)
	
	app.Mount("/v1", v1)

	_ = app.Listen(conf.Server.Host +":"+ conf.Server.Port)
}