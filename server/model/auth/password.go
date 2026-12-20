package auth

type UserPassword struct {
	ID           int64  `gorm:"column:id;primaryKey;autoIncrement"`
	UserID       int64  `gorm:"column:user_id"`
	PasswordHash string `gorm:"column:password_hash" json:"-"`
	Deleted      uint8  `gorm:"column:deleted"`
}

func (UserPassword) TableName() string {
	return "user_password"
}
