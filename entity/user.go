package entity

type User struct {
	Id        int    `gorm:"column:user_id;primaryKey;autoIncrementIncrement"`
	FirstName string `gorm:"column:firstName"`
	LastName  string `gorm:"column:lastName"`
	UserName  string `gorm:"column:userName"`
	Password  string `gorm:"column:password"`
}
