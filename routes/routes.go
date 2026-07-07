package routes


import(

	"week5day1/controllers"

	"github.com/gin-gonic/gin"

)


func SetupRoutes(r *gin.Engine){


	auth:=r.Group("/api/auth")

	{

		auth.POST("/register",controllers.Register)

	}

}