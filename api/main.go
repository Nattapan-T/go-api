package main

import (
	// "fmt"
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	// "strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Error("No .env file found, using environment variables")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	defer stop()

	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// Define a simple GET endpoint
	r.GET("/ping", helloPing)

	r.POST("/thai/ids/verify", handler)

	srv := &http.Server{
		Addr:    ":" + os.Getenv("PORT"),
		Handler: r,
	}
	go func() {
		<-ctx.Done()
		log.Println("Shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != http.ErrServerClosed {
			log.Print(err)
		}
		fmt.Println("Bye Jaaaa~")
	}()

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

func helloPing(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong-cha",
	})
}

type ID struct {
	ID string `json:"id" binding:"required"`
}

func handler(c *gin.Context) {
	id := ID{}
	if err := c.ShouldBindJSON(&id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"valid": false,
			"error": err.Error(),
		})
		return
	}
	result := idMultiple(id)
	if result != 1 {
		c.JSON(http.StatusInternalServerError, gin.H{
			"valid": false,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"valid": true,
	})
}

func idMultiple(id ID) int {
	products := 0
	ids := []int{}
	for _, char := range id.ID {
		digit, err := strconv.Atoi(string(char))
		if err != nil {
			return 0
		}
		ids = append(ids, digit)
	}
	mults := []int{13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1}
	for i := 0; i < len(ids) && i < len(mults); i++ {
		product := ids[i] * mults[i]
		fmt.Printf("%d * %d = %d\n", ids[i], mults[i], product)
		products += product
	}
	modResult := products % 11
	fmt.Printf("Sum: %d, Mod 11: %d\n", products, modResult)

	var checkDigit int
	if modResult <= 1 {
		checkDigit = 1
	} else {
		checkDigit = 11 - modResult
	}

	lastDigit := ids[len(ids)-1]

	if lastDigit == checkDigit {
		return 1
	}
	return 0
}
