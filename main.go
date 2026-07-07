package main


import(

	"os"

	"week5day1/config"
	"week5day1/routes"

	"github.com/gin-gonic/gin"

)



func main(){


	config.ConnectDB()


	r:=gin.Default()


	routes.SetupRoutes(r)


	port:=os.Getenv("PORT")

	if port==""{

		port="8080"

	}


	r.Run(":"+port)

}