package api

import (
	"errors"
	"fmt"
	"github.com/XeRo174/go-url-shortener/internal/types"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"math/rand"
	"net/http"
)

type Handler struct {
	database   *gorm.DB
	baseUrl    string
	codeLength int
}

func NewHandler(database *gorm.DB, serverName string, codeLength int) *Handler {
	return &Handler{
		database:   database,
		baseUrl:    serverName,
		codeLength: codeLength,
	}
}

func (h *Handler) CreateShortenUrl(ctx *gin.Context) {
	var request types.ShortUrlRequest
	if err := ctx.ShouldBind(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, types.ResponseError{Message: fmt.Sprintf("Ошибка получения данных из запроса: %v", err)})
		return
	}

	var existingUrl types.ShortUrlModel
	if err := h.database.Where("original=?", request.Original).First(&existingUrl).Error; err == nil {
		ctx.JSON(http.StatusOK, types.ShortUrlResponse{Original: request.Original, ShortCode: fmt.Sprintf("%s/%s", h.baseUrl, existingUrl.ShortCode), Clicks: existingUrl.Clicks})
		return
	}
	shortCode := GenerateShortCode(h.codeLength)
	for {
		var count int64
		h.database.Where("short_code=?", shortCode).Count(&count)
		if count == 0 {
			break
		}
		shortCode = GenerateShortCode(h.codeLength)
	}
	newUrl := types.ShortUrlModel{Original: request.Original, ShortCode: shortCode}
	if err := h.database.Create(&newUrl).Error; err != nil {
		logrus.Errorf("Ошибка сохранения ссылки: %v", err)
		ctx.JSON(http.StatusInternalServerError, types.ResponseError{
			Message: "Ошибка работы сервера",
		})
		return
	}
	ctx.JSON(http.StatusOK, types.ShortUrlResponse{
		Original:  request.Original,
		ShortCode: fmt.Sprintf("%s/%s", h.baseUrl, newUrl.ShortCode),
	})
}

func (h *Handler) Redirect(ctx *gin.Context) {
	shortCode := ctx.Param("short_code")
	var url types.ShortUrlModel
	if err := h.database.Where("short_code=?", shortCode).First(&url).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, types.ResponseError{Message: "Ссылка указанная по коду не найдена"})
			return
		}
		logrus.Errorf("Ошибка работы с базой данных, поиск ссылки по коду '%s': %v", shortCode, err)
		ctx.JSON(http.StatusInternalServerError, types.ResponseError{
			Message: "Ошибка работы сервера",
		})
		return
	}
	result := h.database.Model(&url).Update("clicks", url.Clicks+1)
	if result.Error != nil {
		logrus.Errorf("Не удалось увеличить счётчик кликов для %s: %v", shortCode, result.Error)
	}
	ctx.Redirect(http.StatusMovedPermanently, url.Original)
}

func (h *Handler) Stats(ctx *gin.Context) {
	shortCode := ctx.Param("short_code")
	var url types.ShortUrlModel
	if err := h.database.Where("short_code=?", shortCode).First(&url).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, types.ResponseError{Message: "Ссылка указанная по коду не найдена"})
			return
		}
		logrus.Errorf("Ошибка работы с базой данных, поиск ссылки по коду '%s': %v", shortCode, err)
		ctx.JSON(http.StatusInternalServerError, types.ResponseError{
			Message: "Ошибка работы сервера",
		})
		return
	}
	ctx.JSON(http.StatusOK, types.ShortUrlResponse{
		Original:  url.Original,
		ShortCode: fmt.Sprintf("%s/%s", h.baseUrl, url.ShortCode),
		Clicks:    url.Clicks,
	})
}

func GenerateShortCode(codeLength int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, codeLength)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
