package entity

type News struct {
	Id          uint   `gorm:"column:blog_id;primaryKey;autoIncrementIncrement"`
	Title       string `gorm:"column:title"`
	Description string `gorm:"column:description"`
	Time        string `gorm:"column:time"`
	Date        string `gorm:"column:date"`
}
