package database

import (
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	migratepg "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/shin-lang/exam-service/internal/config"
	"github.com/shin-lang/exam-service/internal/model"
	"github.com/shin-lang/exam-service/migrations"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=UTC",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func Migrate(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	driver, err := migratepg.WithInstance(sqlDB, &migratepg.Config{})
	if err != nil {
		return err
	}
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return err
	}
	m, err := migrate.NewWithInstance("iofs", src, "postgres", driver)
	if err != nil {
		return err
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}

func Seed(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.Exam{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	samples := []model.Exam{
		{Code: "TOEIC-01", Language: "en", Level: "B1",
			NameVI: "Đề TOEIC số 01", NameEN: "TOEIC Practice 01", NameJA: "TOEIC 模試 01", NameZH: "托业模拟题 01",
			DurationMin: 120, QuestionCount: 200},
		{Code: "JLPT-N5-01", Language: "ja", Level: "N5",
			NameVI: "Đề thi JLPT N5 số 01", NameEN: "JLPT N5 Practice 01", NameJA: "JLPT N5 模試 01", NameZH: "日语能力考试 N5 模拟 01",
			DurationMin: 105, QuestionCount: 95},
		{Code: "JLPT-N3-01", Language: "ja", Level: "N3",
			NameVI: "Đề thi JLPT N3 số 01", NameEN: "JLPT N3 Practice 01", NameJA: "JLPT N3 模試 01", NameZH: "日语能力考试 N3 模拟 01",
			DurationMin: 140, QuestionCount: 100},
		{Code: "HSK-3-01", Language: "zh", Level: "HSK3",
			NameVI: "Đề thi HSK 3 số 01", NameEN: "HSK 3 Practice 01", NameJA: "HSK 3 模試 01", NameZH: "HSK 三级模拟 01",
			DurationMin: 90, QuestionCount: 80},
	}
	return db.Create(&samples).Error
}
