package types

// This same file with commented explanation is present in explanation/typesgo


type Student struct {
	Id    int64	`json:"id"`
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required"`
	Age   int    `json:"age" validate:"required"`
}
