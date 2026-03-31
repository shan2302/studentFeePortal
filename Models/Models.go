package models


type Student struct{
	Id			string			`json:"_id" bson:"_id"`
	Name		string			`json:"name" bson:"name"`
	Class		int				`json:"class" bson:"class"`
	Sec			int				`json:"sec"	  bson:"sec"`
	RollNo		int				`json:"rollno" bson:"rollno"`
	Dues		[]FeeStructure	`json:"dues" bson:"dues"`
}
type FeeStructure struct{
	Id			string			`json:"_id" bson:"_id"`
	Fees		string			`json:"description" bson:"description"`
	ClassName	string			`json:"className"	bson:"className"`
	Month		string			`json:"month"		bson:"month"`
	Year		int				`json:"year"		bson:"year"`				
	Tuiton_fee	int				`json:"tuition_fee"	bson:"tuition_fee"`
	Extra_fee	int				`json:"extra_fee"	bson:"extra_fee"`
	Sports_fee	int 			`json:"sports_fee"	bson:"sports_fee"`
	Lab_fee		int 			`json:"lab_fee"		bson:"lab_fee"`
	Total		int				`json:"total"		bson:"total"`
}
