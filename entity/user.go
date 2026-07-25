package entity

type User struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Nama  string `gorm:"column:nama;not null" json:"nama"`
	Email string `gorm:"column:email;not null;uniqueIndex" json:"email"`
}

func (User) TableName() string {
	return "users"
}
