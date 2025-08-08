package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type RequestBody struct {
	ImageBase64 string `json:"image_base64"`
}

func main() {
	router := gin.Default()
	router.POST("/solve", func(c *gin.Context) {
		start := time.Now()
		fmt.Println("[LOG] Запрос /solve принят:", start.Format("15:04:05.000"))

		var req RequestBody
		if err := c.ShouldBindJSON(&req); err != nil {
			fmt.Println("[LOG] Некорректный JSON, время:", time.Since(start))
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}
		fmt.Println("[LOG] JSON разобран за:", time.Since(start))

		resp, err := askOpenAI(req.ImageBase64, start)
		if err != nil {
			fmt.Println("[LOG] Ошибка от OpenAI:", err, "Время:", time.Since(start))
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		fmt.Println("[LOG] Ответ от OpenAI получен за:", time.Since(start))
		c.Data(http.StatusOK, "application/json", resp)
		fmt.Println("[LOG] Всего обработка запроса заняла:", time.Since(start))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("[LOG] Сервер слушает порт:", port)
	router.Run(":" + port)
}

func askOpenAI(imageBase64 string, parentStart time.Time) ([]byte, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")

	payload := map[string]interface{}{
		"model": "gpt-4o",
		"messages": []interface{}{
			map[string]interface{}{
				"role": "user",
				"content": []interface{}{
					map[string]interface{}{"type": "text", "text": "Реши задачу с картинки"},
					map[string]interface{}{
						"type": "image_url",
						"image_url": map[string]string{
							"url": "data:image/jpeg;base64," + imageBase64,
						},
					},
				},
			},
		},
	}

	jsonPayload, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", strings.NewReader(string(jsonPayload)))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	start := time.Now()
	fmt.Println("[LOG] Запрос к OpenAI отправлен:", start.Format("15:04:05.000"), " (с момента входа:", time.Since(parentStart), ")")

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("[LOG] Ошибка HTTP при обращении к OpenAI, время:", time.Since(start))
		return nil, err
	}
	defer resp.Body.Close()
	fmt.Println("[LOG] Ответ от OpenAI получен через:", time.Since(start))

	body, err := ioutil.ReadAll(resp.Body)
	fmt.Println("[LOG] Ответ от OpenAI считан за:", time.Since(start))
	return body, err
}
