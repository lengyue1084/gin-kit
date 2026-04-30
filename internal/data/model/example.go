package model

type Example struct {
	BaseModel
	Name        string `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Description string `gorm:"column:description;type:varchar(512)" json:"description"`
	Enabled     bool   `gorm:"column:enabled;not null;default:true" json:"enabled"`
}

func (Example) TableName() string {
	return "examples"
}
