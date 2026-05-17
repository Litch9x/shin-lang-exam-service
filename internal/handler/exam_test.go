package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shin-lang/exam-service/internal/middleware"
	"github.com/shin-lang/exam-service/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Exam{}))
	return db
}

func newRouter(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)
	bundle, err := middleware.NewBundle("../../i18n")
	require.NoError(t, err)

	h := NewExam(db)
	r := gin.New()
	r.Use(middleware.I18n(bundle))
	r.GET("/exams", h.List)
	r.GET("/exams/:id", h.Get)
	r.POST("/exams", h.Create)
	r.PUT("/exams/:id", h.Update)
	r.DELETE("/exams/:id", h.Delete)
	return r, db
}

func doJSON(r *gin.Engine, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestExam_CRUD(t *testing.T) {
	r, _ := newRouter(t)

	w := doJSON(r, "POST", "/exams", map[string]any{
		"code":           "JLPT-N5-TEST",
		"language":       "ja",
		"level":          "N5",
		"name_vi":        "Đề thi JLPT N5 thử",
		"name_en":        "JLPT N5 sample",
		"duration_min":   105,
		"question_count": 95,
	}, nil)
	require.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	id := resp["item"].(map[string]any)["id"].(string)

	w = doJSON(r, "GET", "/exams?learn=ja&level=N5", nil, map[string]string{"Accept-Language": "en"})
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	first := resp["items"].([]any)[0].(map[string]any)
	assert.Equal(t, "JLPT N5 sample", first["name"])

	w = doJSON(r, "PUT", "/exams/"+id, map[string]any{
		"code": "JLPT-N5-TEST", "language": "ja", "level": "N5",
		"name_vi": "Đề thi JLPT N5 v2", "duration_min": 120, "question_count": 100,
	}, nil)
	require.Equal(t, http.StatusOK, w.Code)

	w = doJSON(r, "DELETE", "/exams/"+id, nil, nil)
	require.Equal(t, http.StatusOK, w.Code)

	w = doJSON(r, "GET", "/exams/"+id, nil, nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestExam_Create_InvalidLanguage(t *testing.T) {
	r, _ := newRouter(t)
	w := doJSON(r, "POST", "/exams", map[string]any{
		"code":     "TEST-01",
		"language": "fr",
	}, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
