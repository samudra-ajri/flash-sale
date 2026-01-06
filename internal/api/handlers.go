package api

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"github.com/samudra-ajri/flash-sale/internal/db"
	"github.com/samudra-ajri/flash-sale/internal/models"
)

func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.POST("/coupons", CreateCoupon)
		api.POST("/coupons/claim", ClaimCoupon)
		api.GET("/coupons/:name", GetCoupon)
	}
}

func CreateCoupon(c *gin.Context) {
	var coupon models.Coupon
	if err := c.ShouldBindJSON(&coupon); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set remaining amount equal to amount
	coupon.RemainingAmount = coupon.Amount

	query := `INSERT INTO coupons (name, amount, remaining_amount) VALUES ($1, $2, $3)`
	_, err := db.DB.Exec(query, coupon.Name, coupon.Amount, coupon.RemainingAmount)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" { // unique_violation
			c.JSON(http.StatusConflict, gin.H{"error": "Coupon already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create coupon"})
		return
	}

	c.Status(http.StatusCreated)
}

func ClaimCoupon(c *gin.Context) {
	var req models.ClaimRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := db.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start transaction"})
		return
	}
	defer tx.Rollback()

	var remainingAmount int
	err = tx.QueryRow("SELECT remaining_amount FROM coupons WHERE name = $1 FOR UPDATE", req.CouponName).Scan(&remainingAmount)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Coupon not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if remainingAmount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Coupon is out of stock"})
		return
	}

	_, err = tx.Exec("INSERT INTO claims (user_id, coupon_name) VALUES ($1, $2)", req.UserID, req.CouponName)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			c.JSON(http.StatusConflict, gin.H{"error": "Coupon already claimed by this user"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to claim coupon"})
		return
	}

	_, err = tx.Exec("UPDATE coupons SET remaining_amount = remaining_amount - 1 WHERE name = $1", req.CouponName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update stock"})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction"})
		return
	}

	c.Status(http.StatusOK)
}

func GetCoupon(c *gin.Context) {
	name := c.Param("name")

	var coupon models.Coupon
	err := db.DB.QueryRow("SELECT name, amount, remaining_amount FROM coupons WHERE name = $1", name).Scan(&coupon.Name, &coupon.Amount, &coupon.RemainingAmount)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Coupon not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	rows, err := db.DB.Query("SELECT user_id FROM claims WHERE coupon_name = $1", name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	coupon.ClaimedBy = []string{}
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			continue
		}
		coupon.ClaimedBy = append(coupon.ClaimedBy, userID)
	}

	c.JSON(http.StatusOK, coupon)
}
