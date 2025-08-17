package handlers

import (
    "fmt"
    "math/rand"
    "net/http"
    "sync"
    "time"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"

    "otp-service/internal/config"
    "otp-service/internal/models"
    "otp-service/internal/utils"
)

type AuthHandlers struct {
    db  *gorm.DB
    cfg *config.Config

    mu       sync.Mutex
    otpStore map[string]otpEntry
    rate     map[string][]time.Time
}

type otpEntry struct {
    Code   string
    Expiry time.Time
}

func NewAuthHandlers(db *gorm.DB, cfg *config.Config) *AuthHandlers {
    return &AuthHandlers{
        db:       db,
        cfg:      cfg,
        otpStore: make(map[string]otpEntry),
        rate:     make(map[string][]time.Time),
    }
}

type requestOTPBody struct {
    Phone string `json:"phone" binding:"required"`
}

// RequestOTP godoc
// @Summary Request OTP
// @Description Generate a 6-digit OTP for the given phone. Prints OTP to console. Rate limited: Max requests per window per phone.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body requestOTPBody true "Phone number"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 429 {object} map[string]string
// @Router /auth/request-otp [post]
func (h *AuthHandlers) RequestOTP(c *gin.Context) {
    var b requestOTPBody
    if err := c.ShouldBindJSON(&b); err != nil || b.Phone == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "phone required"})
        return
    }

    now := time.Now()
    h.mu.Lock()
    defer h.mu.Unlock()

    // rate limiting
    window := time.Duration(h.cfg.OTPWindowMinutes) * time.Minute
    recent := []time.Time{}
    for _, t := range h.rate[b.Phone] {
        if now.Sub(t) < window {
            recent = append(recent, t)
        }
    }
    if len(recent) >= h.cfg.OTPMaxRequests {
        c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many OTP requests"})
        return
    }
    recent = append(recent, now)
    h.rate[b.Phone] = recent

    code := fmt.Sprintf("%06d", rand.Intn(1000000))
    h.otpStore[b.Phone] = otpEntry{Code: code, Expiry: now.Add(time.Duration(h.cfg.OTPExpirySeconds) * time.Second)}

    // print OTP to console
    fmt.Printf("[OTP] phone=%s code=%s expires_in=%ds\n", b.Phone, code, h.cfg.OTPExpirySeconds)

    c.JSON(http.StatusOK, gin.H{"message": "OTP generated"})
}

type verifyOTPBody struct {
    Phone string `json:"phone" binding:"required"`
    OTP   string `json:"otp" binding:"required"`
}

// VerifyOTP godoc
// @Summary Verify OTP
// @Description Verify OTP, auto-register new users, and return a JWT on success.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body verifyOTPBody true "Phone + OTP"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /auth/verify-otp [post]
func (h *AuthHandlers) VerifyOTP(c *gin.Context) {
    var b verifyOTPBody
    if err := c.ShouldBindJSON(&b); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
        return
    }

    h.mu.Lock()
    entry, ok := h.otpStore[b.Phone]
    h.mu.Unlock()

    if !ok || time.Now().After(entry.Expiry) || entry.Code != b.OTP {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or expired OTP"})
        return
    }

    var user models.User
    if err := h.db.First(&user, "phone = ?", b.Phone).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            user = models.User{Phone: b.Phone, RegisteredAt: time.Now()}
            if err := h.db.Create(&user).Error; err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
                return
            }
        } else {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
            return
        }
    }

    token, err := utils.GenerateJWT(user.ID, user.Phone, h.cfg)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "jwt error"})
        return
    }

    // invalidate used OTP
    h.mu.Lock()
    delete(h.otpStore, b.Phone)
    h.mu.Unlock()

    c.JSON(http.StatusOK, gin.H{"token": token})
}
