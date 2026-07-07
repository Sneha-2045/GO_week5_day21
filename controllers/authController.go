package controllers


import (

	"net/http"

	"week5day1/config"
	"week5day1/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

)


func Register(c *gin.Context){


	var input struct{

		Name string `json:"name"`

		Email string `json:"email"`

		Password string `json:"password"`

	}


	if err:=c.ShouldBindJSON(&input);err!=nil{

		c.JSON(http.StatusBadRequest,gin.H{
			"error":"Invalid data",
		})

		return
	}



	hashPassword,err:=bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)


	if err!=nil{

		c.JSON(500,gin.H{
			"error":"Password hashing failed",
		})

		return

	}



	user:=models.User{

		Name:input.Name,

		Email:input.Email,

		Password:string(hashPassword),

	}



	result:=config.DB.Create(&user)



	if result.Error!=nil{


		c.JSON(400,gin.H{

			"error":"User already exists",

		})


		return

	}



	c.JSON(201,gin.H{


		"message":"User Registered Successfully",

		"user":user,

	})


}