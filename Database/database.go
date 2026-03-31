package database

import (
	"context"
	"fmt"
	"log"
	"net/http"

	models "github.com/shan2302/Models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	// "go.mongodb.org/mongo-driver/v2/mongo"
)

var connectionString = "mongodb+srv://ShantanuSingh:Shantanu234@kakshaerp.qlk6mom.mongodb.net/?retryWrites=true&w=majority&appName=KakshaErp"
var dbName = "Student"
var collectionName = "21312312"

var collection *mongo.Collection
func init() {
	fmt.Println("Welcome to DataBase")
	clientOptions := options.Client().ApplyURI(connectionString)
	cur,err := mongo.Connect(context.Background(),clientOptions)
	if err != nil{
		log.Fatal(err)
	}
	collection = cur.Database(dbName).Collection(collectionName)
}

func InsertStudent(student models.Student){
	insert,err := collection.InsertOne(context.Background(),student)
	if err!= nil{
		log.Fatal(err)
	}
	fmt.Println("Inserted a Student in Database",insert.InsertedID)
}

func GetStudentsDetails() []primitive.M{
	col,err := collection.Find(context.Background(),bson.D{{}})
	if err != nil{
		log.Fatal(err)
	}
	var students []primitive.M
	for col.Next(context.Background()){
		var student bson.M
		err := col.Decode(&student)
		if err != nil{
			log.Fatal(err)
		}
		students = append(students, student)
	}
	defer col.Close(context.Background())
	return students
}

func DeleteStudent(userID string){
	id,_ := primitive.ObjectIDFromHex(userID);
	filter := bson.M{"_id":id};
	deleteCount,err := collection.DeleteOne(context.Background(),filter);
	if err != nil{
		log.Fatal(err)
	}
	fmt.Println("User deleted with Delete Count :-",deleteCount);
}
