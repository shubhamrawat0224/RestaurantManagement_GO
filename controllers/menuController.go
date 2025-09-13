package controllers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"restaurant-management/models"

	// "restaurant-management/database"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	// "go.mongodb.org/mongo-driver/mongo"
)

// var menuCollection *mongo.Collection = database.OpenCollection(database.Client, "menu")

func GetMenus() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		var c, cancel = context.WithTimeout(context.Background(), 100*time.Second)
		result, err := menuCollection.Find(context.TODO(), bson.M{})
		defer cancel()
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error occured while listing the menu items"})
		}
		var allMenus []bson.M
		if err = result.All(c, &allMenus); err != nil {
			log.Fatal(err)
		}
		ctx.JSON(http.StatusOK, allMenus)

	}
}

func GetMenu() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		var c, cancel = context.WithTimeout(context.Background(), 100*time.Second)
		MenuId := ctx.Param("menu_id")
		var menu models.Menu

		err:=foodCollection.FindOne(c, bson.M{"menu_id": MenuId}).Decode(&menu)
		defer cancel()
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error occured while fetching the menu"})
			return
		}
		ctx.JSON(http.StatusOK, menu)
	}
}

func CreateMenu() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		var menu models.Menu
		c, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		if err:=ctx.BindJSON(&menu); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error in menu structure": err.Error()})
			return
		}
		validationErr:=validate.Struct(menu)
		if validationErr!=nil{
			ctx.JSON(http.StatusBadRequest, gin.H{"error in validate menu": validationErr.Error()})
			return
		}
		menu.Created_at,_ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
		menu.Updated_at,_ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
		menu.ID = primitive.NewObjectID()
		menu.Menu_id = menu.ID.Hex()

		result, insertErr:=menuCollection.InsertOne(c, menu)
		if( insertErr != nil) {
			msg:=fmt.Sprintf("Menu item was not created")
			ctx.JSON(http.StatusInternalServerError, gin.H{"error inserting in menu db": msg})
			return
		}
		defer cancel()
		ctx.JSON(http.StatusOK, result)
		defer cancel()
	}
}

func inTimeSpan(start, end, check time.Time) bool {
	return start.After(time.Now()) && end.After(start)
}

func UpdateMenu() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		c, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		var menu models.Menu
		if err:=ctx.BindJSON(&menu); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		menuId := ctx.Param("menu_id")
		filter := bson.M{"menu_id": menuId}
		var updateObj primitive.D

		if menu.Start_Date != nil && menu.End_Date!=nil{
			if !inTimeSpan(*menu.Start_Date, *menu.End_Date,time.Now()) {
				msg:= "Kinfly retype the time"
				ctx.JSON(http.StatusInternalServerError,gin.H{"error": msg})
				defer cancel()
				return
			}

			updateObj = append(updateObj, bson.E{Key: "start_date", Value: menu.Start_Date})
			updateObj = append(updateObj, bson.E{Key: "end_date", Value: menu.End_Date})

			if menu.Name != ""{
				updateObj = append(updateObj, bson.E{Key:"name",Value: menu.Name})
			}
			if menu.Category != ""{
				updateObj = append(updateObj, bson.E{Key:"category",Value: menu.Category})
			} 

			menu.Updated_at, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
			updateObj = append(updateObj, bson.E{Key:"updated_at", Value: menu.Updated_at })

			upsert:=true
			opt := options.UpdateOptions{
				Upsert : &upsert,
			}

			result, err := menuCollection.UpdateOne(
				c,
				filter,
				bson.D{
					{Key:"$set", Value:updateObj},
				},
				&opt,
			)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "menu update failed"})
			}
			defer cancel()
			ctx.JSON(http.StatusOK,result)
		}
	}
}