package controllers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"restaurant-management/database"
	helpers "restaurant-management/helpers"
	"restaurant-management/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)
var userCollection *mongo.Collection = database.OpenCollection(database.Client,"user")

func GetUsers() gin.HandlerFunc{
	return func(c *gin.Context){
		var ctx, cancel= context.WithTimeout(context.Background(),100*time.Second)

		recordPerPage, err:= strconv.Atoi("recordPerPage")
		if err!=nil|| recordPerPage<1{
			recordPerPage = 10
		}

		page, err1:= strconv.Atoi(c.Query("page"))

		if err1!=nil || page<1 {
			page = 1
		}

		startIndex := (page-1)* recordPerPage
		startIndex,err =strconv.Atoi(c.Query("startIndex"))

		matchStage := bson.D{
			{Key:"$match",Value:bson.D{{}}},
		}
		projectStage := bson.D{
			{Key:"_id",Value:0},
			{Key:"total_count",Value: 1},
			{Key:"user_items",Value:bson.D{{Key:"$slice",Value:[]interface{}{"$data", startIndex, recordPerPage}}}},
		}

		result, err := userCollection.Aggregate(ctx, mongo.Pipeline{
			matchStage,
			projectStage,
		})
		defer cancel()
		if err!=nil{
			c.JSON(http.StatusInternalServerError,gin.H{"error":"error occured while listing user items"})
		}

		var allUser []bson.M
		if err = result.All(ctx, &allUser); err!=nil{
			log.Fatal(err)
		}
		c.JSON(http.StatusOK,allUser[0])
	}
}

func GetUser() gin.HandlerFunc{
	return func(c *gin.Context){
		var ctx , cancel = context.WithTimeout(context.Background(),100*time.Second)
		userId := c.Param("user_id")

		var user models.User

		err := userCollection.FindOne(ctx, bson.M{"user_id":userId}).Decode(&user)
		defer cancel()
		if err!=nil{
			c.JSON(http.StatusInternalServerError,gin.H{"error":"error ocuured while listing user items"})
		}
		c.JSON(http.StatusOK,user)
	}
}

func SignUp() gin.HandlerFunc{
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(),100*time.Second)

		var user models.User

		if err := c.BindJSON(&user); err!=nil{
			c.JSON(http.StatusBadRequest, gin.H{"error Getting data from request":err.Error()})
			return
		}
		validationErr:= validate.Struct(user)
		if validationErr!=nil{
			c.JSON(http.StatusBadRequest,gin.H{"error Validating Request": validationErr.Error()})
			return
		}

		count,err:= userCollection.CountDocuments(ctx,bson.M{"email":user.Email})
		defer cancel()
		if err!=nil{
			log.Panic(err)
			c.JSON(http.StatusInternalServerError,gin.H{"error":"error occured while checking mail"})
			return
		}
		if count > 1{
			log.Panic("User already exist")
			c.JSON(http.StatusForbidden,gin.H{"error":"User already exist with this email"})
		}
		password := HashPassword(*user.Password)
		user.Password = &password

		count, err = userCollection.CountDocuments(ctx,bson.M{"phone":user.Phone})
		defer cancel()
		if err!=nil{
			log.Panic(err)
			c.JSON(http.StatusInternalServerError,gin.H{"error":"error occured while checking phone number"})
			return
		}
		if count > 0{
			c.JSON(http.StatusInternalServerError,gin.H{"error":"This email or phone number already exist!"})
			return
		}

		user.Created_at,_ = time.Parse(time.RFC3339,time.Now().Format(time.RFC3339))
		user.Updated_at,_ = time.Parse(time.RFC3339,time.Now().Format(time.RFC3339))
		user.ID = primitive.NewObjectID()
		user.User_id = user.ID.Hex()

		token,refreshToken,_:= helpers.GenrateAllTokens(*user.Email, *user.First_name,*user.Last_name, user.User_id)
		user.Token = &token
		user.Refresh_Token = &refreshToken

		resultInsertionNumber,insertErr := userCollection.InsertOne(ctx, user)
		if insertErr!=nil{
			msg := "User item was not created"
			c.JSON(http.StatusInternalServerError,gin.H{"error":msg})
			return
		}
		defer cancel()

		c.JSON(http.StatusOK,resultInsertionNumber)
	}
}

func Login() gin.HandlerFunc{
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(),100*time.Second)

		var user models.User
		var foundUser models.User

		if err := c.BindJSON(&user); err!=nil{
			c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
			return
		}

		err := userCollection.FindOne(ctx,bson.M{"email":user.Email}).Decode(&foundUser)
		defer cancel()
		if err!=nil{
			c.JSON(http.StatusInternalServerError,gin.H{"error":"user not found, email seems to be incorrect"})
			return
		}

		passwordIsValid, msg := VerifyPassword(*user.Password, *foundUser.Password)
		defer cancel()
		if passwordIsValid!=true{
			c.JSON(http.StatusInternalServerError, gin.H{"error":msg})
			return
		}

		token, refreshToken,_ := helpers.GenrateAllTokens(*foundUser.Email,*foundUser.First_name,*foundUser.Last_name,foundUser.ID.Hex())

		helpers.UpdateAllTokens(token, refreshToken, foundUser.User_id)

		c.JSON(http.StatusOK, foundUser)
	}
}

func HashPassword(password string) string{
	bytes, err := bcrypt.GenerateFromPassword([]byte(password),14)
	if err!=nil{
		log.Panic(err)
	}

	return string(bytes)
}

func VerifyPassword(userPassword string, providePassword string)(bool,string){
	err := bcrypt.CompareHashAndPassword([]byte(providePassword), []byte(userPassword))
	check := true
	msg:= ""

	if err!=nil{
		msg = fmt.Sprintf("login or password is incorrect")
		check = false
	}
	return check, msg
}