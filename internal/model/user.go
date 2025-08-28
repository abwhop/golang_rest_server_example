package model

type User struct {
	UID       string `gorm:"primaryKey;column:uid"`
	FirstName string `gorm:"column:name"`
	LastName  string `gorm:"column:surname"`
	Email     string `gorm:"column:work_mail"`
}

func (User) TableName() string {
	return "blitz_users"
}
