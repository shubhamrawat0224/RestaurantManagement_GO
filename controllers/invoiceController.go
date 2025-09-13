package controllers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"restaurant-management/database"
	"restaurant-management/models"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type InvoiceViewFormat struct{
	Invoice_id			string
	Payment_method	    string
	Order_id	 		string
	Payment_status	    *string
	Payment_due         interface{}
	Table_number	    interface{}
	Payment_due_date    time.Time
	Order_details       interface{}
}

var invoiceCollection *mongo.Collection = database.OpenCollection(database.Client, "invoice")

func GetInvoices() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		var c,cancel = context.WithTimeout(context.Background(), 100*time.Millisecond)

		result, err:=invoiceCollection.Find(context.TODO(), bson.M{})
		defer cancel()
		if err !=nil{
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "error occured while listing items"})
		}

		var allInvoices []bson.M
		if err = result.All(c, &allInvoices);err!= nil{
			log.Fatal(err)
		}
		ctx.JSON(http.StatusOK, allInvoices)
	}
}

func GetInvoice() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		var c,cancel = context.WithTimeout(context.Background(), 100*time.Millisecond)
		invoiceId := ctx.Param("invoice_id")

		var invoice models.Invoice
		err:= invoiceCollection.FindOne(c, bson.M{"invoice_id": invoiceId}).Decode(&invoice)
		defer cancel()
		if err !=nil{
			ctx.JSON(http.StatusOK, gin.H{"error": "error occured while listing ivoice item"})
		}

		var invoiceView InvoiceViewFormat
		allOrderItems, err:= ItemsByOrder(invoice.OrderID)
		invoiceView.Order_id = invoice.OrderID
		invoiceView.Payment_due_date = invoice.PaymentDueDate

		invoiceView.Payment_method = "null"
		if invoice.PaymentMethod != nil {
			invoiceView.Payment_method = *invoice.PaymentMethod
		}

		invoiceView.Invoice_id = invoice.InvoiceID
		invoiceView.Payment_status = invoice.PaymentStatus
		invoiceView.Payment_due = allOrderItems[0]["payment_due"]
		invoiceView.Table_number = allOrderItems[0]["table_number"]
		invoiceView.Order_details = allOrderItems[0]["order_details"]

		ctx.JSON(http.StatusOK, invoiceView)
	}
}

func CreateInvoice() gin.HandlerFunc{ 
	return func(ctx *gin.Context) {
		var c,cancel = context.WithTimeout(context.Background(), 100*time.Millisecond)
		var invoice models.Invoice

		if err := ctx.BindJSON(&invoice); err!=nil{
			ctx.JSON(http.StatusBadRequest,gin.H{"error": err.Error()})
			return
		}

		var order models.Order

		err:= orderCollection.FindOne(c, bson.M{"order_id":invoice.OrderID}).Decode(&order)
		defer cancel()
		if err!=nil{
			msg:=fmt.Sprintf("message: Order was not found")
			ctx.JSON(http.StatusInternalServerError,gin.H{"Error":msg})
			return
		}
		status := "PENDING"
		if invoice.PaymentStatus == nil{
			invoice.PaymentStatus = &status
		}

		invoice.PaymentDueDate, _ = time.Parse(time.RFC3339,time.Now().AddDate(0,0,1).Format(time.RFC3339))
		invoice.CreatedAt, _ = time.Parse(time.RFC3339,time.Now().Format(time.RFC3339))
		invoice.UpdatedAt, _ = time.Parse(time.RFC3339,time.Now().Format(time.RFC3339))
		invoice.ID = primitive.NewObjectID()
		invoice.InvoiceID = invoice.ID.Hex()

		validateErr := validate.Struct(invoice)
		if validateErr !=nil{
			ctx.JSON(http.StatusBadRequest,gin.H{"Error": validateErr.Error()})
			return
		}

		result,insertErr:=invoiceCollection.InsertOne(c,invoice)
		if insertErr!=nil{
			msg:= fmt.Sprintf("invoice item was not created")
			ctx.JSON(http.StatusInternalServerError,gin.H{"error":msg})
			return
		}
		defer cancel()

		ctx.JSON(http.StatusOK,result)
	}
}

func UpdateInvoice() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		var c,cancel = context.WithTimeout(context.Background(), 100*time.Millisecond)

		var invoice models.Invoice
		invoiceId := ctx.Param("invoice_id")

		if err := ctx.BindJSON(&invoice); err!=nil{
			ctx.JSON(http.StatusBadRequest,gin.H{"error": err.Error()})
			return
		}

		filter := bson.M{"invoice_id":invoiceId}

		var updateObj primitive.D

		if invoice.PaymentMethod!= nil{
			updateObj = append(updateObj, bson.E{Key:"payment_method",Value:invoice.PaymentMethod});
		}
		if invoice.PaymentStatus!= nil{
			updateObj = append(updateObj, bson.E{Key:"payment_status",Value:invoice.PaymentStatus})
		}
		invoice.UpdatedAt,_ = time.Parse(time.RFC3339,time.Now().Format(time.RFC3339))
		updateObj = append(updateObj, bson.E{Key:"updated_at", Value:invoice.UpdatedAt})

		upsert := true
		opt := options.UpdateOptions{
			Upsert: &upsert,
		}

		status := "PENDING"
		if invoice.PaymentStatus ==nil{
			invoice.PaymentStatus = &status
		}

		result,err:=invoiceCollection.UpdateOne(
			c,
			filter,
			bson.D{
				{Key:"$set",Value: updateObj},
			},
			&opt,
		)

		if err!=nil{
			msg := fmt.Sprintf("invoice item update failed")
			ctx.JSON(http.StatusInternalServerError, gin.H{"error":msg})
			return
		}

		defer cancel()
		ctx.JSON(http.StatusOK,result);

	}
}