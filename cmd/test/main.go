package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const baseURL = "http://localhost:8080/api"

func main() {
	// Wait for server to start
	time.Sleep(2 * time.Second)

	fmt.Println("Starting Flash Sale Attack Test...")
	testFlashSaleAttack()

	fmt.Println("\nStarting Double Dip Attack Test...")
	testDoubleDipAttack()
}

func testFlashSaleAttack() {
	// Create coupon with 5 stock
	createCoupon("PROMO_FLASH", 5)

	var wg sync.WaitGroup
	results := make(chan int, 50)

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			status := claimCoupon(fmt.Sprintf("user_%d", id), "PROMO_FLASH")
			results <- status
		}(i)
	}

	wg.Wait()
	close(results)

	successCount := 0
	failCount := 0
	for status := range results {
		if status == 200 || status == 201 {
			successCount++
		} else {
			failCount++
		}
	}

	fmt.Printf("Flash Sale Results: Success=%d (Expected 5), Failed=%d\n", successCount, failCount)

	// Verify stock
	coupon := getCoupon("PROMO_FLASH")
	fmt.Printf("Remaining Stock: %d (Expected 0)\n", coupon.RemainingAmount)
}

func testDoubleDipAttack() {
	// Create coupon with 100 stock
	createCoupon("PROMO_DOUBLE", 100)

	var wg sync.WaitGroup
	results := make(chan int, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			status := claimCoupon("greedy_user", "PROMO_DOUBLE")
			results <- status
		}()
	}

	wg.Wait()
	close(results)

	successCount := 0
	failCount := 0
	for status := range results {
		if status == 200 || status == 201 {
			successCount++
		} else {
			failCount++
		}
	}

	fmt.Printf("Double Dip Results: Success=%d (Expected 1), Failed=%d\n", successCount, failCount)
}

func createCoupon(name string, amount int) {
	body, _ := json.Marshal(map[string]interface{}{
		"name":   name,
		"amount": amount,
	})
	resp, err := http.Post(baseURL+"/coupons", "application/json", bytes.NewBuffer(body))
	if err != nil {
		fmt.Println("Error creating coupon:", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 201 {
		// It might fail if already exists from previous run, which is fine
		fmt.Printf("Note: Create coupon %s returned status %d\n", name, resp.StatusCode)
	}
}

func claimCoupon(userID, couponName string) int {
	body, _ := json.Marshal(map[string]string{
		"user_id":     userID,
		"coupon_name": couponName,
	})
	resp, err := http.Post(baseURL+"/coupons/claim", "application/json", bytes.NewBuffer(body))
	if err != nil {
		fmt.Println("Error claiming coupon:", err)
		return 0
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

type CouponResponse struct {
	RemainingAmount int `json:"remaining_amount"`
}

func getCoupon(name string) CouponResponse {
	resp, err := http.Get(baseURL + "/coupons/" + name)
	if err != nil {
		fmt.Println("Error getting coupon:", err)
		return CouponResponse{}
	}
	defer resp.Body.Close()

	var c CouponResponse
	json.NewDecoder(resp.Body).Decode(&c)
	return c
}
