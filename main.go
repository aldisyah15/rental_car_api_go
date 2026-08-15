package main

import (
	"log"
	"net/http"
	"rental_car/config/env"
	handler8 "rental_car/internal/auth/Oauth/google/handler"
	"rental_car/internal/auth/Oauth/google/repository"
	"rental_car/internal/auth/Oauth/google/useCase"
	handler2 "rental_car/internal/auth/manual/login/handler"
	repository2 "rental_car/internal/auth/manual/login/repository"
	useCase2 "rental_car/internal/auth/manual/login/useCase"
	"rental_car/internal/auth/manual/register/handler"
	repoRegister "rental_car/internal/auth/manual/register/repository"
	useCaseRegister "rental_car/internal/auth/manual/register/useCase"
	handler7 "rental_car/internal/booking/handler"
	repository7 "rental_car/internal/booking/repository"
	useCase7 "rental_car/internal/booking/useCase"
	handler5 "rental_car/internal/brand/handler"
	repository5 "rental_car/internal/brand/repository"
	useCase5 "rental_car/internal/brand/useCase"
	handler4 "rental_car/internal/car/handler"
	repository4 "rental_car/internal/car/repository"
	useCase4 "rental_car/internal/car/useCase"
	handler6 "rental_car/internal/favorite/handler"
	repository6 "rental_car/internal/favorite/repository"
	useCase6 "rental_car/internal/favorite/useCase"
	handler3 "rental_car/internal/user/handler"
	repository3 "rental_car/internal/user/repository"
	useCase3 "rental_car/internal/user/useCase"
	platform2 "rental_car/platform"
	"rental_car/platform/middleware"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	err := godotenv.Load("config/env/.env")
	if err != nil {
		log.Fatalf("Failed get env : %v", err)
	}

	db := platform2.ConnectDB()
	platform2.ConnectGoogleStorage()
	r := gin.Default()
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000"}
	r.Use(cors.New(config))

	repo := repoRegister.NewAuthRepo(db)
	UseCase := useCaseRegister.NewAuthCase(repo)
	Handler := handler.NewRegisterHandler(UseCase)

	repoLogin := repository2.NewLoginRepository(db)
	UseCaseLogin := useCase2.NewUseCaseLogin(repoLogin)
	HandlerLogin := handler2.NewLoginHandler(UseCaseLogin)

	repoOauth := repository.NewOauthRepository(db, env.ClientOauthId.GetValue())
	UseCaseOauth := useCase.NewUseCaseOauth(repoOauth)
	HandlerOauth := handler8.NewHandlerOauth(UseCaseOauth)

	repoUser := repository3.NewUserRepository(db)
	useCaseUser := useCase3.NewUserUseCase(repoUser)
	handlerUser := handler3.NewUserHandler(useCaseUser)

	repoLogo := repository5.NewRepositoryLogo(db)
	useCaseLogo := useCase5.NewUseCaseLogo(repoLogo)
	handlerLogo := handler5.NewCarHandlerLogo(useCaseLogo)

	repoCar := repository4.NewRepositoryCar(db)
	useCaseCar := useCase4.NewCarUseCase(repoCar, repoLogo)
	handlerCar := handler4.NewHandlerCar(useCaseCar)

	repoFavorite := repository6.NewRepositoryFavorite(db)
	useCasefavorite := useCase6.NewUseCaseFavorite(repoFavorite)
	handlerFavorite := handler6.NewHandlerFavorite(useCasefavorite)

	repoBooking := repository7.NewRepositoryBooking(db, &http.Client{Timeout: 15 * time.Second})
	useCaseBooking := useCase7.NewUseCaseBooking(repoBooking, repoCar)
	handlerBooking := handler7.NewHandlerBooking(useCaseBooking)

	r.POST("/login", HandlerLogin.LoginUser)
	r.POST("/OauthLogin", HandlerOauth.LoginWithGoogle)
	r.POST("/register", Handler.CreateUser)

	r.Use(middleware.AuthMiddleware())

	r.GET("/user", handlerUser.GetUser)
	r.PATCH("/user", handlerUser.UpdateUser)
	r.DELETE("/user", handlerUser.DeleteUser)
	r.POST("/user/uploadProfile", handlerUser.UpdatePhotoProfile)
	r.POST("/user/favorite", handlerFavorite.Favorite)
	r.GET("/user/favorite", handlerFavorite.GetFavorite)
	r.GET("/car", handlerCar.GetCars)

	r.POST("/car", handlerCar.UploadRentalCar)
	r.GET("/car/:id", handlerCar.GetCarById)

	r.POST("/logo", handlerLogo.UploadLogo)
	r.GET("/logo", handlerLogo.GetAllLogo)

	r.POST("/booking/proses-checkout", handlerBooking.ProsesToCheckout)
	r.GET("/booking/detail-checkout/:idOrder", handlerBooking.GetDetailCheckout)
	r.POST("/booking/payment/:idOrder", handlerBooking.BookingNow)
	r.DELETE("/booking/cancel/:idOrder", handlerBooking.CancelOrder)
	err = r.Run(":8080")
	if err != nil {
		return
	}

	err = db.Close()
}
