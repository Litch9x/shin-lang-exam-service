package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shin-lang/exam-service/internal/middleware"
	"github.com/shin-lang/exam-service/internal/model"
	"gorm.io/gorm"
)

type ExamHandler struct {
	db *gorm.DB
}

func NewExam(db *gorm.DB) *ExamHandler {
	return &ExamHandler{db: db}
}

type examDTO struct {
	ID            string `json:"id"`
	Code          string `json:"code"`
	Language      string `json:"language"`
	Level         string `json:"level,omitempty"`
	Name          string `json:"name"`
	DurationMin   int    `json:"duration_min,omitempty"`
	QuestionCount int    `json:"question_count,omitempty"`
}

type examUpsert struct {
	Code          string `json:"code" binding:"required"`
	Language      string `json:"language" binding:"required,oneof=en ja zh"`
	Level         string `json:"level"`
	NameVI        string `json:"name_vi"`
	NameEN        string `json:"name_en"`
	NameJA        string `json:"name_ja"`
	NameZH        string `json:"name_zh"`
	DurationMin   int    `json:"duration_min"`
	QuestionCount int    `json:"question_count"`
}

// List GET /api/v1/exams?learn=ja&level=N5&page=1&page_size=20
func (h *ExamHandler) List(c *gin.Context) {
	learn := c.Query("learn")
	level := c.Query("level")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	ui := middleware.UILang(c)

	q := h.db.Model(&model.Exam{})
	if learn != "" {
		q = q.Where("language = ?", learn)
	}
	if level != "" {
		q = q.Where("level = ?", level)
	}

	var total int64
	q.Count(&total)

	var rows []model.Exam
	if err := q.Order("code ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}

	items := make([]examDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, toExamDTO(r, ui))
	}
	c.JSON(http.StatusOK, gin.H{
		"message":   middleware.T(c, "exam.list_success"),
		"ui_lang":   ui,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
		"items":     items,
	})
}

// Get GET /api/v1/exams/:id
func (h *ExamHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": middleware.T(c, "error.invalid_id")})
		return
	}
	var e model.Exam
	if err := h.db.First(&e, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": middleware.T(c, "error.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}
	c.JSON(http.StatusOK, toExamDTO(e, middleware.UILang(c)))
}

// Create POST /api/v1/exams
func (h *ExamHandler) Create(c *gin.Context) {
	var req examUpsert
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": middleware.T(c, "error.invalid_payload"), "detail": err.Error()})
		return
	}
	e := model.Exam{
		Code: req.Code, Language: req.Language, Level: req.Level,
		NameVI: req.NameVI, NameEN: req.NameEN, NameJA: req.NameJA, NameZH: req.NameZH,
		DurationMin: req.DurationMin, QuestionCount: req.QuestionCount,
	}
	if err := h.db.Create(&e).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal"), "detail": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": middleware.T(c, "exam.create_success"),
		"item":    toExamDTO(e, middleware.UILang(c)),
	})
}

// Update PUT /api/v1/exams/:id
func (h *ExamHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": middleware.T(c, "error.invalid_id")})
		return
	}
	var req examUpsert
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": middleware.T(c, "error.invalid_payload"), "detail": err.Error()})
		return
	}
	var e model.Exam
	if err := h.db.First(&e, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": middleware.T(c, "error.not_found")})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}
	e.Code = req.Code
	e.Language = req.Language
	e.Level = req.Level
	e.NameVI = req.NameVI
	e.NameEN = req.NameEN
	e.NameJA = req.NameJA
	e.NameZH = req.NameZH
	e.DurationMin = req.DurationMin
	e.QuestionCount = req.QuestionCount
	if err := h.db.Save(&e).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": middleware.T(c, "exam.update_success"),
		"item":    toExamDTO(e, middleware.UILang(c)),
	})
}

// Delete DELETE /api/v1/exams/:id
func (h *ExamHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": middleware.T(c, "error.invalid_id")})
		return
	}
	res := h.db.Delete(&model.Exam{}, "id = ?", id)
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": middleware.T(c, "error.internal")})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": middleware.T(c, "error.not_found")})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": middleware.T(c, "exam.delete_success")})
}

func toExamDTO(e model.Exam, ui string) examDTO {
	return examDTO{
		ID:            e.ID.String(),
		Code:          e.Code,
		Language:      e.Language,
		Level:         e.Level,
		Name:          pickName(e, ui),
		DurationMin:   e.DurationMin,
		QuestionCount: e.QuestionCount,
	}
}

func pickName(e model.Exam, ui string) string {
	switch ui {
	case "en":
		return e.NameEN
	case "ja":
		return e.NameJA
	case "zh":
		return e.NameZH
	default:
		return e.NameVI
	}
}
