package web

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"redirect-yt/lib"
)

func main() {
	lib.ConnectDB()

	r := gin.Default()

	r.GET("/api/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	address := os.Getenv("ADDRESS")

	if address == "" {
		log.Println("環境変数: ADDRESSがありません。")
		log.Println("処理を終了します。")
		return
	}

	r.Run(address)
}
