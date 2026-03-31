package database

import (
	"context"
	"fmt"
	"log"

	models "github.com/shan2302/Models"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/bson"
)

var collectionFee = "fees"

var collection1 *mongo.Collection

func init(){
	clientOptions1 := options.Client().ApplyURI(connectionString)
	cur1,err := mongo.Connect(context.Background(),clientOptions1)
	fmt.Println(cur1)
	if err != nil{
		log.Fatal(err)
	}
	collection1 = cur1.Database(dbName).Collection(collectionFee)
}


func InsertFees(fee models.FeeStructure){
	insert,err := collection1.InsertOne(context.Background(),fee)
	if err != nil{
		log.Fatal(err)
	}
	fmt.Println("Inserted a Fees in Database",insert.InsertedID)
}

func DeleteFees(userID string){
	id,_ := primitive.ObjectIDFromHex(userID)
	filter := bson.M{"_id":id}
	deleteCount,err := collection1.DeleteOne(context.Background(),filter)
	if err!=nil{
		log.Fatal(err)
	}
	fmt.Println("Fees Deleted due to completion :",deleteCount)
}