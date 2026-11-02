package models

type Buku struct {
	ID        uint   `gorm:"column:id_buku;primaryKey;autoIncrement"`
	JudulBuku string `gorm:"column:judul_buku"`
}

func (Buku) TableName() string {
	return "buku"
}
