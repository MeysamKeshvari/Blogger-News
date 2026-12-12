package entity

type User struct {
	Id        uint   `gorm:"column:user_id;primaryKey;autoIncrement:101;unique"`
	FirstName string `gorm:"column:firstName"`
	LastName  string `gorm:"column:lastName"`
	UserName  string `gorm:"column:userName;unique"`
	Password  string `gorm:"column:password"`
}
