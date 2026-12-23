package entity

type User struct {
	Id        uint   `gorm:"column:user_id;primaryKey;autoIncrement:101;unique"`
	FirstName string `gorm:"column:firstName"`
	LastName  string `gorm:"column:lastName"`
	Username  string `gorm:"column:username;unique"`
	Password  string `gorm:"column:password"`
}
